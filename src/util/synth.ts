import { readFileSync } from "node:fs";

import { AudioFiles, MIDIControllers, SoundBankLoader, SpessaLog, SpessaSynthProcessor } from "spessasynth_core";

import {
    hasSoundFont,
    instruments,
    kits,
    maxSongBytes,
    opusBitrate,
    programs,
    soundFont,
    subdivisions
} from "~/util/song";

const drumNotes: Record<string, number> = { K: 36, S: 38, H: 42, O: 46, T: 47, F: 41, C: 39, X: 49, R: 51 };
const sampleRate = 48000;
const tau = 2 * Math.PI;

function drumHit(note: string) {
    switch (note) {
        case "K":
            return (t: number) => Math.sin(tau * (52 * t + 3 * (1 - Math.exp(-45 * t)))) * Math.exp(-14 * t);
        case "S":
            return (t: number) => (Math.random() - 0.5 + 0.4 * Math.sin(tau * 180 * t)) * Math.exp(-18 * t);
        case "H":
            return (t: number) => (Math.random() - 0.5) * Math.exp(-65 * t);
        case "O":
            return (t: number) => (Math.random() - 0.5) * Math.exp(-9 * t);
        case "T":
            return (t: number) => Math.sin(tau * (105 * t + 0.8 * (1 - Math.exp(-35 * t)))) * Math.exp(-10 * t);
        case "C":
            return (t: number) => (Math.random() - 0.5) * Math.exp(-35 * (t < 0.03 ? t % 0.01 : t - 0.03));
        default:
            throw new Error("Invalid drum hit");
    }
}

