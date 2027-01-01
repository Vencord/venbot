export const instruments = [
    "sine",
    "triangle",
    "square",
    "saw",
    "pluck",
    "bell",
    "piano",
    "organ",
    "strings",
    "guitar",
    "bass",
    "flute",
    "drums"
];
export const subdivisions = [2, 3, 4, 6, 8];

export const maxSongBytes = 10 * 1024 * 1024;
const sampleRate = 24000;
const headerBytes = 44;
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

function voice(instrument: string, note: string) {
    if (instrument === "drums") {
        return drumHit(note);
    }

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
    const [, value, count = "1"] = /^(.+?)(?:\*(\d+))?$/.exec(token)!;
    const repeats = Number(count);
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
        .replace(/ ?\* ?/g, "*");
    const tokens = normalized.match(/\([^()]+\)(?:\*\d+)?|\S+/g);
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
    return { length, steps: loop() };
}

export function renderSong({ bpm, stepsPerBeat = 2, tracks, durationSeconds }: Record<string, unknown>) {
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

    const samplesPerStep = (60 * sampleRate) / (bpm * stepsPerBeat);
    // A note needs a sample between its silent attack and release endpoints.
    if (samplesPerStep < 3) {
        throw new Error("Steps too short to play");
    }

    const patterns = tracks.map(({ instrument, notes, volume = 1 }) => {
        if (
            !instruments.includes(instrument) ||
            typeof notes !== "string" ||
            typeof volume !== "number" ||
            !(volume > 0 && volume <= 1)
        ) {
            throw new Error("Invalid track");
        }
        return { instrument, volume, ...parsePattern(notes) };
    });

    const length = Math.max(...patterns.map(track => track.length));
    const patternSamples = Math.round(length * samplesPerStep);
    const outputSamples = durationSeconds === undefined ? patternSamples : Math.round(durationSeconds * sampleRate);
    if (outputSamples < 1 || headerBytes + outputSamples * 2 > maxSongBytes) {
        throw new Error("Invalid WAV size");
    }

    const mix = new Float32Array(Math.min(patternSamples, outputSamples));
    const sampleAt = (step: number) => Math.min(mix.length, Math.round(step * samplesPerStep));
    for (const { instrument, steps, volume } of patterns) {
        let step = 0;
        let next = steps.next().value;
        while (sampleAt(step) < mix.length) {
            const start = sampleAt(step++);
            const note = next;
            next = steps.next().value;
            if (note === ".") continue;

            const chord = note.split("+");
            if (chord.length > 4) {
                throw new Error("Too many notes in one step");
            }
            const voices = chord.map(pitch => voice(instrument, pitch));
            while (next === "-" && sampleAt(step) < mix.length) {
                step++;
                next = steps.next().value;
            }

            const end = sampleAt(step);
            for (let i = start; i < end; i++) {
                const t = (i - start) / sampleRate;
                // Fade the edges of each note to avoid clicks.
                const envelope = Math.min(1, t / 0.004, (end - 1 - i) / (0.02 * sampleRate));
                let sum = 0;
                for (const sample of voices) {
                    sum += sample(t);
                }
                mix[i] += volume * envelope * sum;
            }
        }
    }
    return encodeWav(mix, outputSamples);
}

function encodeWav(mix: Float32Array, outputSamples: number) {
    let peak = 0;
    for (const sample of mix) {
        peak = Math.max(peak, Math.abs(sample));
    }
    if (!peak) {
        throw new Error("Empty song");
    }

    // Mono, 16-bit PCM.
    const wav = Buffer.alloc(headerBytes + outputSamples * 2);
    wav.write("RIFF");
    wav.writeUInt32LE(wav.length - 8, 4);
    wav.write("WAVEfmt ", 8);
    wav.writeUInt32LE(16, 16);
    wav.writeUInt16LE(1, 20);
    wav.writeUInt16LE(1, 22);
    wav.writeUInt32LE(sampleRate, 24);
    wav.writeUInt32LE(sampleRate * 2, 28);
    wav.writeUInt16LE(2, 32);
    wav.writeUInt16LE(16, 34);
    wav.write("data", 36);
    wav.writeUInt32LE(wav.length - headerBytes, 40);
    for (let i = 0; i < mix.length; i++) {
        wav.writeInt16LE(Math.round((mix[i] / peak) * 28000), headerBytes + 2 * i);
    }

    // Copy the encoded loop and fade out if the last repeat cuts a note short.
    const end = headerBytes + mix.length * 2;
    wav.fill(wav.subarray(headerBytes, end), end);
    if (outputSamples % mix.length) {
        const fade = 0.02 * sampleRate;
        for (let i = 0; i < Math.min(fade, outputSamples); i++) {
            const offset = wav.length - (i + 1) * 2;
            wav.writeInt16LE(Math.round(wav.readInt16LE(offset) * (i / fade)), offset);
        }
    }
    return wav;
}
