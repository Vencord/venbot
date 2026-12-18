import { defineCommand } from "~/Commands";
import { Millis } from "~/constants";
import { silently } from "~/util/functions";
import { truncateString } from "~/util/text";

const accessToken = process.env.ASTRA_CHATGPT_ACCESS_TOKEN;
const model = "gpt-6.3-astra";

async function askAstra(prompt: string, token: string) {
    const response = await fetch("https://api.openai.com/v1/responses", {
        method: "POST",
        headers: {
            Authorization: `Bearer ${token}`,
            "Content-Type": "application/json"
        },
        redirect: "error",
        signal: AbortSignal.timeout(Millis.MINUTE),
        body: JSON.stringify({
            model,
            input: [{ role: "user", content: prompt }],
            reasoning: { effort: "low" },
            max_output_tokens: 1024,
            store: false,
            stream: true
        })
    });

    if (!response.ok || !response.body) {
        await response.body?.cancel();
        return `Astra request failed (HTTP ${response.status}). Check the ChatGPT access token and model access.`;
    }

    let pending = "";
    let answer = "";

    for await (const chunk of response.body.pipeThrough(new TextDecoderStream())) {
        const lines = (pending + chunk).split("\n");
        pending = lines.pop()!;

        for (const line of lines) {
            if (!line.startsWith("data:")) {
                continue;
            }

            const event = JSON.parse(line.slice(5)) as { type: string; delta?: string };
            switch (event.type) {
                case "response.output_text.delta":
                    answer += event.delta ?? "";
                    break;
                case "response.completed":
                    return answer.trim() || "Astra returned no text.";
                case "response.failed":
                case "response.incomplete":
                case "error":
                    throw new Error("Astra stream failed");
            }
        }
    }

    throw new Error("Astra stream ended before completion");
}

defineCommand({
    name: "astra",
    description: "Test Astra using your ChatGPT plan",
    usage: "<prompt>",
    enabled: !!accessToken,
    ownerOnly: true,
    rawContent: true,
    async execute({ msg, prefix, reply }, prompt) {
        if (!accessToken || msg.guildID) {
            return;
        }

        if (!prompt) {
            return reply(`Usage: ${prefix}astra <prompt>`);
        }

        silently(msg.channel.sendTyping());
        let answer: string;
        try {
            answer = await askAstra(prompt, accessToken);
        } catch {
            answer =
                "Astra couldn't finish the request. Check the [ChatGPT usage page](https://chatgpt.com/settings/usage) or try again.";
        }

        return reply(truncateString(answer, 2000));
    }
});
