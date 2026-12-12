# Port coverage

Compared with [Venbot at `75aafca`](https://github.com/Vencord/venbot/tree/75aafca31bfa4b566393d50b77792977afe3b910).

## Ported

All 23 commands support slash and prefix invocation when enabled. All 51 original prefix aliases are preserved.

| Help category | Commands |
| --- | --- |
| Info | `help`, `stats`, `source-code`, `discord-status`, `intl` |
| Games | `coinflip`, `roll`, `howgay` |
| Utilities | `chars`, `ocr`, `translate`, `wolfram`, `emoji-kitchen`, `codepreview` |
| Media | `gif`, `anti`, `blobcatcozy`, `minky`, `notsupport` |
| AI | `qwen`, `gemini` |
| Owner | `restart`, `say` |

- Help lists the Owner category and suggests its commands only to the app or team owner. Anyone can look up `say` or `restart` directly.
- Only the app or team owner can run `restart` and `say`. Restart relies on a service manager and uses the user cache for the restart notice. Sticky messages are not ported.
- `notsupport` keeps the original template, captions and reply attribution. It uses Go Medium, so lettering and emoji coverage differ. User installs can use channels supplied by the interaction without category data.
- [Git line previews](README.md#code-previews) run on demand or automatically when enabled. Filenames link to the original files or selected lines. The manual command also sends whole files as attachments for links without line numbers. Automatic previews skip those links and recognized prefix commands. Ranges starting past the end of the file are ignored.

- Startup syncs the original utility emoji, registers commands in the configured home guild and then globally, and prints the bot identity, guild count and invite link.
- Help uses the invoking prefix and alias, the original paginator icons and a five-minute timeout.
- Prefix replies support edits and reaction deletion. Aliases, slash commands and menus share cooldowns. The app or team owner and members with Manage Messages bypass them.
- Media keeps all three GIF templates, reverse playback, animated avatars and the cozy SVG. AI keeps quotes, attachments, search, Qwen progress edits and Gemini model fallback.

## Differences

- Global commands support both user and guild installs. The home guild is optional (`home_guild_id = 0`).
- Kept **Translate to English** and **OCR** on messages. Added **Inspect characters** on messages and **Anti** on users.
- Translation defaults to English in every channel. OCR runs on demand with local Tesseract. OCR results and image rendering can vary with the native libraries.
- AI uses generic prompts. AI and Wolfram use [per-command user allowlists](README.md#providers-and-privacy) so access works outside the original server.
- Stats show the Go runtime and local user cache. Source links and `source-code` require a [build with a repository URL](README.md#build).

## Not ported

| Area | Prefix commands |
| --- | --- |
| Vencord and GitHub | `plugin`, `check-extension-version`, `reporter`, `link-github` |
| Support | `channeltopic`, `faq`, `known-issue`, `support` |
| Moderation | `ban`, `softban`, `unban`, `whybanne`, `mute`, `prune`, `rule`, `slowmode`, `threads` |
| Channels and roles | `set-name`, `set-topic`, `role-add`, `role-remove`, `save-roles`, `submissionpass`, `removesubmissionpass` |
| Modmail and daily color | `modmail:post`, `cotd`, `reroll-cotd` |
| XP and expressions | `xp`, `xp-leaderboard`, `top`, `mytop`, `emoji-leaderboard`, `reaction-leaderboard`, `sticker-leaderboard` |
| Administration | `eval`, `sql`, `sticky`, `update` |

| Other entry points | Omitted |
| --- | --- |
| Slash | `/badge`, `/role-add`, `/modmail`, `/autorespond`, `/auto-response` |
| Message actions | Send Support Tag, Send FAQ Tag, Send Known Issue |

TypeScript also retains automatic responses and OCR, ambient AI chat and DM tools, moderation, server automation, donor management, build tracking, XP and expression tracking, the database, stats API and website.
