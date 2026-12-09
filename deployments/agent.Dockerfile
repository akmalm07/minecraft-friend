FROM golang:1.26-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /minecraft-friend ./cmd/server

FROM node:22-bookworm-slim AS adapter
WORKDIR /adapter
COPY adapters/mineflayer/package*.json ./
RUN npm ci
COPY adapters/mineflayer/tsconfig.json ./
COPY adapters/mineflayer/src ./src
RUN npm run build && npm prune --omit=dev

FROM node:22-bookworm-slim
WORKDIR /app
COPY --from=backend /minecraft-friend /usr/local/bin/minecraft-friend
COPY --from=adapter /adapter/dist ./adapters/mineflayer/dist
COPY --from=adapter /adapter/node_modules ./adapters/mineflayer/node_modules
COPY proto ./proto
USER node
ENTRYPOINT ["minecraft-friend"]
