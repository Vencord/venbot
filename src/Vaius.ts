import { Client, GATEWAY_VERSION, REST_VERSION } from "oceanic.js";

import Config from "./config";

const { useStaging } = Config;

export const Vaius = new Client({
    auth: "Bot " + Config.token,
    rest: useStaging
        ? {
              baseURL: `http://127.0.0.1:8787/api/v${REST_VERSION}`,
              host: "staging.discord.co"
          }
        : undefined,
    gateway: {
        intents: ["ALL_NON_PRIVILEGED", "MESSAGE_CONTENT", "GUILD_MEMBERS"],
        ...(useStaging
            ? {
                  override: {
                      url: async () => `wss://staging-gateway.discord.co/?v=${GATEWAY_VERSION}&encoding=json`
                  },
                  ws: {
                      origin: "wss://staging-gateway.discord.co",
                      host: "staging-gateway.discord.co"
                  }
              }
            : {})
    },
    allowedMentions: {
        everyone: false,
        repliedUser: false,
        roles: false,
        users: false
    }
});
