import {
    ButtonStyles,
    ComponentTypes,
    InteractionTypes,
    MessageFlags,
    TextInputStyles,
    type CreateMessageOptions
} from "oceanic.js";

import { defineCommand } from "~/Commands";
import { Millis } from "~/constants";
import { expireAstraAccessToken, finishAstraLogin, getAstraAccessToken, getAstraLoginUrl } from "~/http/astraAuth";
import { handleComponentInteraction, handleInteraction } from "~/SlashCommands";
import { silently } from "~/util/functions";
import { truncateString } from "~/util/text";

const model = "gpt-6.3-astra";
const loginButtonId = "astra:login";
const loginModalId = "astra:login:submit";
const callbackFieldId = "callbackUrl";

handleComponentInteraction({
    customID: loginButtonId,
    ownerOnly: true,
    async handle(interaction) {
        if (interaction.guildID) {
            return;
        }

        await interaction.createModal({
            title: "Complete ChatGPT sign-in",
            customID: loginModalId,
            components: [
                {
                    type: ComponentTypes.ACTION_ROW,
                    components: [
                        {
                            type: ComponentTypes.TEXT_INPUT,
                            label: "Full callback URL",
                            customID: callbackFieldId,
                            style: TextInputStyles.PARAGRAPH,
                            required: true,
                            maxLength: 4000
                        }
                    ]
                }
            ]
        });
    }
});

handleInteraction({
    type: InteractionTypes.MODAL_SUBMIT,
    isMatch: interaction => interaction.data.customID === loginModalId,
    ownerOnly: true,
    async handle(interaction) {
        if (interaction.guildID) {
            return;
        }

        await interaction.defer(MessageFlags.EPHEMERAL);
        const callback = interaction.data.components.getTextInput(callbackFieldId) ?? "";
        const result = await finishAstraLogin(callback);
        await interaction.reply({ content: result.message, flags: MessageFlags.EPHEMERAL });
    }
});

function loginMessage(url: string): CreateMessageOptions {
    return {
        content: `[Continue with ChatGPT](<${url}>) to use your ChatGPT plan. If the callback page doesn’t load, copy the full URL from the browser’s address bar, then paste it under **Submit callback URL**. Don’t post it as a chat message.`,
        components: [
            {
                type: ComponentTypes.ACTION_ROW,
                components: [
                    {
                        type: ComponentTypes.BUTTON,
                        style: ButtonStyles.PRIMARY,
                        label: "Submit callback URL",
                        customID: loginButtonId
                    }
                ]
            }
        ]
    };
}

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

            const message = loginMessage(url);
            if (!msg.guildID) {
                return reply(message);
            }

            try {
                const dm = await msg.author.createDM();
                await dm.createMessage(message);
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
