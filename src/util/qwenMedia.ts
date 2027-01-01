import { dirname, join } from "node:path";
import { pipeline } from "node:stream/promises";

import { ASSET_DIR, Bytes, Millis } from "~/constants";
import { execFileP, spawnP } from "~/util/childProcess";
import { swallow } from "~/util/functions";
import { hasSoundFont, instruments, maxSongBytes, opusBitrate, soundFont, subdivisions } from "~/util/song";

export const svgFunction = {
    name: "render_svg",
    description: [
        "Render an SVG as a PNG and attach it to your reply.",
        "Provide a complete SVG with width and height in pixels (max 1024 each).",
        "Supports paths, basic shapes, groups, text and gradients. External resources, scripts, images, use, CSS and filters are unsupported."
    ].join(" "),
    parameters: {
        type: "object",
        properties: { svg: { type: "string", maxLength: 32768 } },
        required: ["svg"],
        additionalProperties: false
    }
};

export const songFunction = {
    name: "render_song",
    description: [
        "Render music and attach a stereo Ogg Opus file (up to 10 MiB).",
        hasSoundFont
            ? "For rock or metal, try distorted_guitar or overdrive_guitar, pick_bass and rock_drums. Pan rhythm guitars apart."
            : "",
        "Put the complete melody in tracks[].notes on the first call. For example, (A3 C4 F#4 B3)*2 plays a four-note phrase twice.",
        "Use *N for repeated phrases and durationSeconds for the full song length. A single pitch loops at that pitch.",
        "Shorter tracks loop to match the longest one. The renderer loops or trims the arrangement to fit durationSeconds."
    ]
        .filter(Boolean)
        .join(" "),
    parameters: {
        type: "object",
        properties: {
            bpm: { type: "number", exclusiveMinimum: 0 },
            durationSeconds: {
                type: "number",
                exclusiveMinimum: 0,
                description: "Total playback time in seconds. Defaults to one pass of the longest track."
            },
            stepsPerBeat: {
                type: "integer",
                enum: subdivisions,
                description:
                    "2 for eighth notes (default), 3 for triplets, 4 for sixteenths, 6 for sextuplets, 8 for 32nd notes."
            },
            tracks: {
                type: "array",
                minItems: 1,
                maxItems: 8,
                items: {
                    type: "object",
                    properties: {
                        instrument: { type: "string", enum: instruments },
                        notes: {
                            type: "string",
                            description: [
                                "Space-separated steps from C0 to B8, including sharps and flats (F#4, Bb3).",
                                "Repeat a step or group with *N, e.g. (K H S H)*4. Groups cannot nest.",
                                "Join up to four notes with + for chords (C4+E4+G4). Use . to rest and a separate - step to sustain, e.g. C4+G4 - - .",
                                "Drums: K kick, S snare, H closed hat, O open hat, T tom, C clap. Use + for simultaneous hits, e.g. K+H H S+H H.",
                                hasSoundFont ? "Drum kits also support X crash, R ride and F floor tom." : "",
                                "Prefix a step with ! to accent it."
                            ]
                                .filter(Boolean)
                                .join(" ")
                        },
                        pan: {
                            type: "number",
                            minimum: -1,
                            maximum: 1,
                            description: "Stereo position from left (-1) to right (1)."
                        },
                        volume: { type: "number", exclusiveMinimum: 0, maximum: 1 }
                    },
                    required: ["instrument", "notes"],
                    additionalProperties: false
                }
            }
        },
        required: ["bpm", "tracks"],
        additionalProperties: false
    }
};

export function singleSongPitch(tracks: unknown) {
    if (!Array.isArray(tracks)) return;

    let pitch: string | undefined;
    for (const track of tracks) {
        for (const note of track.notes.match(/[A-G][#b]?[0-8]/g) ?? []) {
            if (pitch && pitch !== note) return;
            pitch = note;
        }
    }
    return pitch;
}

async function encodeSong(args: string[], input: string) {
    const options = { env: {}, timeout: 20 * Millis.SECOND, killSignal: "SIGKILL" as const };
    const { child, promise } = spawnP(process.execPath, args, { ...options, stdio: ["pipe", "pipe", "ignore"] });
    // Read through EOF so opusenc cannot close the pipe before the renderer finishes.
    const encode = execFileP(
        "opusenc",
        ["--quiet", "--ignorelength", "--music", "--bitrate", String(opusBitrate), "-", "-"],
        {
            ...options,
            encoding: "buffer",
            maxBuffer: maxSongBytes
        }
    );

    try {
        child.stdin!.on("error", swallow).end(input);
        const [{ stdout }] = await Promise.all([encode, promise, pipeline(child.stdout!, encode.child.stdin!)]);
        return stdout;
    } catch (error) {
        child.kill("SIGKILL");
        encode.child.kill("SIGKILL");
        throw error;
    }
}

let rendering = false;

export async function renderMedia(name: "image.png" | "song.ogg", args: Record<string, unknown>) {
    const input = JSON.stringify(args);
    if (Buffer.byteLength(input) > 32 * Bytes.KB) {
        return { error: "Simplify the input to fit in 32 KiB." };
    }
    if (rendering) {
        return { error: "The renderer is busy. Try again later." };
    }

    rendering = true;
    try {
        const song = name === "song.ogg";
        const assets = song
            ? [soundFont]
            : [
                  join(__dirname, "../node_modules/@resvg/resvg-wasm"),
                  dirname(require.resolve("@resvg/resvg-wasm")),
                  join(ASSET_DIR, "image-gen/not-support/gg-sans-500.ttf")
              ];
        // Keep untrusted rendering out of the bot process. 1536 WebAssembly pages = 96 MiB.
        const argv = [
            "--permission",
            ...assets.map(path => `--allow-fs-read=${path}`),
            "--wasm-max-mem-pages=1536",
            "--max-old-space-size=64",
            join(__dirname, "qwenRender.js"),
            name
        ];
        if (song) {
            return { name, contents: await encodeSong(argv, input) };
        }

        const render = execFileP(process.execPath, argv, {
            env: {},
            encoding: "buffer",
            timeout: 3 * Millis.SECOND,
            killSignal: "SIGKILL",
            maxBuffer: 5 * Bytes.MB
        });
        render.child.stdin!.on("error", swallow).end(input);
        const { stdout } = await render;
        if (!stdout.length) {
            return { error: "The renderer returned an empty file." };
        }
        return { name, contents: stdout };
    } catch {
        return { error: "Couldn't render the file. Check the tool's format and limits and try a simpler version." };
    } finally {
        rendering = false;
    }
}
