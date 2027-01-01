# Venbot

Venbot is a Discord bot used on the [Vencord](https://vencord.dev) Discord server.

This bot is very specialised for the Vencord server and its community, so it might not be very useful for other servers.

Nevertheless it is still available under a free software license so you can easily audit and modify it!

## Setup

Prequisites: git, nodejs, pnpm

1. Clone the repository
2. Copy `assets/examples/config.example.toml` to `config.toml` and fill in all values. Many modules can be disabled via their `enabled` config value.
   If you disable a module, you don't need to fill in any other config values for it.

## Running

1. Run `pnpm install` to install dependencies
2. Run `pnpm start` to start the bot

## Qwen music

Install `opus-tools` for `opusenc` when running outside the container.
For sampled instruments, put a General MIDI SoundFont such as [GeneralUser GS](https://schristiancollins.com/generaluser) at `data/qwen.sf2` before starting the bot.
Without it, Qwen uses the built-in synth.

## Running as a service

1. Copy `assets/examples/venbot.service` to your systemd service directory. Tweak the `WorkingDirectory` value to wherever you cloned the repo.
2. Enable & Start the `venbot` systemd service via `systemctl [--user] enable --now venbot`

## Running in a container

1. Make sure `data/`, `config.toml` and the badge directory exist on the host.
2. From the checkout, pull the latest commit and build the image:
    ```sh
    scripts/container-update.sh
    ```
3. Install the Quadlet and the updater units. Adjust the paths in all three files if your checkout is outside `~/venbot` or your badge directory is elsewhere.
    ```sh
    mkdir -p ~/.config/containers/systemd ~/.config/systemd/user
    cp assets/examples/venbot.container ~/.config/containers/systemd/
    cp assets/examples/venbot-update.socket assets/examples/venbot-update@.service ~/.config/systemd/user/
    ```
4. Run `systemctl --user daemon-reload && systemctl --user restart venbot`. The Quadlet starts the update socket automatically.

If upgrading from the old `ExecStartPre` setup, follow steps 2-4 once, preserving any custom paths and port in your Quadlet.

The image contains the bot and its assets. `data/` and `config.toml` are mounted from the host, as is `/var/www/badges.vencord.dev`
(used by the badge command). The HTTP server port is published on localhost according to `httpServer.port` in `config.toml`
(8152 by default), so the reverse proxy can reach it without exposing it publicly.

### Updating

`v.update` connects to `data/update.sock`. This starts `scripts/container-update.sh` on the host, which pulls the
latest commit and builds the image if needed. The bot stays online until a different revision is ready, then restarts
to pick it up. If the pull or build fails, the bot keeps running. Check `journalctl --user -u 'venbot-update@*'` for logs.

`v.restart` and normal service starts use the existing image without pulling or building.

## HTTP Server

Venbot serves a Svelte frontend, GitHub linking, and the Vencord reporter through its HTTP server.
Enable `httpServer` in `config.toml` and set up a reverse proxy to forward traffic to the bot.

For frontend development, run `pnpm dev` and open [the local website](http://127.0.0.1:8152/).

If the bot is already running on port 8152, you can also run Vite separately with `pnpm --filter @venbot/frontend dev`.

I suggest [Caddy](https://caddyserver.com/). You can find an example Caddyfile in `assets/examples/Caddyfile`. The Caddyfile and `config.toml` file
should have matching domains and port.
