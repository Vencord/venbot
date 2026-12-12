# VenbotGo

VenbotGo is a standalone Discord utility app for user and guild installs. It uses the Gateway and embeds its media assets. It needs no database, web server or TypeScript checkout.

## Build

Use Go 1.27. The module replaces Arikawa with a local checkout. To recreate it in a fresh VenbotGo clone, run these commands from the module root. Skip the first three commands if the patched checkout already exists.

```sh
git clone https://github.com/diamondburned/arikawa.git third_party/arikawa
git -C third_party/arikawa switch -c feat/port e170775edee61c3297870cafd2c406ee3f393daf
git -C third_party/arikawa apply ../../arikawa.patch
make build
```

`make build` converts the Git `origin` URL to an HTTPS repository link and sets `venbotgo/internal/command.sourceURL` with the Go linker's `-X` flag. The link enables `/source-code` and the Source Code button in `/stats`. A plain `go build` or a missing or unsupported remote leaves the URL empty and hides both.

The patch adds installation and context fields, permissions, authorizing owners and response edit flags. It preserves false separator dividers, uses indexed multipart fields and fixes two unkeyed literals flagged by Go vet. The fork has its own Git history. Check it separately with `GOWORK=off`.

## Discord setup

1. Select or create a bot in the [Developer Portal](https://discord.com/developers/applications). Leave Interactions Endpoint URL blank for Gateway delivery. Use a separate bot and distinct prefixes if you run both versions of Venbot at the same time.
2. Enable User Install with `applications.commands`. Enable Guild Install with `bot` and `applications.commands`. For guild prefixes grant View Channels, Send Messages, Read Message History, Embed Links and Attach Files. Add Reactions enables cooldown feedback. Grant Send Messages in Threads if needed.
3. If you have no config yet, run `install -m 600 config.example.toml config.toml`. Under `[bot]`, set `token` to the bot token without the Bot prefix, or set `VENBOTGO_TOKEN`. VenbotGo reads the application ID from the Gateway READY event.
4. By default, prefix commands like `vg!help` work only in bot DMs. To enable them in servers too, set `guild_prefixes = true` under `[bot]` and enable Message Content Intent in the portal. An empty `prefixes` array disables prefix commands everywhere. Slash commands and context menus work independently.
5. Set `home_guild_id` under `[bot]` to the server ID for instant command updates. Leave it at `0` for global registration only. **Startup replaces all commands on the configured application** in the home guild first, then globally. Use a separate application from the original Venbot.

| Command | Effect |
| --- | --- |
| `./venbotgo -commands` | Print the enabled global registration payloads offline. No bot token required. |
| `./venbotgo -register` | Register commands and exit. |
| `./venbotgo` | Connect, sync emoji, register commands once and handle events. |

Use `-config path/to/config.toml` to select another config. The startup invite matches Venbot and requests Administrator. The permissions in step 2 are sufficient for normal use.

Startup requires a successful application owner lookup for cooldown exemptions. VenbotGo syncs the bundled application emoji for help, Discord Status, Translate and cooldown reactions. It uploads missing icons by name and stops if the sync fails.

## Code previews

Use `/codepreview` with one to three space-separated file links in the `links` field, or paste them after `vg!codepreview`. A plain file link sends the whole file as an attachment. Add `#L12`, `#L12-L20` or `#L12-20` to preview lines inline. You can mix both kinds of links in one command. Click a filename in the reply to open the original file or selected lines. GitHub, GitLab, Gitea and Forgejo links are supported. Wrap a link in `||` to hide the preview as a spoiler or in `<...>` to skip it.

Set `auto_code_preview = true` under `[bot]` and enable Message Content Intent in the Developer Portal to preview line links in new server messages and bot DMs. Automatic previews ignore links without line numbers. This works even with prefixes disabled. The default is off. Manage Messages lets the bot suppress the original embeds after replying.

The bot fetches the raw files directly from public hosts without credentials or redirects. Each file is limited to 1 MiB and the combined inline preview must fit in 2000 characters. Automatic previews silently skip failures. The command explains when it can't produce a preview.

## Channel guidance

Use `/notsupport` in a server to point someone to another channel. Set `support_channel_id` under `[bot]` to give that server a default destination. With a user-only install, select the destination explicitly. Discord may omit category names.

The prefix aliases are `ns` and `nots`. For example, `vg!ns #support ask here | you are here` takes a channel mention and two optional captions. When used in a reply, the bot replies to the original author, credits the invoker and deletes the command if it has Manage Messages.

## Owner commands

Only the application or team owner can use `say` and `restart`. Guild administrators can adjust slash command visibility, but the bot still checks ownership.

- `/say` sends the supplied content with an optional `reply-to` message ID and confirms privately. If the bot can't post directly, it uses an interaction response without a reply reference. User mentions are allowed. Role and everyone mentions are disabled. The prefix version can be used as a reply.
- `/restart` and `vg!restart` exit cleanly. Run under a supervisor such as systemd with `Restart=always` to bring the bot back up. Without a supervisor the bot stays stopped. For non-ephemeral replies, the bot saves the channel and message IDs under `venbotgo` in the user cache and tries to update the notice on startup.

## Providers and privacy

Translate, the Translate to English message action and Emoji Kitchen are available to everyone. They use the same built-in API keys as Venbot. Google receives the text submitted for translation and Tenor receives the emoji pair.

Wolfram, Qwen and Gemini each have an `allowed_users` list. Use unquoted Discord user IDs, for example `allowed_users = [123456789012345678]`. An empty list disables that command. Role IDs from the original Venbot cannot be used as user IDs.

Keep `config.toml` private. Environment variables override the corresponding TOML secrets, even when set to an empty string. For example, `VENBOTGO_GEMINI_KEY` overrides `api_key` in `[gemini]`.

| Command | Table | Settings |
| --- | --- | --- |
| `wolfram` | `[wolfram]` | `app_id` for the Wolfram Alpha short answer API |
| `qwen` | `[qwen]` | `base_url` ending in `/v1`, `model` and optionally `api_key` for an OpenAI-compatible endpoint |
| `gemini` | `[gemini]` | `api_key` and an ordered `models` array of model names. The `gemma` alias selects `gemma-4-31b-it`. |

Qwen and Gemini receive explicitly submitted prompts, files and quotes. Qwen accepts images and up to 32 KiB of UTF-8 text files combined. Gemini accepts image, audio and video files up to 5 MiB each. Larger batches use the [Gemini Files API](https://ai.google.dev/gemini-api/docs/files). Gemini 2.5 uses Google Search. Setting `api_key` in `[brave]` offers Brave search to Qwen and other Gemini models. To enable Qwen page reading, set `url` and `secret` in `[page_proxy]` for a trusted HTTPS proxy that accepts a `url` query parameter and a `Secret` header and enforces public destinations.

Set `bot.ocr` to true with Tesseract on PATH and English language data installed. OCR runs locally. OCR interactions are ephemeral. Prefix replies are visible in their channel. User installs in other DMs, group DMs and guilds without the bot only receive interaction data. Discord's [Use External Apps permission](https://docs.discord.com/developers/topics/permissions) can require ephemeral replies.

Use `/help` or `vg!help` to browse enabled commands, aliases and usage. Cooldowns are shared across entry points for 10 seconds, or 30 seconds for AI. The application or team owner and members with Manage Messages bypass cooldowns. Command allowlists still apply. Edit a prefix command within 10 minutes after its cooldown to update the reply. React with ❌ or 🗑️ to delete it. For older replies, Discord must still provide the original message. Discord [does not allow removing the Components V2 flag](https://docs.discord.com/developers/resources/message), so changing a V2 reply to a legacy response replaces it.
