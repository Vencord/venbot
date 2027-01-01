import type { Attachment, Message, User } from "oceanic.js";
import sharp from "sharp";

import Config from "~/config";
import { Bytes, Millis } from "~/constants";
import { fetchBuffer, fetchJson } from "~/util/fetch";

export const qwenModel = "qwen4-35b-a3b";
const completionsUrl = `${Config.qwen.baseUrl.replace(/\/+$/, "")}/chat/completions`;
const imageCache = new WeakMap<Attachment, string>();
const maxImageEdge = 768;
const maxSourcePixels = 32_000_000;

type ContentPart = { type: "text"; text: string } | { type: "image_url"; image_url: { url: string } };

export interface ToolCall {
    id: string;
    type: "function";
    function: {
        name: string;
        arguments: string;
    };
}

interface AssistantMessage {
    role: "assistant";
    content: string | null;
    tool_calls?: ToolCall[];
}

export type ChatMessage =
    | { role: "system"; content: string }
    | { role: "user"; content: string | ContentPart[] }
    | AssistantMessage
    | { role: "tool"; tool_call_id: string; content: string };

export function chatUser(user: User, displayName?: string) {
    return {
        id: user.id,
        username: user.username,
        displayName: displayName ?? user.globalName ?? user.username
    };
}

export function formatQwenMention(user: User) {
    return `@${user.username} (${user.id})`;
}

export function qwenMessageText(msg: Message, text = msg.content) {
    return text.replace(/<a?:(\w+):\d{17,20}>/g, ":$1:").replace(/<(@!?|@&|#)(\d{17,20})>/g, (mention, type, id) => {
        const { guild } = msg;
        if (type === "@&") {
            const role = guild?.roles.get(id);
            return role ? `@${role.name} (role ${id})` : mention;
        }

        if (type === "#") {
            const channel = guild?.channels.get(id);
            if (!guild || !channel) return mention;

            // A shared chat shouldn't reveal private channel names.
            const visible =
                channel.permissionOverwrites.get(guild.id)?.json.VIEW_CHANNEL ??
                guild.roles.get(guild.id)?.permissions.has("VIEW_CHANNEL");
            return visible ? `#${channel.name} (${id})` : mention;
        }

        const user = msg.mentions.users.find(user => user.id === id) ?? guild?.members.get(id)?.user;
        return user ? formatQwenMention(user) : mention;
    });
}

export function getQwenImages(msg: Message) {
    return msg.attachments.filter(attachment =>
        attachment.contentType
            ? attachment.contentType.startsWith("image/")
            : /\.(?:png|jpe?g|webp|gif|avif)$/i.test(attachment.filename)
    );
}

function imageSource(image: Attachment) {
    // Use Discord's preview for large uploads and formats that Sharp may not decode locally.
    const pixels = (image.width ?? 0) * (image.height ?? 0);
    if (
        image.size <= 8 * Bytes.MB &&
        pixels <= maxSourcePixels &&
        /^image\/(?:png|jpeg|webp|gif|avif)$/.test(image.contentType ?? "")
    ) {
        return image.url;
    }

    const url = new URL(image.proxyURL);
    url.searchParams.set("format", "jpeg");
    if (image.width && image.height) {
        const scale = Math.min(1, maxImageEdge / Math.max(image.width, image.height));
        url.searchParams.set("width", String(Math.max(1, Math.round(image.width * scale))));
        url.searchParams.set("height", String(Math.max(1, Math.round(image.height * scale))));
    }
    return url;
}

async function imagePart(image: Attachment): Promise<ContentPart> {
    const cached = imageCache.get(image);
    if (cached) {
        return { type: "image_url", image_url: { url: cached } };
    }

    try {
        const input = await fetchBuffer(imageSource(image), { signal: AbortSignal.timeout(15 * Millis.SECOND) });
        const thumbnail = await sharp(input, { autoOrient: true, limitInputPixels: maxSourcePixels })
            .resize({ width: maxImageEdge, height: maxImageEdge, fit: "inside", withoutEnlargement: true })
            .flatten({ background: "white" })
            .jpeg()
            .toBuffer();

        const dataUrl = `data:image/jpeg;base64,${thumbnail.toString("base64")}`;
        imageCache.set(image, dataUrl);
        return { type: "image_url", image_url: { url: dataUrl } };
    } catch {
        return { type: "text", text: "[This image attachment could not be loaded.]" };
    }
}

export async function qwenUserMessage(text: string, images: Attachment[]): Promise<ChatMessage> {
    if (!images.length) {
        return { role: "user", content: text };
    }

    const parts = await Promise.all(images.map(imagePart));
    return { role: "user", content: [{ type: "text", text }, ...parts] };
}

export function parseToolArguments(call: ToolCall): Record<string, unknown> | undefined {
    try {
        const args = JSON.parse(call.function.arguments);
        if (args && typeof args === "object" && !Array.isArray(args)) {
            return args;
        }
    } catch {
        return undefined;
    }
}

interface CompletionChoice {
    message: AssistantMessage;
    finish_reason: string;
}

export async function completeQwen(
    messages: ChatMessage[],
    tools: { name: string; description: string; parameters: object }[] = []
) {
    const response = await fetchJson<{ choices: CompletionChoice[] }>(completionsUrl, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            model: qwenModel,
            cache_prompt: true,
            messages,
            chat_template_kwargs: { reasoning_effort: "low" },
            tools: tools.map(definition => ({ type: "function", function: definition })),
            tool_choice: tools.length ? "auto" : "none",
            max_tokens: 4000
        }),
        signal: AbortSignal.timeout(3 * Millis.MINUTE)
    });
    return response.choices[0];
}
