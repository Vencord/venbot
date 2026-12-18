import { defineCommand } from "~/Commands";
import Config from "~/config";
import { Millis } from "~/constants";
import { expireAstraAccessToken, getAstraAccessToken, getAstraLoginUrl } from "~/http/astraAuth";
import { silently } from "~/util/functions";
import { truncateString } from "~/util/text";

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
        if (response.status === 401) {
            expireAstraAccessToken(token);
            return "ChatGPT rejected the access token. Run the command again to reconnect.";
        }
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
    enabled: Config.astra.enabled,
    ownerOnly: true,
    rawContent: true,
    async execute({ msg, prefix, reply }, prompt) {
        let accessToken: string | undefined;
        try {
            accessToken = await getAstraAccessToken();
        } catch {
            return reply("Could not refresh ChatGPT sign-in. Try again in a moment.");
        }

        if (!accessToken) {
            const url = getAstraLoginUrl();
            if (!url) {
                return reply("ChatGPT sign-in is already in progress. Try again once it completes.");
            }

            const link = `[Continue with ChatGPT](<${url}>) to use your ChatGPT plan, then run the Astra command again.`;
            if (!msg.guildID) {
                return reply(link);
            }

            try {
                const dm = await msg.author.createDM();
                await dm.createMessage({ content: link });
            } catch {
                return reply("I couldn't DM you. Run the Astra command in a DM to sign in.");
            }

            return reply("I sent you a private ChatGPT sign-in link.");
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
