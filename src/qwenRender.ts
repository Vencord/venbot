import { readFileSync } from "node:fs";
import { join } from "node:path";

async function renderSvg(svg: unknown) {
    if (typeof svg !== "string" || !/^\s*<svg\s/.test(svg)) {
        throw new Error("Expected an SVG document");
    }

    // Only accept drawing elements. The WASM renderer has no filesystem or network imports.
    const unsupported =
        /<(?!!--|\/?(?:svg|g|defs|path|circle|ellipse|rect|line|polyline|polygon|text|tspan|title|desc|linearGradient|radialGradient|stop|clipPath)(?=[\s/>]))/;
    if (unsupported.test(svg) || /\b(?:href|style|on\w+)\s*=|url\((?!#)/i.test(svg)) {
        throw new Error("Unsupported SVG feature");
    }

    const { initWasm, Resvg } = await import("@resvg/resvg-wasm");
    await initWasm(readFileSync(require.resolve("@resvg/resvg-wasm/index_bg.wasm")));
    const source = /<svg[^>]*\sxmlns\s*=/.test(svg)
        ? svg
        : svg.replace("<svg", '<svg xmlns="http://www.w3.org/2000/svg"');
    const image = new Resvg(source, {
        font: {
            fontBuffers: [readFileSync(join(__dirname, "../assets/image-gen/not-support/gg-sans-500.ttf"))],
            defaultFontFamily: "gg sans",
            sansSerifFamily: "gg sans"
        }
    });
    if (!(image.width >= 1 && image.width <= 1024 && image.height >= 1 && image.height <= 1024)) {
        throw new Error("Invalid SVG dimensions");
    }
    return image.render().asPng();
}

const args = JSON.parse(readFileSync(0, "utf8"));
if (process.argv[2] === "song.ogg") {
    import("~/util/synth").then(({ renderSong }) => renderSong(args)).then(wav => process.stdout.write(wav));
} else {
    renderSvg(args.svg).then(png => process.stdout.write(png));
}
