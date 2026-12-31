import { MessageFlags, type Message, type User } from "oceanic.js";

import { ID_REGEX, sendDm } from "./discord";
import { chatUser, formatQwenMention, parseToolArguments, type ToolCall } from "./qwen";
import { Err, Ok } from "./Result";

export const dmFunction = {
    name: "dm",
    description:
        "Send one plain-text Discord DM when the latest speaker asks you to message someone. " +
        "Use the recipient as the speaker wrote it. For 'DM me', always pass 'me'. " +
        "Use 'reply-author' if they mean the author of the message they replied to. Ask if it is unclear.",
    parameters: {
        type: "object",
        properties: {
            recipient: {
                type: "string",
                description:
                    "Use 'me', 'reply-author', a name from chat, or an exact mention or ID written in the conversation."
            },
            text: { type: "string", description: "The message to deliver.", minLength: 1, maxLength: 2000 }
        },
        required: ["recipient", "text"],
        additionalProperties: false
    }
};

function resolveRecipient(recipient: string, history: Message[], request: Message) {
    if (recipient.toLowerCase() === "me") {
        return Ok(chatUser(request.author, request.member?.displayName));
    }
    if (recipient === "reply-author") {
        const replied = request.referencedMessage;
        if (!replied) {
            return Err("The current message has no available reply author. Ask who should receive the DM.");
        }
        return Ok(chatUser(replied.author, replied.member?.displayName));
    }

    const id = ID_REGEX.exec(recipient)?.[1];
    if (id) {
        if (!history.some(message => message.content.match(/\d+/g)?.includes(id))) {
            return Err("Nobody supplied that ID. Ask for the intended recipient's mention.");
        }
        const member = request.guild?.members.get(id);
        const user = member?.user ?? request.client.users.get(id);
        return Ok(user ? chatUser(user, member?.displayName) : { id });
    }

    const name = recipient.replace(/^@/, "").toLowerCase();
    const matches = new Map<string, ReturnType<typeof chatUser>>();
    function matchUser(user: User, displayName?: string) {
        const names = [user.username, user.globalName, displayName];
        if (recipient === formatQwenMention(user) || names.some(alias => alias?.toLowerCase() === name)) {
            matches.set(user.id, chatUser(user, displayName));
        }
    }

    for (const msg of history) {
        matchUser(msg.author, msg.member?.displayName);
        if (msg.referencedMessage) {
            matchUser(msg.referencedMessage.author, msg.referencedMessage.member?.displayName);
        }
        for (const user of msg.mentions.users) {
            matchUser(user, msg.guild?.members.get(user.id)?.displayName);
        }
    }

    if (matches.size === 1) {
        return Ok([...matches.values()][0]);
    }
    if (matches.size > 1) {
        return Err("Several users match that name. Ask for a Discord mention or user ID.");
    }
    return Err("No user in this chat matches that name. Ask for a Discord mention or user ID.");
}

export async function runChatDm(calls: ToolCall[], msg: Message, history: Message[]) {
    if (calls.length !== 1 || calls[0].function?.name !== dmFunction.name) {
        return Err("Only one dm call with one recipient is supported per request.");
    }

    const args = parseToolArguments(calls[0]);
    if (typeof args?.recipient !== "string" || !args.recipient.trim()) {
        return Err("Missing recipient. Ask for a mention, user ID, or name from this chat.");
    }
    if (typeof args.text !== "string" || !args.text.trim() || args.text.length > 2000) {
        return Err("DM text must be nonempty and at most 2000 characters.");
    }

    const recipient = resolveRecipient(args.recipient.trim(), history, msg);
    if (!recipient.ok) {
        return recipient;
    }

    const sent = await sendDm(recipient.value.id, {
        content: args.text,
        flags: MessageFlags.SUPPRESS_EMBEDS,
        nonce: msg.id,
        enforceNonce: true
    });

    console.log(`${sent ? "DM sent successfully" : "Failed to send DM"} to ${recipient.value.id}\n${args.text}`);
    if (!sent) {
        return Err("The DM could not be delivered.");
    }

    return Ok({ requestedBy: chatUser(msg.author, msg.member?.displayName), deliveredTo: recipient.value });
}
