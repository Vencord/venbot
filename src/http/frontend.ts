import { readFile, readdir } from "fs/promises";
import { extname, join } from "path";

import { gitRemote } from "__gitData__";
import type { FastifyInstance, FastifyReply } from "fastify";

import { makeLazy } from "~/util/lazy";

const directory = "dist/frontend";
let getIndex = makeLazy(() => readFile(join(directory, "index.html"), "utf8"));

const contentTypes = {
    ".js": "application/javascript",
    ".css": "text/css",
    ".txt": "text/plain",
    ".png": "image/png",
    ".woff2": "font/woff2"
};

export async function sendLinkResult(reply: FastifyReply, status: number, message: string) {
    const text = message.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
    const result = `<template id="link-result" data-status="${status}">${text}</template>`;
    const html = (await getIndex()).replace("</head>", () => result + "</head>");

    return reply
        .status(status)
        .header("Cache-Control", "no-store")
        .header("Referrer-Policy", "no-referrer")
        .type("text/html")
        .send(html);
}

export async function registerFrontend(server: FastifyInstance) {
    for (const route of ["/", "/xp", "/emojis", "/stickers", "/reactions", "/stats"]) {
        server.get(route, async (_req, reply) => reply.type("text/html").send(await getIndex()));
    }

    server.get("/source", (_req, reply) => reply.redirect(gitRemote));

    if (process.env.VENBOT_VITE) {
        const { registerVite } = await import("#frontend-dev");
        getIndex = await registerVite(server);
        return;
    }

    for (const name of await readdir(join(directory, "assets"))) {
        const contentType = contentTypes[extname(name)];
        server.get(`/assets/${name}`, async (_req, reply) => {
            const asset = await readFile(join(directory, "assets", name));
            return reply.header("Cache-Control", "public, max-age=31536000, immutable").type(contentType).send(asset);
        });
    }
}
