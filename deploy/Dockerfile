# Only useful on a Linux host: Docker Desktop on macOS and Windows runs in a
# VM and cannot pass a USB serial adapter through to the container.
FROM node:22-alpine AS web
WORKDIR /src
COPY web/package*.json ./web/
RUN cd web && npm ci
COPY web ./web
RUN cd web && npm run build

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -o /out/garden-railway-control ./cmd/garden-railway-control

FROM alpine:3.20
RUN adduser -D -u 1000 app && apk add --no-cache tzdata
COPY --from=build /out/garden-railway-control /usr/local/bin/garden-railway-control
USER app
VOLUME /data
EXPOSE 8099
ENTRYPOINT ["/usr/local/bin/garden-railway-control", "-addr", ":8099", "-data", "/data"]
