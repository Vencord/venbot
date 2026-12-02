import parseDuration from "parse-duration";

import { defineCommand } from "~/Commands";
import Config from "~/config";
import { Millis } from "~/constants";
import { isSupportHelperOutsideSupport } from "~/util/discord";
import { silently } from "~/util/functions";
import { msToHumanReadable, toCodeblock } from "~/util/text";
import { until } from "~/util/time";

import { getHighestRolePosition, logUserRestriction, ModerationColor, parseUserIdsAndReason } from "./utils";

defineCommand({
    name: "mute",
    aliases: ["timeout", "shut", "shush", "silence"],
    description: "Mute one or more users",
    usage: "<duration> <user> [user...] [reason]",
    guildOnly: true,
    allowedRoles: [Config.roles.mod, Config.roles.helper],
    async execute({ msg, reply }, durationString, ...args) {
        if (isSupportHelperOutsideSupport(msg.member, msg.channelID)) {
            return reply("For support helpers, this command can only be used in support channels");
        }

        const duration = parseDuration(durationString);

        const maxDuration = msg.member.roles.includes(Config.roles.mod) ? 28 * Millis.DAY : 3 * Millis.HOUR;

        if (duration == null || duration < 1 || duration > maxDuration) {
            return reply(`Duration must be a valid time span not longer than ${msToHumanReadable(maxDuration)}`);
        }

        const durationText = msToHumanReadable(duration);

        let { ids, reason, hasCustomReason } = parseUserIdsAndReason(args);
        if (!ids.length && msg.referencedMessage) {
            ids.push(msg.referencedMessage.author.id);
            if (!hasCustomReason) reason = `Muted for message: "${msg.referencedMessage.content.slice(0, 400)}"`;
        }

        if (!ids.length) return reply("Gimme some users dummy");

        const reasonWithMod = `${msg.author.tag}: ${reason}`;

        const members = await msg.guild.requestMembers({ userIDs: ids });
        const authorHighestRolePosition = getHighestRolePosition(msg.member);

        const mutedUsers = [] as string[];
        const fails = ids
            .filter(id => !members.some(m => m.id === id))
            .map(id => `Failed to mute **${id}**: User not found`);

        await Promise.all(
            members.map(async member => {
                if (getHighestRolePosition(member) >= authorHighestRolePosition) {
                    fails.push(`Failed to mute **${member.tag}** (${member.mention}): You can't mute that person!`);
                    return;
                }

                silently(
                    member.user.createDM().then(dm =>
                        dm.createMessage({
                            content: `You have been muted on the Vencord Server for ${durationText} by ${msg.author.tag.replaceAll("_", "\\_")}.\n## Reason:\n${toCodeblock(reasonWithMod)}`
                        })
                    )
                );

                await member
                    .edit({ communicationDisabledUntil: until(duration), reason: reasonWithMod })
                    .then(() => mutedUsers.push(`**${member.tag}** (${member.mention})`))
                    .catch(e => fails.push(`Failed to mute **${member.tag}** (${member.mention}): \`${String(e)}\``));

                logUserRestriction({
                    title: "Muted User",
                    user: member.user,
                    id: member.id,
                    reason,
                    moderator: msg.author,
                    jumpLink: msg.jumpLink,
                    color: ModerationColor.Light,
                    expires: new Date(Date.now() + duration)
                });
            })
        );

        let content = fails.join("\n") || "Done!";
        if (mutedUsers.length) {
            content += `\n\nMuted ${mutedUsers.join(", ")} for ${durationText}`;
        }

        return reply(content);
    }
});
