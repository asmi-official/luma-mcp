# luma-mcp and luma-index as static binaries, with knowledge/ inside: the index container rebuilds the PostgreSQL index
# from the knowledge of this image, then the server serves it. Settings come from the environment at runtime (.env next
# to docker-compose.yml), never from the image.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=docker
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/luma-mcp ./cmd/luma-mcp \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/luma-index ./cmd/luma-index

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/luma-mcp /out/luma-index /usr/local/bin/
COPY knowledge ./knowledge
ENV LUMA_KNOWLEDGE_DIR=/app/knowledge \
    LUMA_HTTP_ADDR=0.0.0.0:8090
EXPOSE 8090
USER nonroot
CMD ["luma-mcp", "-transport", "http"]
