import { execSync } from "child_process";
import { createConnection } from "node:net";
import { join } from "node:path";
import { text } from "node:stream/consumers";

import { gitCommitHash } from "__gitData__";

import { CommandContext, defineCommand } from "~/Commands";
import { DATA_DIR, Millis } from "~/constants";
import { silently } from "~/util/functions";
import { toCodeblock } from "~/util/text";

import { restart } from "./restart";

const IN_CONTAINER = !!process.env.VENBOT_CONTAINER;

async function updateContainer(reply: CommandContext["reply"]) {
    const message = await reply("Updating...");
    const socket = createConnection(join(DATA_DIR, "update.sock"));
    socket.setTimeout(10 * Millis.MINUTE, () => socket.destroy(new Error("Update timed out")));

    const revision = await text(socket).catch(console.error);
    if (!revision) {
        return message.edit({ content: "Update failed. Check the venbot-update service logs." });
    }

    if (revision.trim() === gitCommitHash) {
        return message.edit({ content: "Already up to date" });
    }

    await silently(message.edit({ content: "Updated!! Now restarting..." }));
    return restart(message.channelID, message.id);
}

defineCommand({
    name: "update",
    aliases: ["up"],
    description: "Update the bot",
    usage: null,
    ownerOnly: true,
    async execute({ reply }) {
        if (IN_CONTAINER) {
            return updateContainer(reply);
        }

        try {
            if (!execSync("git pull").toString().includes("Fast-forward")) return reply("Already up to date");

            const m = await reply("Updated!! Now restarting...");
            await restart(m.channelID, m.id);
        } catch (e) {
            console.error(e);
            reply("Failed to update: " + toCodeblock(String(e), ""));
        }
    }
});
