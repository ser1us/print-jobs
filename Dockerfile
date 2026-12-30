FROM --platform=$BUILDPLATFORM docker.io/library/node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY tsconfig.json vite.config.ts ./
COPY resources resources
COPY public public
RUN npm run build

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /print-jobs .

FROM docker.io/library/alpine:3.24 AS su-exec
RUN apk add --no-cache su-exec

# Nothing runs in this stage, so it also builds for a NAS with another processor.
FROM docker.io/library/alpine:3.24
WORKDIR /app
COPY --from=su-exec /sbin/su-exec /sbin/su-exec
COPY --chmod=755 deploy/start.sh /app/start.sh
COPY --from=binary /print-jobs /app/print-jobs
COPY --from=assets /src/public /app/public
USER 1000:1000
ENTRYPOINT ["/app/start.sh"]
