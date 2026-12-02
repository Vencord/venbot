import type { Message } from "oceanic.js";

import { defineCommand } from "~/Commands";
import Config from "~/config";
import { Millis } from "~/constants";
import { buildSystemPrompt, canUseAi, formatAiResponse } from "~/util/ai";
import { searchBrave, webSearchEnabled, webSearchFunction } from "~/util/braveSearch";
import { fetchJson } from "~/util/fetch";
import { fetchPage, fetchPageEnabled, fetchPageFunction } from "~/util/fetchPage";
import { silently, swallow } from "~/util/functions";
import { handleError } from "~/util/handleError";

const model = "Huihui-Qwen3.8-27B-abliterated-UD-Q3_K_XL";
const completionsUrl = `${Config.qwen.baseUrl.replace(/\/+$/, "")}/chat/completions`;

interface ToolCall {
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

type ChatMessage =
    | { role: "system" | "user"; content: string }
    | AssistantMessage
    | { role: "tool"; tool_call_id: string; content: string };

const webTools = [
    {
        definition: webSearchFunction,
        limit: webSearchEnabled ? 1 : 0,
        run: (args: Record<string, unknown>) => searchBrave(args.query)
    },
    {
        definition: fetchPageFunction,
        limit: fetchPageEnabled ? 2 : 0,
        run: (args: Record<string, unknown>) => fetchPage(args.url)
    }
];

const toolMarkup = /<\/?(?:tool_calls?|function(?:_call)?|parameter)\b/i;
const maxToolRounds = 4;

async function complete(messages: ChatMessage[], options: Record<string, unknown>) {
    const response = await fetchJson<{ choices: Array<{ message: AssistantMessage }> }>(completionsUrl, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ model, messages, ...options }),
        signal: AbortSignal.timeout(3 * Millis.MINUTE)
    });
    return response.choices[0].message;
}

async function planTask(userMessages: ChatMessage[]): Promise<string[]> {
    const availableTools = webTools.filter(tool => tool.limit > 0).map(tool => tool.definition.name);
    const response = await complete(
        [
            {
                role: "system",
                content: [
                    "Plan the work for a Discord assistant. For quick questions return an empty steps array.",
                    "For longer tasks, split the actual work into two or three distinct steps, in order.",
                    "Write each step as one brief first-person sentence to show the user when that step begins.",
                    "Be specific. Only plan work the assistant can do in chat or with the available tools.",
                    `Available tools: ${availableTools.join(", ") || "none"}`,
                    "Do not solve the task."
                ].join("\n")
            },
            ...userMessages
        ],
        {
            chat_template_kwargs: { enable_thinking: false },
            max_tokens: 200,
            response_format: {
                type: "json_schema",
                json_schema: {
                    name: "task_plan",
                    schema: {
                        type: "object",
                        properties: {
                            steps: { type: "array", maxItems: 3, items: { type: "string" } }
                        },
                        required: ["steps"],
                        additionalProperties: false
                    }
                }
            }
        }
    );

    const { steps } = JSON.parse(response.content ?? "{}");
    if (!Array.isArray(steps) || steps.length < 2 || steps.length > 3) {
        return [];
    }
    return steps.every(step => typeof step === "string" && step.trim()) ? steps : [];
}

async function runTool(call: ToolCall, tools: typeof webTools) {
    const tool = tools.find(tool => tool.definition.name === call.function.name);
    if (!tool || tool.limit === 0) {
        return { error: "That tool is unavailable. Use an offered tool or answer with the information you have." };
    }

    let args: Record<string, unknown>;
    try {
        args = JSON.parse(call.function.arguments);
    } catch {
        return { error: "Tool arguments must be a JSON object." };
    }

    if (!args || typeof args !== "object" || Array.isArray(args)) {
        return { error: "Tool arguments must be a JSON object." };
    }

    tool.limit--;
    return tool.run(args);
}

async function generateAnswer(messages: ChatMessage[], tools: typeof webTools) {
    let retriedInvalidCall = false;
    for (let turn = 0; turn <= maxToolRounds; turn++) {
        const available = turn === maxToolRounds ? [] : tools.filter(tool => tool.limit > 0);
        const response = await complete(messages, {
            tools: available.map(tool => ({ type: "function", function: tool.definition })),
            tool_choice: available.length ? "auto" : "none",
            max_tokens: 4000
        });
        const calls = response.tool_calls;
        if (calls?.length && available.length && calls.every(call => call?.id && call.function?.name)) {
            messages.push(response);
            for (const call of calls) {
                const result = await runTool(call, available);
                messages.push({
                    role: "tool",
                    tool_call_id: call.id,
                    content: JSON.stringify(result)
                });
            }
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

async function runTask(messages: ChatMessage[], reportProgress: (note: string) => void) {
    const steps = await planTask(messages.filter(message => message.role === "user")).catch(() => []);
    const tools = webTools.map(tool => ({ ...tool }));

    for (const step of steps.slice(0, -1)) {
        reportProgress(step);
        messages.push({
            role: "user",
            content: `Work on this step of my request: ${step}\nRecord the findings needed for the remaining steps. Keep them concise.`
        });
        const findings = await generateAnswer(messages, tools);
        messages.push({ role: "assistant", content: findings });
    }

    const lastStep = steps.at(-1);
    if (lastStep) {
        reportProgress(lastStep);
        messages.push({
            role: "user",
            content: `Finish this step: ${lastStep}\nUse the findings so far to give the complete answer to my original request.`
        });
    }
    return generateAnswer(messages, tools);
}

defineCommand({
    name: "qwen",
    enabled: Config.qwen.enabled,
    description: "Fry my GPU",
    guildOnly: true,
    usage: "<message>",
    rawContent: true,
    rateLimit: 30 * Millis.SECOND,
    async execute(context, content) {
        const { msg, reply } = context;
        if (!canUseAi(msg.member.roles)) {
            return;
        }

        if (!content) {
            return reply(`Usage: ${context.prefix}qwen <message>`);
        }

        silently(msg.channel.sendTyping());
        const messages: ChatMessage[] = [
            {
                role: "system",
                content: await buildSystemPrompt(msg, "qwen")
            }
        ];
        if (msg.referencedMessage?.content) {
            messages.push({
                role: "user",
                content: `Quoted Discord message for context:\n${msg.referencedMessage.content}`
            });
        }
        messages.push({ role: "user", content });

        let progressMessage: Message | undefined;
        let latest = "";
        let nextUpdateAt = 0;
        let timer: NodeJS.Timeout | undefined;
        let pendingEdit = Promise.resolve();

        function reportProgress(note: string) {
            if (note === latest) {
                return;
            }
            latest = note;
            if (timer) {
                return;
            }

            timer = setTimeout(
                () => {
                    timer = undefined;
                    const update = formatAiResponse(msg, latest, model);
                    nextUpdateAt = Date.now() + 20 * Millis.SECOND;
                    pendingEdit = pendingEdit
                        .then(async () => {
                            progressMessage = await (progressMessage ? progressMessage.edit(update) : reply(update));
                        })
                        .catch(swallow);
                },
                Math.max(0, nextUpdateAt - Date.now())
            );
        }

        let answer: string;
        try {
            answer = await runTask(messages, reportProgress);
        } catch (error) {
            await handleError("Failed to get Qwen's response", error);
            answer = "Qwen could not finish this response. Please try again.";
        } finally {
            clearTimeout(timer);
            await pendingEdit;
        }

        const final = formatAiResponse(msg, answer, model);
        return progressMessage ? progressMessage.edit(final) : reply(final);
    }
});
