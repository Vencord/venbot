#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

# Keep stdout for the revision sent back to the bot.
git pull --ff-only >&2

image=localhost/venbot:latest
revision=$(git rev-parse HEAD)
built_revision=$(podman image inspect \
    --format '{{ index .Labels "org.opencontainers.image.revision" }}' "$image" 2>/dev/null || true)

if [ "$built_revision" != "$revision" ]; then
    podman build --label "org.opencontainers.image.revision=$revision" -t "$image" . >&2
fi

echo "$revision"
