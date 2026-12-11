# VenbotGo implementation plan

Build a standalone Discord utility app in Go 1.27. Keep the existing TypeScript Venbot running independently. Prioritize user-installed application commands and retain configurable prefix commands. Preserve how the generic utilities behave, including aliases, output, defaults and useful errors, wherever Discord's different invocation methods allow it.

Use this document as the scope for a single implementation goal. The sections describe one deliverable. Finish all included paths and report any concrete blockers. This document does not start a goal or authorize a deployment.

## Reference and boundaries

Use `~/Coding/venbot` as a read-only behavior reference. The reviewed revision was `75aafca31bfa4b566393d50b77792977afe3b910`. Compare the relevant source files and assets directly when implementing each command. Keep VenbotGo independently buildable. Bring over only the assets and attribution it needs. Never copy production config, credentials, data or server IDs.

Keep these responsibilities with the TypeScript bot.

- Vencord plugins, extension checks, reporter, support tags, FAQs, known issues and automatic responses
- Modmail, server moderation, ambient chat, automatic OCR, message scanning and server-specific listeners
- Donors, badges, roles, GitHub linking, sticky messages, scheduled server jobs and color of the day
- XP, expression tracking, leaderboards, the website, HTTP stats service and the existing database
- Eval, SQL, owner administration, deployment and process management commands

A utility may reuse a self-contained algorithm from one of those modules. For example, port the cozy blobcat renderer without the scheduled job. No home guild, web frontend or database is required.

## Discord application and coexistence

Use a separate Discord application, bot identity, token and configuration. The old bot bulk-overwrites both its home guild and global command lists on startup (`src/SlashCommands.ts`). Never register commands on its application. Give the Go bot a configurable, distinct prefix so both can share a channel without double replies.

| Where                                          | Behavior                                                                                                                                                                                           |
| ---------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| User install                                   | Support global slash and context menu commands in guilds, bot DMs, other DMs and group DMs. Use the `applications.commands` scope.                                                                 |
| Guild install                                  | Support the same utilities through guild installation and allow ordinary prefix commands where the bot can read and send messages. Use `bot` and `applications.commands` with minimal permissions. |
| Direct message with the bot                    | Accept prefixes as well as application commands.                                                                                                                                                   |
| Guild without the bot, other DMs and group DMs | Use interaction data and interaction responses. A user install alone does not provide ambient message access.                                                                                      |

Use the Gateway for interactions and message events. Start with Arikawa's `session` package. Request guild and direct message events for prefix handling and the corresponding reaction events for deletion. Ordinary unmentioned guild prefixes require the privileged `MESSAGE_CONTENT` intent in the portal and in the client, plus approval where applicable. Keep user commands usable independently of that privilege. Avoid member and presence intents and a full guild cache.

Register the shared global commands with explicit `integration_types` and `contexts` where supported. Keep installation type, invocation context, installing user, invoking user and app permissions distinct. Do not infer guild installation from a guild ID. Derive registration and help from the enabled command set. Avoid unnecessary bulk overwrites on reconnect.

See Discord's [installation guide](https://docs.discord.com/developers/tutorials/developing-a-user-installable-app), [command registration](https://docs.discord.com/developers/interactions/application-commands) and [Gateway intents](https://docs.discord.com/developers/events/gateway#message-content-intent).

## Utility scope

Use both slash and prefix entry points for the named utilities. Preserve existing prefix aliases and syntax from `src/commands/{misc,info,gambling}`. Give slash commands typed options and useful autocomplete. Preserve the existing tone and concise feedback. Offer the indicated context menus without requiring access to the surrounding channel.

| Command                        | Behavior to preserve or adapt                                                                                                                                                                                               |
| ------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `translate`                    | Text or prefix reply, language detection, source and destination autocomplete, English default, optional ephemeral interaction output and the `Translate to English` message action. Remove the hardcoded channel override. |
| `ocr`                          | Extract text from an image attachment, a replied-to image or the `OCR` message action. Keep the interaction result ephemeral. Omit support auto-responses.                                                                  |
| `chars`                        | Unicode inspection from text, a prefix reply or a message action. Preserve code point names and safe formatting.                                                                                                            |
| `intl`                         | Bidirectional Discord localization key lookup and hashing. Preserve the `hash` alias behavior and mapping cache.                                                                                                            |
| `discord-status`               | Components V2 status and incidents, with graceful handling of unavailable upstream data.                                                                                                                                    |
| `wolfram`                      | Query Wolfram Alpha when configured. Keep credentials out of responses.                                                                                                                                                     |
| `coinflip`, `roll`             | Optional bets, configurable sides and the existing die shorthand aliases.                                                                                                                                                   |
| `emoji-kitchen`                | Combine two emoji, including two grapheme clusters in a single argument.                                                                                                                                                    |
| `gif`                          | Existing templates, jumpscare, reverse flags, reply/self fallback, avatar animation and correct frame timing. Offer template choices for slash input.                                                                       |
| `anti`                         | Avatar overlay with configurable stroke width and animated avatar support. Include a user context menu action with defaults.                                                                                                |
| `blobcatcozy`, `minky`         | Render the requested or random color and return the fetched mink image respectively.                                                                                                                                        |
| `howgay`                       | Preserve deterministic joke output, with self as the default target.                                                                                                                                                        |
| `help`, `stats`, `source-code` | Describe the enabled Go commands, aliases and usage. Show accurate Go runtime and build information. Only link to a real configured source URL.                                                                             |
| `qwen`, `gemini`               | Include explicitly invoked, configuration-gated utilities. Preserve prompt, attachment and quoted input handling with independent access controls. Omit ambient chat and moderation.                                        |

