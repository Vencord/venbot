export const instruments = ["sine", "triangle", "square", "pluck", "bell", "drums"];

const sampleRate = 24000;
const tau = 2 * Math.PI;

function voice(instrument: string, note: string) {
    if (instrument === "drums") {
        switch (note) {
            case "K":
                return (t: number) => Math.sin(tau * (52 * t + 3 * (1 - Math.exp(-45 * t)))) * Math.exp(-14 * t);
            case "S":
                return (t: number) => (Math.random() - 0.5 + 0.4 * Math.sin(tau * 180 * t)) * Math.exp(-18 * t);
            case "H":
                return (t: number) => (Math.random() - 0.5) * Math.exp(-65 * t);
            default:
                throw new Error("Invalid drum hit");
        }
    }

    const match = /^([A-G])([#b]?)([1-6])$/.exec(note);
    if (!match) {
        throw new Error("Invalid note");
    }
    const [, name, accidental, octave] = match;
    const semitone = "C D EF G A B".indexOf(name) + (accidental === "#" ? 1 : accidental === "b" ? -1 : 0);
    const frequency = 440 * 2 ** (Number(octave) - 4 + (semitone - 9) / 12);
    const speed = tau * frequency;

    switch (instrument) {
        case "sine":
            return (t: number) => Math.sin(speed * t);
        case "triangle":
            return (t: number) => 4 * Math.abs(((frequency * t + 0.25) % 1) - 0.5) - 1;
        case "square":
            // Limit the harmonics so high notes stay below Nyquist.
            return (t: number) => Math.sin(speed * t) + Math.sin(3 * speed * t) / 3 + Math.sin(5 * speed * t) / 5;
        case "pluck":
            return (t: number) =>
                (Math.sin(speed * t) + 0.45 * Math.sin(2 * speed * t) * Math.exp(-15 * t)) * Math.exp(-5 * t);
        case "bell":
            return (t: number) =>
                Math.sin(speed * t + 1.5 * Math.exp(-6 * t) * Math.sin(2.01 * speed * t)) * Math.exp(-2 * t);
        default:
            throw new Error("Invalid instrument");
    }
}

export function renderSong({ bpm, stepsPerBeat = 2, tracks }: Record<string, unknown>) {
    if (typeof bpm !== "number" || !(bpm >= 60 && bpm <= 200) || (stepsPerBeat !== 2 && stepsPerBeat !== 4)) {
        throw new Error("Invalid tempo");
    }
    if (!Array.isArray(tracks) || tracks.length < 1 || tracks.length > 8) {
        throw new Error("Invalid track count");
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
        return { instrument, steps: notes.trim().split(/\s+/), volume };
    });

    const length = Math.max(...patterns.map(track => track.steps.length));
    const samplesPerStep = (60 * sampleRate) / (bpm * stepsPerBeat);
    const sampleAt = (step: number) => Math.round(step * samplesPerStep);
    if (sampleAt(length) > 30 * sampleRate) {
        throw new Error("Song exceeds 30 seconds");
    }

    const mix = new Float32Array(sampleAt(length));
    for (const { instrument, steps, volume } of patterns) {
        for (let step = 0; step < length; step++) {
            const note = steps[step % steps.length];
            if (note === ".") continue;

            const sample = voice(instrument, note);
            const start = sampleAt(step);
            while (step + 1 < length && steps[(step + 1) % steps.length] === "-") {
                step++;
            }

            const end = sampleAt(step + 1);
            for (let i = start; i < end; i++) {
                const t = (i - start) / sampleRate;
                // Fade the edges of each note to avoid clicks.
                const envelope = Math.min(1, t / 0.004, (end - 1 - i) / (0.02 * sampleRate));
                mix[i] += volume * envelope * sample(t);
            }
        }
    }
    return encodeWav(mix);
}

function encodeWav(mix: Float32Array) {
    let peak = 0;
    for (const sample of mix) {
        peak = Math.max(peak, Math.abs(sample));
    }
    if (!peak) {
        throw new Error("Empty song");
    }

    // Mono, 16-bit PCM.
    const wav = Buffer.alloc(44 + mix.length * 2);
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
    wav.writeUInt32LE(wav.length - 44, 40);
    for (let i = 0; i < mix.length; i++) {
        wav.writeInt16LE(Math.round((mix[i] / peak) * 28000), 44 + 2 * i);
    }
    return wav;
}
