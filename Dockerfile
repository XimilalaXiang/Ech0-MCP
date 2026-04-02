FROM golang:1.23-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /ech0-mcp .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /ech0-mcp /usr/local/bin/ech0-mcp
ENTRYPOINT ["ech0-mcp"]