Provider-dependent commands are part of the implementation. Disable them cleanly when their configuration is absent. Do not enable a paid or private service for unrestricted public use. Replace guild-specific prompts and role checks. Keep configuration, access rules and rate limits independent of Vencord. Avoid expanding the command list with unrelated new utilities.

## One implementation per command

Use a small command registry containing the name, aliases, help, application options, supported entry points and handler. Parse prefix arguments and interaction options separately into the same command inputs. Keep Discord-specific response handling at the boundary. Share utility logic, validation and output formatting. Avoid manufacturing a gateway message for a slash invocation.

- **Prefixes.** Follow `src/Client.ts` and `src/Commands.ts`. Preserve case-insensitive matching, raw text where needed, reply targets and per-user cooldowns. Share rate limits across aliases and entry points. Ignore bot authors and unrelated edits. Track recent response IDs with bounded expiry so editing a command updates the existing reply, clears stale fields and recovers if the reply was deleted. Retain invoker-only reaction deletion for prefix replies where supported.
- **Interactions.** Resolve selected messages, users, members and attachments from the payload. Prefer available member avatars and fall back to user avatars. Do not fetch a channel, member list or message history to handle a user-only install. Acknowledge once within three seconds, defer slow operations and edit the original response. Choose ephemeral visibility at acknowledgement. Respect forced ephemeral replies, the 15-minute token lifetime and the five-followup limit for exclusively user-installed interactions.
- **Responses.** Default to no mentions. Use small composable Go helpers for text, attachments and Components V2, returning Arikawa types directly. For deferred V2 messages, set the V2 flag on the original response edit. Use interaction edits for buttons and pagination. Check the invoking user for user-specific controls, expire temporary state and handle stale controls gracefully. Prefix responses use normal channel operations. Never promise a private prefix reply in a public channel.
- **External work.** Limit concurrent image processing, downloads and provider calls. Bound bytes, decoded dimensions, frame counts and execution time. Keep cancellation and errors visible to the caller. Reuse existing templates and avoid unnecessary round trips. Do not log message content or credentials.

Useful source references include `src/SlashCommands.ts`, `src/util/Paginator*.ts*`, `components-jsx/`, `src/modules/emojiManager.ts`, `src/util/{translate,ocr,ai,qwen}.ts`, `src/modules/regularCotd.ts` and `assets/image-gen/`. See Discord's [interaction response rules](https://docs.discord.com/developers/interactions/receiving-and-responding) and [component reference](https://docs.discord.com/developers/components/reference).

## Arikawa integration

Use `github.com/diamondburned/arikawa/v3`. The reviewed baseline is `e170775edee61c3297870cafd2c406ee3f393daf`. Pin an exact revision with Components V2 support. The reviewed v3.6.0 tag lacks it. Arikawa's typed IDs, option decoding and command routing suit these utilities. DiscordGo had broader server feature coverage, most of which falls outside this scope.

Keep changes local. Use a VenbotGo helper for self-contained REST extensions and a local fork with a local Go module replacement for changes to library types or decoding. Keep the original module path, document the local setup and pin the base revision. Do not edit the module cache, publish a fork, push or submit upstream changes.

Check the pinned source before patching. Keep the changes limited to actual command needs.

- Add installation types and interaction contexts to global command creation and response models. Check custom JSON marshaling so legacy DM settings do not conflict.
- Expose incoming context, authorizing integration owners and app permissions. Preserve the normal typed interaction handlers.
- Support flags on deferred original-response edits. Verify that explicit false values such as a hidden separator divider survive encoding.
- For custom UI emoji, reuse Arikawa's HTTP client and rate limiter for the required application emoji operations. Keep IDs specific to the new application and provide a text fallback.
- Skip server sticker state, AutoMod, donor role enhancements and modmail-specific file upload handling. Standard slash attachment options and message attachments cover OCR.

## Completion criteria

- The project builds independently on Go 1.27. Include concise setup instructions and a safe example configuration for the new app, intents, prefixes, providers and any local Arikawa replacement.
- Every in-scope command has working entry points, help and appropriate error handling. Check alias-specific behavior, edited prefix replies, user-only interactions without guild state, private responses and attachment handling.
- Check command registration payloads, autocomplete, deferred V2 edits, context menu targets and visibility constraints. Verify image output and provider failure paths with local inputs or fixtures where possible.
- Follow `AGENTS.md` for formatting and verification. Report what was checked offline and any behavior that requires a live Discord session or external credentials. Leave the TypeScript project, live application registrations and services untouched.
