import type { Attachment, Message } from "oceanic.js";

import { defineCommand } from "~/Commands";
import Config from "~/config";
import { Bytes, Millis } from "~/constants";
import { buildSystemPrompt, canUseAi, formatAiResponse } from "~/util/ai";
import { searchBrave, webSearchEnabled, webSearchFunction } from "~/util/braveSearch";
import { readLimitedText } from "~/util/fetch";
import { fetchPage, fetchPageEnabled, fetchPageFunction } from "~/util/fetchPage";
import { silently, swallow } from "~/util/functions";
import { handleError } from "~/util/handleError";
import {
    completeQwen,
    getQwenImages,
    parseToolArguments,
    qwenMessageText,
    qwenModel,
    qwenUserMessage,
    type ChatMessage,
    type ToolCall
} from "~/util/qwen";
import { Err, Ok } from "~/util/Result";
import { toInlineCode } from "~/util/text";

const webTools = [
    {
        definition: webSearchFunction,
        progress: "Searching the web...",
        limit: webSearchEnabled ? 1 : 0,
        run: (args: Record<string, unknown>) =>
            searchBrave(args.query, query => console.log("[Qwen] search_web", JSON.stringify(query)))
    },
    {
        definition: fetchPageFunction,
        progress: "Reading a web page...",
        limit: fetchPageEnabled ? 2 : 0,
        run: (args: Record<string, unknown>) => fetchPage(args.url, url => console.log("[Qwen] fetch_page", url))
    }
];

const toolMarkup = /<\/?(?:tool_calls?|function(?:_call)?|parameter)\b/i;
const maxToolRounds = 4;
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

async function runTool(call: ToolCall, tools: typeof webTools, reportProgress: (note: string) => void) {
    const tool = tools.find(tool => tool.definition.name === call.function.name);
    if (!tool || tool.limit === 0) {
        return { error: "That tool is unavailable. Use an offered tool or answer with the information you have." };
    }

    const args = parseToolArguments(call);
    if (!args) {
        return { error: "Tool arguments must be a JSON object." };
    }

    reportProgress(tool.progress);
    tool.limit--;
    return tool.run(args);
}

async function generateAnswer(messages: ChatMessage[], reportProgress: (note: string) => void) {
    const tools = webTools.map(tool => ({ ...tool }));
    let retriedInvalidCall = false;
    for (let turn = 0; turn <= maxToolRounds; turn++) {
        const available = turn === maxToolRounds ? [] : tools.filter(tool => tool.limit > 0);
        const response = await completeQwen(
            messages,
            4000,
            available.map(tool => tool.definition)
        );
        const calls = response.tool_calls;
        if (calls?.length && available.length && calls.every(call => call?.id && call.function?.name)) {
            messages.push(response);
            for (const call of calls) {
                const result = await runTool(call, available, reportProgress);
                messages.push({
                    role: "tool",
                    tool_call_id: call.id,
                    content: JSON.stringify(result)
                });
            }
            reportProgress("Reviewing the tool results...");
            continue;
        }

        const answer = response.content?.trim();
        if (!calls?.length && !toolMarkup.test(answer ?? "")) {
            return answer || "Qwen returned an empty response.";
        }

        if (retriedInvalidCall) {
            break;
        }

        retriedInvalidCall = true;
        messages.push({
            role: "user",
            content:
                "Please finish my original request. Call an available tool through the tool interface if needed, or answer in plain text."
        });
    }

    return "Qwen could not finish the tool request.";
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

        let answer: string;
        try {
            answer = await generateAnswer(messages, reportProgress);
        } catch (error) {
            await handleError("Failed to get Qwen's response", error);
            answer = "Qwen could not finish this response. Please try again.";
        } finally {
            showProgress = false;
            clearTimeout(timer);
            await pendingEdit;
        }

        const final = formatAiResponse(msg, answer, qwenModel);
        return progressMessage ? progressMessage.edit(final) : reply(final);
    }
});