function midiNote(note: string) {
    const match = /^([A-G])([#b]?)([0-8])$/.exec(note);
    if (!match) {
        throw new Error("Invalid note");
    }
    const [, name, accidental, octave] = match;
    const semitone = "C D EF G A B".indexOf(name) + (accidental === "#" ? 1 : accidental === "b" ? -1 : 0);
    const midi = 12 * (Number(octave) + 1) + semitone;
    if (midi < 12 || midi > 119) {
        throw new Error("Note outside C0 to B8");
    }

    return midi;
}

function voice(instrument: string, note: string) {
    if (instrument === "drums") {
        return drumHit(note);
    }

    const midi = midiNote(note);
    // Drop partials above Nyquist instead of folding them back into the audible range.
    const frequency = 440 * 2 ** ((midi - 69) / 12);
    const speed = tau * frequency;
    const partial = (ratio: number) => (frequency * ratio < sampleRate / 2 ? speed * ratio : 0);
    const second = partial(2);
    const third = partial(3);
    const fourth = partial(4);
    const fifth = partial(5);

    switch (instrument) {
        case "sine":
            return (t: number) => Math.sin(speed * t);
        case "triangle":
            return (t: number) => Math.sin(speed * t) - Math.sin(third * t) / 9 + Math.sin(fifth * t) / 25;
        case "square":
            return (t: number) => Math.sin(speed * t) + Math.sin(third * t) / 3 + Math.sin(fifth * t) / 5;
        case "saw":
            return (t: number) =>
                Math.sin(speed * t) +
                Math.sin(second * t) / 2 +
                Math.sin(third * t) / 3 +
                Math.sin(fourth * t) / 4 +
                Math.sin(fifth * t) / 5;
        case "pluck":
            return (t: number) =>
                (Math.sin(speed * t) + 0.45 * Math.sin(second * t) * Math.exp(-15 * t)) * Math.exp(-5 * t);
        case "bell": {
            const overtone = partial(4.17);
            return (t: number) =>
                (Math.sin(speed * t) + 0.55 * Math.sin(overtone * t) * Math.exp(-4 * t)) * Math.exp(-2 * t);
        }
        case "piano":
            return (t: number) =>
                (Math.sin(speed * t) +
                    0.45 * Math.sin(second * t) * Math.exp(-3 * t) +
                    0.3 * Math.sin(third * t) * Math.exp(-12 * t)) *
                Math.exp(-1.6 * t);
        case "organ":
            return (t: number) => Math.sin(speed * t) + 0.55 * Math.sin(second * t) + 0.25 * Math.sin(fourth * t);
        case "strings":
            return (t: number) =>
                (0.6 * Math.sin(speed * t) +
                    0.4 * Math.sin(speed * 1.003 * t) +
                    0.3 * Math.sin(second * t) +
                    0.2 * Math.sin(third * t)) *
                (1 - Math.exp(-18 * t));
        case "guitar":
            return (t: number) =>
                (Math.sin(speed * t) + 0.6 * Math.sin(third * t) + 0.35 * Math.sin(fourth * t) * Math.exp(-9 * t)) *
                Math.exp(-3 * t);
        case "bass":
            return (t: number) =>
                (Math.sin(speed * t) + 0.55 * Math.sin(second * t) + 0.25 * Math.sin(third * t) * Math.exp(-20 * t)) *
                Math.exp(-0.9 * t);
        case "flute":
            return (t: number) =>
                (Math.sin(speed * t + 0.18 * Math.sin(tau * 5 * t)) + 0.12 * Math.sin(second * t)) *
                (1 - Math.exp(-35 * t));
        default:
            throw new Error("Invalid instrument");
    }
}

function parseRepeat(token: string) {
    const [, value, suffix] = /^(.+?)((?:\*\d+)*)$/.exec(token)!;
    const repeats = suffix
        ? suffix
              .slice(1)
              .split("*")
              .reduce((n, count) => n * Number(count), 1)
        : 1;
    if (!Number.isSafeInteger(repeats) || repeats < 1) {
        throw new Error("Invalid repeat count");
    }
    return { value, repeats };
}

// Read repeats lazily so even a huge count can't allocate a huge array.
function* expand<T>(items: { value: T; repeats: number }[]) {
    for (const { value, repeats } of items) {
        for (let i = 0; i < repeats; i++) {
            yield value;
        }
    }
}

function parsePattern(notes: string) {
    // Qwen sometimes puts a space between a note and its repeat count.
    const normalized = notes
        .trim()
        .replace(/\s+/g, " ")
        .replace(/ ?\* ?/g, "*")
        .replace(/([A-G][#b]?[0-8])(-+)/g, (_, pitch, ties) => pitch + " -".repeat(ties.length));
    const tokens = normalized.match(/\([^()]+\)(?:\*\d+)*|\S+/g);
    if (!tokens) {
        throw new Error("Empty pattern");
    }

    let length = 0;
    const groups = tokens.map(token => {
        const { value, repeats } = parseRepeat(token);
        const steps =
            value.startsWith("(") && value.endsWith(")")
                ? value.slice(1, -1).trim().split(" ").map(parseRepeat)
                : [{ value, repeats: 1 }];
        for (const step of steps) {
            length += step.repeats * repeats;
        }
        return { value: steps, repeats };
    });

    function* loop(): Generator<string, never> {
        while (true) {
            for (const steps of expand(groups)) {
                yield* expand(steps);
            }
        }
    }
    return { length, loop };
}

interface Track {
    instrument: string;
    volume: number;
    pan: number;
    loop: () => Generator<string, never>;
    length: number;
}

async function sampler(tracks: Track[]) {
    SpessaLog.setLogLevel(false, false, false);
    const bank = SoundBankLoader.fromArrayBuffer(readFileSync(soundFont).buffer);
    const synth = new SpessaSynthProcessor(sampleRate, { eventsEnabled: false, decodedSampleBudget: 32 * 1024 * 1024 });
    synth.setSystemParameter("voiceCap", 96);
    synth.soundBankManager.addSoundBank(bank, "main");
    await synth.ready;

    const channels = tracks.map(({ instrument, volume, pan }, channel) => {
        const drums = Object.hasOwn(kits, instrument);
        if (drums) {
            synth.midiChannels[channel].setDrums(true);
        }
        synth.programChange(channel, drums ? kits[instrument] : programs[instrument]);
        synth.controllerChange(channel, MIDIControllers.mainVolume, Math.round(110 * Math.sqrt(volume)));
        synth.controllerChange(channel, MIDIControllers.pan, Math.round(63.5 * (1 + pan)));
        return { drums, held: [] as number[] };
    });

    return {
        play(channel: number, notes: string[], velocity: number) {
            const { drums, held } = channels[channel];
            for (const pitch of held) {
                synth.noteOff(channel, pitch);
            }
            held.length = 0;
            for (const note of notes) {
                const pitch = drums ? drumNotes[note] : midiNote(note);
                if (typeof pitch !== "number") {
                    throw new Error("Invalid drum hit");
                }
                synth.noteOn(channel, pitch, velocity);
                held.push(pitch);
            }
        },
        render(left: Float32Array, right: Float32Array, start: number, end: number) {
            for (let i = start; i < end; i += 128) {
                synth.process(left, right, i, Math.min(128, end - i));
            }
        }
    };
}

function chordNotes(note: string) {
    if (note === ".") return [];
    const chord = [...new Set(note.replace(/^!/, "").split("+"))];
    if (chord.length > 4) {
        throw new Error("Too many notes in one step");
    }
    return chord;
}

function playOscillators(track: Track, left: Float32Array, right: Float32Array, samplesPerStep: number) {
    const { instrument, volume, pan } = track;
    const steps = track.loop();
    const sampleAt = (step: number) => Math.min(left.length, Math.round(step * samplesPerStep));
    const gain = volume * 0.075;
    let step = 0;
    let next = steps.next().value;
    while (sampleAt(step) < left.length) {
        const start = sampleAt(step++);
        const note = next;
        next = steps.next().value;
        if (note === ".") continue;

        const chord = chordNotes(note);
        const velocity = note.startsWith("!") ? 1.25 : 1;
        const voices = chord.map(pitch => voice(instrument, pitch));
        while (next === "-" && sampleAt(step) < left.length) {
            step++;
            next = steps.next().value;
        }

        const end = sampleAt(step);
        for (let i = start; i < end; i++) {
            const t = (i - start) / sampleRate;
            const envelope = Math.min(1, t / 0.004, (end - 1 - i) / (0.02 * sampleRate));
            let sum = 0;
            for (const sample of voices) {
                sum += sample(t);
            }
            left[i] += gain * velocity * envelope * sum * Math.sqrt(1 - pan);
            right[i] += gain * velocity * envelope * sum * Math.sqrt(1 + pan);
        }
    }
}

export async function renderSong({ bpm, stepsPerBeat = 2, tracks, durationSeconds }: Record<string, unknown>) {
    if (
        typeof bpm !== "number" ||
        !(bpm > 0) ||
        typeof stepsPerBeat !== "number" ||
        !subdivisions.includes(stepsPerBeat)
    ) {
        throw new Error("Invalid tempo");
    }
    if (durationSeconds !== undefined && (typeof durationSeconds !== "number" || !(durationSeconds > 0))) {
        throw new Error("Invalid duration");
    }
    if (!Array.isArray(tracks) || tracks.length < 1 || tracks.length > 8) {
        throw new Error("Invalid track count");
    }

    const patterns: Track[] = tracks.map(({ instrument, notes, volume = 1, pan = 0 }) => {
        if (
            !instruments.includes(instrument) ||
            typeof notes !== "string" ||
            typeof volume !== "number" ||
            !(volume > 0 && volume <= 1) ||
            typeof pan !== "number" ||
            !(pan >= -1 && pan <= 1)
        ) {
            throw new Error("Invalid track");
        }
        return { instrument, volume, pan, ...parsePattern(notes) };
    });

    const length = Math.max(...patterns.map(track => track.length));
    const secondsPerStep = 60 / (bpm * stepsPerBeat);
    const duration = durationSeconds ?? length * secondsPerStep;
    const frames = Math.round(duration * sampleRate);
    // Estimate the encoded size before allocating PCM. The encoder also enforces the actual byte limit.
    const expectedBytes = (duration * opusBitrate * 1000) / 8;
    if (frames < 1 || expectedBytes > maxSongBytes || secondsPerStep * sampleRate < 3) {
        throw new Error("Invalid song length or tempo");
    }

    const samplesPerStep = secondsPerStep * sampleRate;
    const left = new Float32Array(frames);
    const right = new Float32Array(frames);
    const sampled: Track[] = [];
    for (const track of patterns) {
        if (hasSoundFont && (Object.hasOwn(programs, track.instrument) || Object.hasOwn(kits, track.instrument))) {
            sampled.push(track);
        } else {
            playOscillators(track, left, right, samplesPerStep);
        }
    }

    if (sampled.length) {
        const synth = await sampler(sampled);
        const steps = sampled.map(track => track.loop());
        for (let step = 0, start = 0; start < frames; step++) {
            for (const [channel, track] of sampled.entries()) {
                if (step && step % length === 0) steps[channel] = track.loop();
                const note = steps[channel].next().value;
                if (note === "-") continue;

                const chord = chordNotes(note);
                const velocity = note.startsWith("!") ? 124 : step % stepsPerBeat === 0 ? 108 : 96;
                synth.play(channel, chord, velocity);
            }
            const end = Math.min(frames, Math.round((step + 1) * samplesPerStep));
            synth.render(left, right, start, end);
            start = end;
        }
    }

    const fade = 0.025 * sampleRate;
    let peak = 0;
    for (let i = 0; i < frames; i++) {
        const gain = Math.min(1, (frames - 1 - i) / fade);
        left[i] *= gain;
        right[i] *= gain;
        peak = Math.max(peak, Math.abs(left[i]), Math.abs(right[i]));
    }
    if (!peak) {
        throw new Error("Empty song");
    }
    // Leave headroom for peaks introduced by lossy encoding.
    const gain = 0.85 / peak;
    for (let i = 0; i < frames; i++) {
        left[i] *= gain;
        right[i] *= gain;
    }
    return Buffer.from(AudioFiles.writeWAV([left, right], sampleRate, { format: "s16le", normalizeAudio: false }));
}
