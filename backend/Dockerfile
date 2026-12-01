# --- 共通: 依存取得 ---
FROM golang:1.26-alpine AS base
WORKDIR /app
COPY src/go.mod src/go.sum* ./
RUN go mod download

# --- 開発用: air でホットリロード (docker compose はこれを使う) ---
FROM base AS dev
RUN go install github.com/air-verse/air@v1.61.7
CMD ["air", "-c", ".air.toml"]

FROM base AS staging
RUN go install github.com/air-verse/air@v1.61.7
CMD ["air", "-c", ".air.toml"]

# --- ビルド ---
FROM base AS build
COPY src/ .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /server .

# --- 本番用: distroless (最後のステージなので target 無指定ならこれ) ---
FROM gcr.io/distroless/static-debian12:nonroot AS prod
COPY --from=build /server /server
ENTRYPOINT ["/server"]
