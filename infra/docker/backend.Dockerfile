# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS dev
WORKDIR /app
RUN apk add --no-cache git ca-certificates && \
    go install github.com/air-verse/air@latest
COPY go.mod go.sum ./
RUN go mod download
COPY . .

FROM golang:1.26-alpine AS builder
ARG APP_CMD=api
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${APP_CMD}

FROM gcr.io/distroless/static-debian12:nonroot AS prod
WORKDIR /
COPY --from=builder /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
