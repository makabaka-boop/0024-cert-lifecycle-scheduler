# syntax=docker/dockerfile:1

# Build stage — cross-architecture compatible (linux/arm64 and linux/amd64).
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Runtime stage.
FROM alpine:3.20
RUN addgroup -S app && adduser -S app -G app
COPY --from=build /out/server /usr/local/bin/server
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/server"]
