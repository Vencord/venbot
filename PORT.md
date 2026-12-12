# Port coverage

Compared with [Venbot at `75aafca`](https://github.com/Vencord/venbot/tree/75aafca31bfa4b566393d50b77792977afe3b910).

## Ported

All 19 commands support slash and prefix invocation. All 49 original prefix aliases are preserved.

| Area | Commands |
| --- | --- |
| Info | `help`, `stats`, `source-code`, `discord-status`, `intl` |
| Games | `coinflip`, `roll`, `howgay` |
| Utilities | `chars`, `ocr`, `translate`, `wolfram`, `emoji-kitchen` |
| Media | `gif`, `anti`, `blobcatcozy`, `minky` |
| AI | `qwen`, `gemini` |

- Kept the **Translate to English** and **OCR** message actions. Added **Inspect characters** on messages and **Anti** on users.
- Kept prefix reply edits, reaction deletion, cooldowns, all three GIF templates and the cozy SVG.
- AI commands keep quotes, attachments and search. They use generic prompts and [per-command allowlists](README.md#providers-and-privacy).
- OCR runs on demand. Translation defaults to English in every channel. Help and stats describe the Go bot.

## Not ported

| Area | Prefix commands |
| --- | --- |
| Vencord and GitHub | `plugin`, `check-extension-version`, `reporter`, `link-github` |
| Support | `channeltopic`, `faq`, `known-issue`, `notsupport`, `support` |
| Moderation | `ban`, `softban`, `unban`, `whybanne`, `mute`, `prune`, `rule`, `slowmode`, `threads` |
| Channels and roles | `set-name`, `set-topic`, `role-add`, `role-remove`, `save-roles`, `submissionpass`, `removesubmissionpass` |
| Modmail and daily color | `modmail:post`, `cotd`, `reroll-cotd` |
| XP and expressions | `xp`, `xp-leaderboard`, `top`, `mytop`, `emoji-leaderboard`, `reaction-leaderboard`, `sticker-leaderboard` |
| Administration | `eval`, `restart`, `sql`, `sticky`, `update` |

| Other entry points | Omitted |
| --- | --- |
| Slash | `/say`, `/badge`, `/role-add`, `/modmail`, `/autorespond`, `/auto-response` |
| Message actions | Send Support Tag, Send FAQ Tag, Send Known Issue |

TypeScript also retains automatic responses and OCR, ambient AI chat and DM tools, moderation, server automation, donor management, build tracking, XP and expression tracking, the database, stats API and website.
