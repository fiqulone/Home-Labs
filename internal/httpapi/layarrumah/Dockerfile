FROM node:22-bookworm-slim AS web
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.24-bookworm AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/layarrumah .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg intel-media-va-driver i965-va-driver ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=api /out/layarrumah /usr/local/bin/layarrumah
COPY --from=web /src/dist /app/web
EXPOSE 8080
CMD ["layarrumah"]
