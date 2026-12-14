import { readFile } from "fs/promises";
import { join } from "path";

import type { FastifyInstance } from "fastify";
import { createServer } from "vite";

export async function registerVite(server: FastifyInstance) {
    const vite = await createServer({
        root: import.meta.dirname,
        appType: "custom",
        server: {
            middlewareMode: true,
            ws: { server: server.server }
        }
    });

    server.addHook("onClose", () => vite.close());
    server.get("/*", (request, reply) => {
        vite.middlewares(request.raw, reply.raw, error => {
            if (error) {
                reply.send(error);
            } else {
                reply.callNotFound();
            }
        });
    });

    return async () => {
        const html = await readFile(join(import.meta.dirname, "index.html"), "utf8");
        return vite.transformIndexHtml("/", html);
    };
}
