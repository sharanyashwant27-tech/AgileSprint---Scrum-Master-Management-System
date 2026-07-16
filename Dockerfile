# syntax=docker/dockerfile:1

# -----------------------------------------------------------------------------
# AgileSprint API + UI — multi-stage production image
# Tag: agilesprint/api:1.1.0
# Includes Go API, sapphire-themed UI, Alpine.js, Chart.js assets, Swagger docs
# -----------------------------------------------------------------------------

ARG GO_VERSION=1.26
ARG ALPINE_VERSION=3.20

FROM golang:${GO_VERSION}-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=1.1.0
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /out/agilesprint ./cmd/server

# -----------------------------------------------------------------------------
FROM alpine:${ALPINE_VERSION}

ARG VERSION=1.1.0
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S agilesprint \
    && adduser -S -G agilesprint agilesprint

COPY --from=builder /out/agilesprint /app/agilesprint
COPY ui /app/ui
COPY docs /app/docs

RUN chown -R agilesprint:agilesprint /app

ENV PORT=8094 \
    STATIC_DIR=/app/ui \
    DOCS_DIR=/app/docs \
    SEED_DATA=true \
    TZ=UTC

LABEL org.opencontainers.image.title="AgileSprint" \
      org.opencontainers.image.description="Scrum Master Management System — Go API + sapphire UI (login, boards, charts, MFA)" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/agilesprint/scrum-master" \
      org.opencontainers.image.licenses="MIT"

EXPOSE 8094

HEALTHCHECK --interval=10s --timeout=5s --start-period=25s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8094/health || exit 1

USER agilesprint

CMD ["/app/agilesprint"]
