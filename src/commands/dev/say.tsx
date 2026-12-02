import { CreateMessageOptions, MessageFlags } from "oceanic.js";
import { CommandStringOption } from "~components";

import { registerChatInputCommand } from "~/SlashCommands";

registerChatInputCommand(
    {
        name: "say",
        description: "say",
        defaultMemberPermissions: "0",
        options: (
            <>
                <CommandStringOption name="content" description="content" required />
                <CommandStringOption name="reply-to" description="reply" required={false} />
            </>
        )
    },
    {
        ownerOnly: true,
        async handle(i) {
            const content = i.data.options.getString("content", true);
            const reply = i.data.options.getString("reply-to");

            const data: CreateMessageOptions = {
                content,
                messageReference: reply
                    ? {
                          messageID: reply
                      }
                    : undefined,
                allowedMentions: {
                    everyone: false,
                    roles: false,
                    repliedUser: true,
                    users: true
                }
            };

            try {
                await i.client.rest.channels.createMessage(i.channelID, data);
                await i.reply({ content: "done", flags: MessageFlags.EPHEMERAL });
            } catch {
                await i.createMessage(data);
            }
        }
    }
);
