#!/bin/sh
set -eu

cd "${HOME}/venbot"

if ! git pull --ff-only; then
    echo "git pull failed, using current checkout" >&2
fi

image=localhost/venbot:latest
revision=$(git rev-parse HEAD)
built_revision=$(podman image inspect \
    --format '{{ index .Labels "org.opencontainers.image.revision" }}' "$image" 2>/dev/null || true)

if [ "$built_revision" = "$revision" ]; then
    exit 0
fi

if podman build --label "org.opencontainers.image.revision=$revision" -t "$image" .; then
    exit 0
fi

if podman image exists "$image"; then
    echo "Venbot build failed, starting the previous image" >&2
    exit 0
fi

exit 1
