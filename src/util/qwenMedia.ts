import { dirname, join } from "node:path";

import { ASSET_DIR, Bytes, Millis } from "~/constants";
import { execFileP } from "~/util/childProcess";
import { swallow } from "~/util/functions";

export const svgFunction = {
    name: "render_svg",
    description: [
        "Draw an image when the user asks for one. The PNG will be attached to your reply automatically.",
        "Provide a complete SVG with width and height in pixels (max 1024 each).",
        "Use paths, basic shapes, groups, text and gradients. No external resources, scripts, images, use, CSS or filters.",
        "Don't repeat the SVG or invent a download link in your reply."
    ].join(" "),
    parameters: {
        type: "object",
        properties: { svg: { type: "string", maxLength: 32768 } },
        required: ["svg"],
        additionalProperties: false
    }
};

let rendering = false;

export async function renderMedia(name: "image.png", args: Record<string, unknown>) {
    const input = JSON.stringify(args);
    if (Buffer.byteLength(input) > 32 * Bytes.KB) {
        return { error: "Simplify the drawing to fit in 32 KiB." };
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
                timeout: 3 * Millis.SECOND,
                killSignal: "SIGKILL",
                maxBuffer: 5 * Bytes.MB
            }
        );
        render.child.stdin!.on("error", swallow).end(input);
        const { stdout } = await render;
        if (!stdout.length) {
            return { error: "The renderer returned an empty file." };
        }
        return { name, contents: stdout };
    } catch {
        return { error: "Couldn't render the SVG. Check the format and size, then simplify it." };
    } finally {
        rendering = false;
    }
}
