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
5. Use the same config and provider environment for registration and normal operation. Check which bot token is active before registering. Registration replaces that bot's global commands, including any from the original Venbot.

| Command | Effect |
| --- | --- |
| `./venbotgo -commands` | Print the enabled global registration payloads offline. No bot token required. |
| `./venbotgo -register` | Replace **all** global commands of the configured application and exit. Run only on initial setup or command changes. |
| `./venbotgo` | Connect to the Gateway without registering commands. |

Use `-config path/to/config.toml` to select another config. The startup invite matches Venbot and requests Administrator. The permissions in step 2 are sufficient for normal use.

With `application_emoji = true`, the bot checks the Discord application's emoji on startup and uploads any missing bundled icons for Discord Status, Translate, help navigation and the cooldown reaction. The default `false` skips those requests and uses text or Unicode emoji. This setting has no effect on Emoji Kitchen.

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

Use `/help` or `vg!help` to browse enabled commands, aliases and usage. Cooldowns are shared across entry points for 10 seconds, or 30 seconds for AI. The application or team owner and members with Manage Messages bypass cooldowns. Command allowlists still apply. Within 10 minutes, edit a prefix command after its cooldown to update its reply, or react to the reply with ❌ or 🗑️ to delete it. Discord [does not allow removing the Components V2 flag](https://docs.discord.com/developers/resources/message), so changing a V2 reply to a legacy response replaces it.
