import Fastify from "fastify";

import Config from "./config";
import { PROD } from "./constants";
import { registerAstraAuth } from "./http/astraAuth";
import { registerFrontend } from "./http/frontend";
import { registerStats } from "./http/stats";

const { enabled, port } = Config.httpServer;
const host = process.env.HTTP_HOST ?? "127.0.0.1";

export const fastify = Fastify({
    logger: !PROD && {
        transport: {
            target: "pino-pretty"
        }
    }
});

if (enabled) {
    if (Config.astra.enabled) {
        fastify.register(registerAstraAuth);
    }

    fastify.register(registerFrontend);
    fastify.register(registerStats, { prefix: "/api" });

    // defer listen to allow for fastify plugins to be registered before starting the server
    setImmediate(() => {
        fastify.listen({ port, host }, err => {
            if (err) {
                fastify.log.error(err);
                process.exit(1);
            }
        });
    });
}
