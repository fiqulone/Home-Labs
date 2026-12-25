FROM node:22-bookworm-slim AS web
WORKDIR /src
ENV NODE_OPTIONS=--max-old-space-size=512
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

FROM golang:1.24-bookworm AS api
WORKDIR /src
ENV GOFLAGS=-p=1 GOMAXPROCS=1 GOMEMLIMIT=512MiB CGO_ENABLED=1
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY --from=web /src/dist /tmp/web-dist
COPY backend/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build -p 1 -trimpath -ldflags="-s -w" -o /out/layarrumah .

FROM debian:bookworm-slim
COPY --from=api /out/layarrumah /usr/local/bin/layarrumah
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked --mount=type=cache,target=/var/lib/apt,sharing=locked apt-get update && apt-get install -y --no-install-recommends ffmpeg intel-media-va-driver i965-va-driver ca-certificates
COPY --from=api /tmp/web-dist /app/web
EXPOSE 8080
CMD ["layarrumah"]
