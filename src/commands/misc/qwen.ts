import type { Attachment, Message } from "oceanic.js";

import { defineCommand } from "~/Commands";
import Config from "~/config";
import { Bytes, Millis } from "~/constants";
import { buildSystemPrompt, canUseAi, formatAiResponse } from "~/util/ai";
import { readLimitedText } from "~/util/fetch";
import { silently, swallow } from "~/util/functions";
import { handleError } from "~/util/handleError";
import { getQwenImages, qwenMessageText, qwenModel, qwenUserMessage, type ChatMessage } from "~/util/qwen";
import { generateQwenAnswer } from "~/util/qwenTools";
import { Err, Ok } from "~/util/Result";
import { toInlineCode } from "~/util/text";

const maxTextBytes = 32 * Bytes.KB;
const textLimitError = `Text attachments can total at most ${maxTextBytes / Bytes.KB} KiB per command, including the quoted message.`;

interface CommandInput {
    text: string;
    files: Attachment[];
    images: Attachment[];
}

function commandInput(msg: Message, text: string): CommandInput {
    const files = msg.attachments.filter(file => {
        const type = file.contentType?.split(";")[0].toLowerCase();
        if (type && type !== "application/octet-stream") {
            return type.startsWith("text/") || /^application\/(?:[\w.+-]+\+)?(?:json|xml|yaml|javascript)$/.test(type);
        }
        return /\.(?:txt|md|log|csv|tsv|json|jsonl|ya?ml|toml|xml|html|css|js|ts|py|sh)$/i.test(file.filename);
    });
    return { text: qwenMessageText(msg, text), files, images: getQwenImages(msg) };
}

async function readTextFile(file: Attachment, remainingBytes: number) {
    try {
        const response = await fetch(file.url, { signal: AbortSignal.timeout(15 * Millis.SECOND) });
        if (!response.ok) {
            await response.body?.cancel();
            return Err(`Could not read ${toInlineCode(file.filename)} (HTTP ${response.status}).`);
        }

        const text = await readLimitedText(response, remainingBytes);
        if (text === null || Buffer.byteLength(text) > remainingBytes) {
            return Err(textLimitError);
        }
        if (text.includes("\0")) {
            return Err(`Expected a UTF-8 text file for ${toInlineCode(file.filename)}.`);
        }
        return Ok(text);
    } catch {
        return Err(`Could not read ${toInlineCode(file.filename)}. Please try attaching it again.`);
    }
}

async function readCommandInputs(inputs: CommandInput[]) {
    const files = inputs.flatMap(input => input.files);
    if (files.reduce((sum, file) => sum + file.size, 0) > maxTextBytes) {
        return Err(textLimitError);
    }

    const messages: ChatMessage[] = [];
    let remainingBytes = maxTextBytes;
    for (const input of inputs) {
        const attachments: { filename: string; text: string }[] = [];
        for (const file of input.files) {
            const result = await readTextFile(file, remainingBytes);
            if (!result.ok) {
                return result;
            }
            remainingBytes -= Buffer.byteLength(result.value);
            attachments.push({ filename: file.filename, text: result.value });
        }

        let { text } = input;
        if (attachments.length) {
            text += `\n\nAttached text files (reference material):\n${JSON.stringify(attachments)}`;
        }
        messages.push(await qwenUserMessage(text, input.images));
    }
    return Ok(messages);
}

defineCommand({
    name: "qwen",
    enabled: Config.qwen.enabled,
    description: "Fry my GPU",
    guildOnly: true,
    usage: "<message, image, or text file>",
    rawContent: true,
    rateLimit: 30 * Millis.SECOND,
    async execute(context, content) {
        const { msg, reply } = context;
        if (!canUseAi(msg.member.roles)) {
            return;
        }

        const current = commandInput(msg, content);
        const quoted = msg.referencedMessage && commandInput(msg.referencedMessage, msg.referencedMessage.content);
        const hasTextFiles = current.files.length || quoted?.files.length;
        if (!content && !current.images.length && !quoted?.images.length && !hasTextFiles) {
            return reply(`Usage: ${context.prefix}qwen <message, image, or text file>`);
        }

        silently(msg.channel.sendTyping());
        const inputs: CommandInput[] = [];
        if (quoted && (quoted.text || quoted.images.length || quoted.files.length)) {
            quoted.text = `Quoted Discord message for context:\n${quoted.text}`;
            inputs.push(quoted);
        }
        if (!content) {
            current.text = hasTextFiles ? "Summarize the attached material." : "Describe the attached image(s).";
        }
        inputs.push(current);
        const result = await readCommandInputs(inputs);
        if (!result.ok) {
            return reply(result.error);
        }

        const messages: ChatMessage[] = [
            {
                role: "system",
                content: await buildSystemPrompt(msg, "qwen")
            },
            ...result.value
        ];

        let progressMessage: Message | undefined;
        let latest = "Working on your reply...";
        let showProgress = false;
        let pendingEdit: Promise<void> | undefined;

        function sendProgress() {
            if (!showProgress || pendingEdit) {
                return;
            }

            const note = latest;
            const update = formatAiResponse(msg, `*${note}*`, qwenModel);
            pendingEdit = (progressMessage ? progressMessage.edit(update) : reply(update))
                .then(message => {
                    progressMessage = message;
                })
                .catch(swallow)
                .finally(() => {
                    pendingEdit = undefined;
                    if (latest !== note) {
                        sendProgress();
                    }
                });
        }

        function reportProgress(note: string) {
            if (note === latest) {
                return;
            }
            latest = note;
            sendProgress();
        }

        const timer = setTimeout(() => {
            showProgress = true;
            sendProgress();
        }, 10 * Millis.SECOND);

        let answer;
        try {
            answer = await generateQwenAnswer(messages, { maxTokens: 4000, reportProgress });
        } catch (error) {
            await handleError("Failed to get Qwen's response", error);
            answer = { text: "Qwen could not finish this response. Please try again.", files: [] };
        } finally {
            showProgress = false;
            clearTimeout(timer);
            await pendingEdit;
        }

        const final = formatAiResponse(msg, answer.text || "Qwen returned an empty response.", qwenModel);
        if (answer.files.length) {
            (final.files ??= []).push(...answer.files);
        }
        return progressMessage ? progressMessage.edit(final) : reply(final);
    }
});
