import { CommandContext, defineCommand } from "~/Commands";
import Config from "~/config";
import { ExpressionType, ExpressionUsageType } from "~/db";
import { topExpressionUsers } from "~/db/leaderboards";
import { Paginator } from "~/util/Paginator";
import { toInlineCode, toTitle } from "~/util/text";

import { formatCountAndName } from "./shared";

const customEmojiRe = /<a?:\w+:(\d+)>/;

const makeLeaderboard =
    (usageType: ExpressionUsageType, expressionType = ExpressionType.EMOJI) =>
    async ({ msg, reply }: CommandContext, emoji: string) => {
        let name = emoji;
        let id: string | undefined;
        if (expressionType === ExpressionType.EMOJI) {
            id = customEmojiRe.exec(emoji)?.[1] ?? emoji;
        } else {
            const sticker = msg.stickerItems?.[0];
            if (sticker) {
                ({ name, id } = sticker);
            }
        }

        if (!id) return reply(`Did you forget to specify the ${expressionType}?`);

        if (Config.httpServer.domain) {
            const url = new URL(Config.httpServer.domain);
            if (usageType === ExpressionUsageType.REACTION) {
                url.pathname = "/reactions";
            } else {
                url.pathname = expressionType === ExpressionType.STICKER ? "/stickers" : "/emojis";
            }
            url.searchParams.set("id", id);

            return reply(url.href);
        }

        const stats = await topExpressionUsers(expressionType, usageType, id).execute();

        if (!stats.length)
            return reply(
                `Either no one has used ${customEmojiRe.test(name) ? name : toInlineCode(name)} yet, or it's not a valid ${expressionType}! ` +
                    `Keep in mind that I only track ${expressionType}s from this server :3`
            );

        const myCount = stats.find(u => u.userId === msg.author.id)?.count ?? 0;

        const paginator = new Paginator(
            toTitle(`Top  ${name}  ${usageType === ExpressionUsageType.MESSAGE ? "Users" : "Reactors"}`),
            stats,
            20,
            users => {
                let result = formatCountAndName(
                    users.map(({ count, userId }) => [
                        count.toString(),
                        userId === msg.author.id ? `**>> <@${userId}> <<**` : `<@${userId}>`
                    ])
                );

                if (!users.some(u => u.userId === msg.author.id)) {
                    result += "\n\n" + formatCountAndName([[myCount.toString(), "You"]]);
                }
                return result;
            },
            `used by ${stats.length} users •  used ${stats[0].totalCount} times`
        );

        await paginator.create(msg);
    };

defineCommand({
    name: "emoji-leaderboard",
    aliases: ["elb", "e-lb", "emojilb", "emoji-lb", "whoused", "wu"],
    description: "Check who sent an emoji the most",
    usage: "<emoji>",
    execute: makeLeaderboard(ExpressionUsageType.MESSAGE)
});

defineCommand({
    name: "reaction-leaderboard",
    aliases: ["rlb", "r-lb", "reactionlb", "reaction-lb", "whoreacted", "wr"],
    description: "Check who reacted with an emoji the most",
    usage: "<emoji>",
    execute: makeLeaderboard(ExpressionUsageType.REACTION)
});

defineCommand({
    name: "sticker-leaderboard",
    aliases: ["slb", "s-lb", "stickerlb", "sticker-lb"],
    description: "Check who sent a sticker the most",
    usage: "<sticker>",
    execute: makeLeaderboard(ExpressionUsageType.MESSAGE, ExpressionType.STICKER)
});
