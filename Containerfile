FROM node:24-slim AS dependencies

RUN npm install -g pnpm

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends jq git \
    && rm -rf /var/lib/apt/lists/*

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY packages/frontend/package.json packages/frontend/package.json
RUN jq "del(.scripts.postinstall)" package.json > package.tmp.json && mv package.tmp.json package.json
RUN pnpm install --frozen-lockfile

FROM dependencies AS production
RUN pnpm prune --prod

FROM dependencies AS build
COPY tsconfig.json ./
COPY scripts scripts
COPY src src
COPY components-jsx components-jsx
COPY packages/frontend packages/frontend
COPY assets/emojis/vennie.png assets/emojis/vennie.png
COPY .git .git
RUN pnpm build

FROM node:24-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends opus-tools \
    && rm -rf /var/lib/apt/lists/*

# Fastify defaults to localhost, which would make the published port unreachable
ENV HTTP_HOST=0.0.0.0
ENV VENBOT_CONTAINER=1
WORKDIR /app

COPY --from=production --chown=node:node /app/package.json ./package.json
COPY --from=production --chown=node:node /app/node_modules ./node_modules
COPY --from=build --chown=node:node /app/dist ./dist
COPY --chown=node:node assets ./assets
COPY --chown=node:node sql ./sql
COPY --chown=node:node scripts/container-entrypoint.sh ./scripts/container-entrypoint.sh

RUN mkdir -p data /var/www/badges.vencord.dev \
    && chown -R node:node data /var/www/badges.vencord.dev

USER node

EXPOSE 8152

CMD ["/app/scripts/container-entrypoint.sh"]
