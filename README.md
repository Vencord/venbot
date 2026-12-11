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

1. Create a **new** application and bot in the [Developer Portal](https://discord.com/developers/applications). Keep the original Venbot's credentials, application and prefixes separate. Leave Interactions Endpoint URL blank for Gateway delivery.
2. Enable User Install with `applications.commands`. Enable Guild Install with `bot` and `applications.commands`. For guild prefixes grant View Channels, Send Messages, Read Message History, Embed Links and Attach Files. Add Reactions enables cooldown feedback. Grant Send Messages in Threads if needed.
3. Copy `config.example.json` to `config.json` and replace `"0"` with the new application ID as a string. Keep the token and keys in the environment. The bot checks its identity before registration or startup.
4. The example prefix `vg!` works in bot DMs. To use it in guilds, enable Message Content Intent in the portal, obtain approval where required and set `guild_prefixes` to true. Use an empty `prefixes` array to disable prefix events. Application commands work independently of Message Content.
5. Set `VENBOTGO_TOKEN` to the new bot token without the Bot prefix. Use the same config and provider environment for registration and normal operation.

| Command | Effect |
| --- | --- |
| `./venbotgo -commands` | Print the enabled global registration payloads offline. No bot token required. |
| `./venbotgo -register` | Replace **all** global commands of the configured application and exit. Run only on initial setup or command changes. |
| `./venbotgo` | Connect to the Gateway without registering commands. |

Use `-config path/to/config.json` to select another config. Setting `application_emoji` to true enables listing and uploading missing bundled icons for this app on startup. Text and Unicode fallbacks work without uploads.

## Providers and privacy

Translate, the Translate to English message action and Emoji Kitchen are available to everyone. They use the same built-in API keys as Venbot. Google receives the text submitted for translation and Tenor receives the emoji pair.

Each row below needs its own nonempty `access` list of quoted Discord user IDs, keyed by command name. Checks use the invoking user. An absent key, model, endpoint or allowlist disables the corresponding command and menu. Never put secrets in the JSON file.

| Command | Configuration |
| --- | --- |
| `wolfram` | `VENBOTGO_WOLFRAM_ID` for the Wolfram Alpha short answer API |
| `qwen` | `qwen_url` as an OpenAI-compatible base URL ending in `/v1`, `qwen_model` and optionally `VENBOTGO_QWEN_KEY` |
| `gemini` | `VENBOTGO_GEMINI_KEY` and an ordered `gemini_models` array of model names. The `gemma` alias selects `gemma-4-31b-it`. |

Qwen and Gemini receive explicitly submitted prompts, files and quotes. Qwen accepts images and up to 32 KiB of UTF-8 text files combined. Gemini accepts image, audio and video files up to 5 MiB each. Larger batches use the [Gemini Files API](https://ai.google.dev/gemini-api/docs/files). Gemini 2.5 uses Google Search. Setting `VENBOTGO_BRAVE_KEY` offers Brave search to Qwen and other Gemini models. To enable Qwen page reading, set `page_proxy` and `VENBOTGO_PAGE_SECRET` for a trusted HTTPS proxy that accepts a `url` query parameter and a `Secret` header and enforces public destinations.

Set `ocr` to true with Tesseract on PATH and English language data installed. OCR runs locally. OCR interactions are ephemeral. Prefix replies are visible in their channel. User installs in other DMs, group DMs and guilds without the bot only receive interaction data. Discord's [Use External Apps permission](https://docs.discord.com/developers/topics/permissions) can require ephemeral replies.

Use `/help` or `vg!help` to browse enabled commands, aliases and usage. Cooldowns are shared across entry points for 10 seconds, or 30 seconds for AI. Within 10 minutes, edit a prefix command after its cooldown to update its reply, or react to the reply with ❌ or 🗑️ to delete it. Discord [does not allow removing the Components V2 flag](https://docs.discord.com/developers/resources/message), so changing a V2 reply to a legacy response replaces it.
