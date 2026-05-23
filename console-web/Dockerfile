# task-7.3 §5.3 console-web Dockerfile — 多 stage: pnpm build → next start
# D7 ADR-007 docker compose 部署形态。

# Build stage
FROM node:20-alpine AS builder
WORKDIR /src
RUN corepack enable
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

# Runtime stage — next start production
FROM node:20-alpine AS runtime
WORKDIR /app
RUN corepack enable && addgroup -S nodegrp && adduser -S nodeusr -G nodegrp
COPY --from=builder --chown=nodeusr:nodegrp /src/.next ./.next
COPY --from=builder --chown=nodeusr:nodegrp /src/public ./public
COPY --from=builder --chown=nodeusr:nodegrp /src/package.json /src/pnpm-lock.yaml ./
RUN pnpm install --prod --frozen-lockfile
USER nodeusr
EXPOSE 3000
CMD ["pnpm", "start"]
