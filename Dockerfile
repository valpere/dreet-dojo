# docs/architecture.md §5. Never alpine: go test -race needs glibc.
FROM node:22-slim AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.26-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY --from=web /src/dist/ internal/web/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dreet ./cmd/dreet

FROM golang:1.26-bookworm AS runtime-go
RUN useradd --uid 10001 --create-home dreet \
    && mkdir -p /data /var/cache/go-build /app/decks /work \
    && chown dreet:dreet /data /var/cache/go-build /work
ENV GOCACHE=/var/cache/go-build GOTMPDIR=/tmp
USER dreet
# Pre-warm the cache the named volume is initialised from (ADR-2).
RUN CGO_ENABLED=1 go build -race std
COPY --from=builder /out/dreet /usr/local/bin/dreet
COPY decks/ /app/decks/
EXPOSE 8787
ENTRYPOINT ["dreet"]
CMD ["serve", "--addr", "0.0.0.0:8787"]
