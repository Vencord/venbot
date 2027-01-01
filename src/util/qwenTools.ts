import type { Message } from "oceanic.js";

import { searchBrave, webSearchEnabled, webSearchFunction } from "~/util/braveSearch";
import { fetchPage, fetchPageEnabled, fetchPageFunction } from "~/util/fetchPage";
import { NOOP } from "~/util/functions";
import { completeQwen, parseToolArguments, type ChatMessage, type ToolCall } from "~/util/qwen";
import { dmFunction, runChatDm } from "~/util/qwenDm";
import { renderMedia, singleSongPitch, songFunction, svgFunction } from "~/util/qwenMedia";

type Attachment = { name: string; contents: Buffer };

const toolTemplates = [
    {
        definition: svgFunction,
        progress: "Drawing an image...",
        limit: 2,
        run: (args: Record<string, unknown>) => renderMedia("image.png", args)
    },
    {
        definition: songFunction,
        progress: "Making music...",
        limit: 2,
        run: (args: Record<string, unknown>) => renderMedia("song.ogg", args)
    },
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

async function runTool(
    call: ToolCall,
    tools: typeof toolTemplates,
    files: Map<string, Attachment>,
    reportProgress: (note: string) => void
) {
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
    const result = await tool.run(args);
    if ("contents" in result && result.contents) {
        files.set(result.name, result);

        const pitch = result.name === "song.ogg" && singleSongPitch(args.tracks);
        if (pitch && tool.limit > 0) {
            return {
                attached: result.name,
                note: `The only pitch in the score is ${pitch}. If the user wanted a melody, call render_song again with all its notes to replace this file. Keep it if a single pitch was intentional.`
            };
        }

        tool.limit = 0;
        return { attached: result.name };
    }
    return result;
}

interface AnswerOptions {
    reportProgress?: (note: string) => void;
    chat?: {
        msg: Message;
        history: Message[];
        isCurrentRequest: () => boolean;
    };
}

export async function generateQwenAnswer(messages: ChatMessage[], { reportProgress = NOOP, chat }: AnswerOptions) {
    const files = new Map<string, Attachment>();
    const tools = toolTemplates.map(tool => ({ ...tool }));

    function finish(text: string) {
        return { text: text || (files.size ? "Here you go!" : ""), files: [...files.values()] };
    }

    let retriedInvalidCall = false;
    for (let turn = 0; turn <= maxToolRounds; turn++) {
        if (chat && !chat.isCurrentRequest()) {
            return { text: "", files: [] };
        }

        const available = turn === maxToolRounds ? [] : tools.filter(tool => tool.limit > 0);
        const definitions = available.map(tool => tool.definition);
        // Never let untrusted web results trigger a DM.
        const dm = turn === 0 ? chat : undefined;
        const offered = dm ? [...definitions, dmFunction] : definitions;
        let choice;
        try {
            choice = await completeQwen(messages, offered);
        } catch (error) {
            if (files.size) break;
            if (error instanceof DOMException && error.name === "TimeoutError") {
                return finish("Qwen timed out. Please try again.");
            }
            throw error;
        }

        const { message: response, finish_reason: finishReason } = choice;
        const truncated = finishReason === "length";
        const calls = response.tool_calls;
        if (!truncated && calls?.length && offered.length && calls.every(call => call?.id && call.function?.name)) {
            if (files.size && !calls.some(call => offered.some(tool => tool.name === call.function.name))) {
                break;
            }

            messages.push(response);
            for (const call of calls) {
                if (chat && !chat.isCurrentRequest()) {
                    return { text: "", files: [] };
                }

                const result =
                    dm && call.function.name === dmFunction.name
                        ? await runChatDm(calls, dm.msg, dm.history)
                        : await runTool(call, available, files, reportProgress);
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
        if (!truncated && !calls?.length && !toolMarkup.test(answer ?? "")) {
            return finish(answer ?? "");
        }

        if (files.size || retriedInvalidCall) {
            break;
        }

        retriedInvalidCall = true;
        messages.push({
            role: "user",
            content: truncated
                ? "Your response was cut off. Retry more briefly. For music, use short loops, *N and durationSeconds."
                : "Please finish my original request. Call an available tool through the tool interface if needed, or answer in plain text."
        });
    }

    return finish(files.size ? "" : "Qwen could not finish the tool request.");
}
