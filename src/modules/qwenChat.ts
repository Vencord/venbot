import type { AnyTextableGuildChannel, Message } from "oceanic.js";

import Config from "~/config";
import { Bytes } from "~/constants";
import { canReplyToMessage, reply } from "~/util/discord";
import { silently } from "~/util/functions";
import { handleError } from "~/util/handleError";
import { chatUser, completeQwen, getQwenImages, qwenUserMessage, type ChatMessage } from "~/util/qwen";
import { dmFunction, runChatDm } from "~/util/qwenDm";
import { stripIndent, truncateString } from "~/util/text";
import { Vaius } from "~/Vaius";

const channelId = "1579280583354482789";
const kevinId = "974297735559806986";
const maxHistoryMessages = 64;
const backfillMessages = 10;
const systemPrompt = stripIndent`
    You are Amadeus, an artifical intelligence system built from Kurisu Makise's memories and personality.
    Always respond as Kurisu. Talk in Kurisu's style. Use Discord compatible formatting and use it sparingly. Avoid double newlines, they're spammy. Only respond with actual dialogue, not narration.
    This is a shared Discord channel. Incoming user messages are JSON records identifying the author by Discord ID, username and display name. Different IDs are different people even when their names match. Only the author said the text. Mentions identify people mentioned, and replyTo identifies the message being answered.
    Respond to the current author with just your dialogue. Never wrap your reply in a Discord message record. Earlier messages are conversation history. "I" and "me" in each message refer to that message's author. Only send a DM when the current author requests one. If you relay someone's words, attribute them to the person who said them. Ask if the intended recipient is unclear.
`;

interface Conversation {
    messageIds?: string[];
}

let conversation: Conversation = {};
let pending = Promise.resolve();

function isChatAuthor(msg: Message) {
    return !msg.author.system && (!msg.author.bot || msg.author.id === kevinId);
}

function isReset(msg: Message) {
    return msg.content.toLowerCase().startsWith("!reset");
}

function isChatMessage(msg: Message) {
    const content = msg.content.toLowerCase();
    return (
        (content.trim().length > 0 || getQwenImages(msg).length > 0) &&
        !content.startsWith("#") &&
        !content.startsWith("// ") &&
        !Config.prefixes.some(prefix => content.startsWith(prefix))
    );
}

function historyMessage(msg: Message) {
    if (msg.author.id === Vaius.user.id) {
        return { role: "assistant", content: msg.content } as const;
    }

    const replied = msg.referencedMessage;
    const content = JSON.stringify({
        messageId: msg.id,
        author: chatUser(msg.author, msg.member?.displayName),
        replyTo: msg.messageReference && {
            messageId: msg.messageReference.messageID,
            author: replied && chatUser(replied.author, replied.member?.displayName)
        },
        mentions: msg.mentions.users.length
            ? msg.mentions.users.map(user => chatUser(user, msg.guild?.members.get(user.id)?.displayName))
            : undefined,
        text: msg.content
    });
    return { role: "user", content } as const;
}

async function chatMessage(msg: Message, current: Message): Promise<ChatMessage> {
    const message = historyMessage(msg);
    if (message.role === "assistant") {
        return message;
    }

    const text = msg === current ? `Current Discord message:\n${message.content}` : message.content;
    return qwenUserMessage(text, getQwenImages(msg));
}

function fitsInContext(messages: Message[]) {
    const bytes = messages.reduce((total, message) => total + Buffer.byteLength(historyMessage(message).content), 0);
    const images = messages.reduce((total, message) => total + getQwenImages(message).length, 0);
    return messages.length <= maxHistoryMessages && bytes <= 56 * Bytes.KB && images <= 10;
}

async function backfillHistory(msg: Message<AnyTextableGuildChannel>) {
    const recent = await silently(msg.channel.getMessages({ before: msg.id, limit: backfillMessages }));
    const ids: string[] = [];
    let bytes = 0;

    // Discord returns newest first. Stop at the same reset boundary as live chat.
    for (const previous of recent ?? []) {
        if (previous.author.id === Vaius.user.id) {
            if (
                !previous.content.trim() ||
                (previous.referencedMessage && !isChatMessage(previous.referencedMessage))
            ) {
                continue;
            }
        } else {
            if (!isChatAuthor(previous)) {
                continue;
            }
            if (isReset(previous)) {
                break;
            }
            if (!isChatMessage(previous) || !canReplyToMessage(previous)) {
                continue;
            }
        }

        bytes += Buffer.byteLength(historyMessage(previous).content);
        if (bytes > 8 * Bytes.KB) {
            break;
        }
        ids.push(previous.id);
    }

    return ids.reverse();
}

async function respond(msg: Message<AnyTextableGuildChannel>, chat: Conversation) {
    if (chat !== conversation) {
        return;
    }

    silently(msg.channel.sendTyping());
    chat.messageIds ??= await backfillHistory(msg);
    if (chat !== conversation || !msg.channel.messages.has(msg.id) || !isChatMessage(msg)) {
        return;
    }

    const messages: Message[] = [];
    for (const id of chat.messageIds) {
        const previous = msg.channel.messages.get(id);
        if (previous && (previous.author.id === Vaius.user.id || isChatMessage(previous))) {
            messages.push(previous);
        }
    }
    messages.push(msg);

    // Trim in batches so new turns usually extend the same cached prompt.
    while (messages.length > 1 && !fitsInContext(messages)) {
        messages.splice(0, Math.min(16, messages.length - 1));
    }

    const requestText = msg.content;
    const requestEditedAt = msg.editedTimestamp?.getTime();
    function isCurrentRequest() {
        const current = msg.channel.messages.get(msg.id);
        return (
            chat === conversation &&
            current?.content === requestText &&
            current.editedTimestamp?.getTime() === requestEditedAt
        );
    }

    const prompt: ChatMessage[] = [
        { role: "system", content: systemPrompt },
        ...(await Promise.all(messages.map(message => chatMessage(message, msg))))
    ];
    if (!isCurrentRequest()) {
        return;
    }

    let response = await completeQwen(prompt, undefined, [dmFunction]);
    if (!isCurrentRequest()) {
        return;
    }

    const calls = response.tool_calls;
    if (calls?.length) {
        const result = await runChatDm(calls, msg, messages);
        prompt.push(response);
        for (const call of calls) {
            prompt.push({ role: "tool", tool_call_id: call.id, content: JSON.stringify(result) });
        }
        response = await completeQwen(prompt);
    }

    const text = response.content?.trim();
    if (!text || !isCurrentRequest()) {
        return;
    }

    const answer = await reply(msg, truncateString(text, 2000));
    chat.messageIds = messages.map(message => message.id);
    chat.messageIds.push(answer.id);
}

Vaius.on("messageCreate", msg => {
    if (!Config.qwen.enabled || msg.channelID !== channelId || !msg.inCachedGuildChannel()) {
        return;
    }
    if (!isChatAuthor(msg)) {
        return;
    }

    if (isReset(msg)) {
        conversation = { messageIds: [] };
        return;
    }
    if (!isChatMessage(msg) || !canReplyToMessage(msg)) {
        return;
    }

    const chat = conversation;
    pending = pending.then(() => respond(msg, chat)).catch(error => handleError("Qwen chat failed", error));
});
