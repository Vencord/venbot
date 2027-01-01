import { dirname, join } from "node:path";

import { ASSET_DIR, Bytes, Millis } from "~/constants";
import { execFileP } from "~/util/childProcess";
import { swallow } from "~/util/functions";
import { instruments, maxSongBytes, subdivisions } from "~/util/synth";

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
        "Render music with synths and drums and attach the WAV (up to 10 MiB, about 218 seconds).",
        "Write a short loop with *N for repeated notes and bars. Set durationSeconds for the full song length.",
        "Shorter tracks loop to match the longest one. The renderer loops or trims the arrangement to fit durationSeconds."
    ].join(" "),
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
                                "Repeat a step or group with *N, e.g. E2*16 or (K H S H)*4. Groups cannot nest.",
                                "Space-separated steps from C0 to B8, including sharps and flats (F#4, Bb3).",
                                "Join up to four notes with + for chords (C4+E4+G4). Use . to rest and - to sustain.",
                                "Drums: K kick, S snare, H closed hat, O open hat, T tom, C clap. Combine hits with +."
                            ].join(" ")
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

let rendering = false;

export async function renderMedia(name: "image.png" | "song.wav", args: Record<string, unknown>) {
    const input = JSON.stringify(args);
    if (Buffer.byteLength(input) > 32 * Bytes.KB) {
        return { error: "Simplify the input to fit in 32 KiB." };
    }
    if (rendering) {
        return { error: "The renderer is busy. Try again later." };
    }

    rendering = true;
    try {
        // Keep untrusted rendering out of the bot process. 1536 WebAssembly pages = 96 MiB.
        const render = execFileP(
            process.execPath,
            [
                "--permission",
                `--allow-fs-read=${join(__dirname, "../node_modules/@resvg/resvg-wasm")}`,
                `--allow-fs-read=${dirname(require.resolve("@resvg/resvg-wasm"))}`,
                `--allow-fs-read=${join(ASSET_DIR, "image-gen/not-support/gg-sans-500.ttf")}`,
                "--wasm-max-mem-pages=1536",
                "--max-old-space-size=64",
                join(__dirname, "qwenRender.js"),
                name
            ],
            {
                env: {},
                encoding: "buffer",
                timeout: (name === "song.wav" ? 15 : 3) * Millis.SECOND,
                killSignal: "SIGKILL",
                maxBuffer: name === "song.wav" ? maxSongBytes : 5 * Bytes.MB
            }
        );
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
