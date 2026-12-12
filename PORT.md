# Port coverage

Compared with [Venbot at `75aafca`](https://github.com/Vencord/venbot/tree/75aafca31bfa4b566393d50b77792977afe3b910).

## Ported

All 23 commands support slash and prefix invocation. All 51 original prefix aliases are preserved.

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

- Kept the **Translate to English** and **OCR** message actions. Added **Inspect characters** on messages and **Anti** on users.
- Kept prefix reply edits, reaction deletion, cooldowns, all three GIF templates and the cozy SVG.
- AI commands keep quotes, attachments and search. They use generic prompts and [per-command allowlists](README.md#providers-and-privacy).
- OCR runs on demand. Translation defaults to English in every channel. Help and stats describe the Go bot.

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
