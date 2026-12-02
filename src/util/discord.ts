import {
    Client,
    CreateMessageOptions,
    DiscordRESTError,
    Member,
    Message,
    MessageTypes,
    PossiblyUncachedMessage,
    Role,
    User
} from "oceanic.js";

import Config from "~/config";
import { Millis, SUPPORT_ALLOWED_CHANNELS } from "~/constants";
import { Vaius } from "~/Vaius";

import { silently } from "./functions";
import { sleep, until } from "./time";

export const ID_REGEX = /^(?:<@!?)?(\d{17,20})>?$/;
export const USER_MENTION_REGEX = /<@!?(\d{17,20})>/;

// search for REPLYABLE: in discord code
export const ReplyableMessageTypes = new Set<MessageTypes>([
    0, 7, 19, 20, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 45, 46, 63
] as MessageTypes[]);

export const canReplyToMessage = (msg: Message) => ReplyableMessageTypes.has(msg.type);

export async function reply(msg: Message, opts: CreateMessageOptions | string): Promise<Message>;
export async function reply(
    msg: PossiblyUncachedMessage,
    opts: CreateMessageOptions | string,
    client: Client
): Promise<Message>;
export async function reply(
    msg: Message | PossiblyUncachedMessage,
    opts: CreateMessageOptions | string,
    client: Client = (msg as any).client
): Promise<Message> {
    if (typeof opts === "string")
        opts = {
            content: opts
        };

    try {
        return await client.rest.channels.createMessage(msg.channelID, {
            ...opts,
            messageReference: {
                messageID: msg.id,
                channelID: msg.channelID,
                guildID: msg.guildID!
            }
        });
    } catch (err) {
        if (err instanceof DiscordRESTError && err.message.includes("Unknown message")) {
            // user deleted the original message before bot could reply
            return client.rest.channels.createMessage(msg.channelID, opts);
        }

        throw err;
    }
}

export function getHighestRole({ guild, roles }: Member, filter?: (r: Role) => boolean) {
    if (!roles.length) return null;

    let resolvedRoles = roles.map(r => guild.roles.get(r)!);

    if (filter) resolvedRoles = resolvedRoles.filter(filter);

    return resolvedRoles.reduce((a, b) => (a.position > b.position ? a : b));
}

export function isSupportHelperOutsideSupport({ roles }: Member, channelId: string) {
    return (
        !SUPPORT_ALLOWED_CHANNELS.includes(channelId) &&
        roles.includes(Config.roles.helper) &&
        !roles.includes(Config.roles.mod)
    );
}

export const getHomeGuild = () => Vaius.guilds.get(Config.homeGuildId);

export async function getAsMemberInHomeGuild(userId: string) {
    const guild = getHomeGuild();
    if (!guild) return null;

    return guild.members.get(userId) ?? guild.getMember(userId).catch(() => null);
}

export async function sendDm(user: User, data: CreateMessageOptions) {
    const dm = await silently(user.createDM());
    if (!dm) return false;

    return dm.createMessage(data).catch(() => false as const);
}

export function formatEmoji(emoji: { id: string; name: string; animated: boolean }) {
    return `<${emoji.animated ? "a" : ""}:${emoji.name}:${emoji.id}>`;
}

export async function softBan(
    member: Member,
    deleteMessageSeconds: number,
    reason: string,
    dmNotification?: CreateMessageOptions
) {
    // Discord is bad at actually deleting messages when you ban
    // Possibly because of a race condition when the member is banned at the same time as sending more messages.
    // Muting then sleeping for a few seconds before banning to make sure no more messages are sending might help.

    await Promise.allSettled([
        member.edit({ communicationDisabledUntil: until(1 * Millis.HOUR), reason }),
        sleep(5 * Millis.SECOND), // Sometimes ban with deleteMessageSeconds fails to delete messages. Sleeping for a bit may help, to ensure no more messages are sent before banning.
        dmNotification && sendDm(member.user, dmNotification)
    ]);

    await member.ban({ reason: `Soft-ban: ${reason}`, deleteMessageSeconds });
    await member.unban(`Soft-ban removal: ${reason}`);
}

/**
 * Check if a message matches text anywhere (content, embeds or components)
 * `text` shouldn't be something like "description" to avoid false positives
 */
export function messageContainsText(msg: Message, text: string | RegExp) {
    const texts = [msg.content, JSON.stringify(msg.embeds), JSON.stringify(msg.components)];
    return texts.some(t => (typeof text === "string" ? t.toLowerCase().includes(text.toLowerCase()) : text.test(t)));
}
