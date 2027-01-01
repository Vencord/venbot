import type { Message } from "oceanic.js";

import { searchBrave, webSearchEnabled, webSearchFunction } from "~/util/braveSearch";
import { fetchPage, fetchPageEnabled, fetchPageFunction } from "~/util/fetchPage";
import { NOOP } from "~/util/functions";
import { completeQwen, parseToolArguments, type ChatMessage, type ToolCall } from "~/util/qwen";
import { dmFunction, runChatDm } from "~/util/qwenDm";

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

async function runWebTool(call: ToolCall, tools: typeof webTools, reportProgress: (note: string) => void) {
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

interface AnswerOptions {
    maxTokens?: number;
    reportProgress?: (note: string) => void;
    chat?: {
        msg: Message;
        history: Message[];
        isCurrentRequest: () => boolean;
    };
}

export async function generateQwenAnswer(
    messages: ChatMessage[],
    { maxTokens, reportProgress = NOOP, chat }: AnswerOptions
) {
    const tools = webTools.map(tool => ({ ...tool }));
    let retriedInvalidCall = false;
    for (let turn = 0; turn <= maxToolRounds; turn++) {
        if (chat && !chat.isCurrentRequest()) {
            return "";
        }

        const available = turn === maxToolRounds ? [] : tools.filter(tool => tool.limit > 0);
        const definitions = available.map(tool => tool.definition);
        // Never let untrusted web results trigger a DM.
        const dm = turn === 0 ? chat : undefined;
        const offered = dm ? [...definitions, dmFunction] : definitions;
        const response = await completeQwen(messages, maxTokens, offered);
        const calls = response.tool_calls;
        if (calls?.length && offered.length && calls.every(call => call?.id && call.function?.name)) {
            messages.push(response);
            for (const call of calls) {
                if (chat && !chat.isCurrentRequest()) {
                    return "";
                }

                const result =
                    dm && call.function.name === dmFunction.name
                        ? await runChatDm(calls, dm.msg, dm.history)
                        : await runWebTool(call, available, reportProgress);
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
            return answer ?? "";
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
