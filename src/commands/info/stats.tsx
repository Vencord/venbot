import { gitRemote } from "__gitData__";
import { ActionRow, Button, ButtonStyles } from "~components";

import { defineCommand } from "~/Commands";
import { getBotStats } from "~/util/botStats";
import { makeEmbedSpaces, toInlineCode } from "~/util/text";

defineCommand({
    name: "stats",
    aliases: ["info", "st"],
    description: "Display information about the bot",
    usage: null,
    async execute({ reply, msg: { client } }) {
        const stats = getBotStats();
        const rows = [
            ["Venbot Version", `[${toInlineCode(stats.version)}](${stats.commitUrl})`],
            ["Node.js", toInlineCode(stats.nodeVersion)],
            ["Up Since", `<t:${stats.startedAt}:R>`],
            ["Cached Users", stats.cachedUsers],
            ["RAM Usage", `${stats.memoryMB} MB`]
        ] as const;

        const longestKeyLength = Math.max(...rows.map(([key]) => key.length));

        const description = rows
            .map(
                ([key, value]) =>
                    `**${toInlineCode(` ${key.padEnd(longestKeyLength, " ")} `)}**${makeEmbedSpaces(3)}${value}`
            )
            .join("\n");

        return reply({
            embeds: [
                {
                    author: {
                        name: `${client.user.username}`,
                        iconURL: client.user.avatarURL(undefined, 128)
                    },
                    description
                }
            ],
            components: (
                <>
                    <ActionRow>
                        <Button style={ButtonStyles.LINK} url={gitRemote}>
                            Source Code
                        </Button>
                    </ActionRow>
                </>
            )
        });
    }
});
