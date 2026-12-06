# syntax=docker/dockerfile:1

# Base images are pinned to their multi-arch manifest-list digests (resolved
# 2026-09-20 via `docker buildx imagetools inspect <image>`) so a rebuild can
# never silently pick up a different base underneath a moving tag. The
# human-readable tag is kept alongside the digest for readability; refresh
# both together by re-running that command and pasting the top-level
# `Digest:` line (make sure it's the index digest, not a per-arch one, so
# amd64 + arm64 builds both keep working).

# ---- Stage 0: package.json without its version ----
# Every release PR bumps package.json's "version", and nothing in the build
# reads it (the app's version is the VERSION build-arg below, Sentry's
# release name included). Copied as-is, that bump changed the COPY's checksum
# and re-ran `pnpm install` on every release, and the fresh node_modules layer
# then had to be compressed into the registry build cache again, ~10s of
# install plus most of a ~30s cache export per platform. This stage drops only
# "version", so the copy below is byte-identical across releases and the
# install stays cached until a dependency actually changes. It also writes
# packageManager's pnpm spec to its own file, so the global pnpm install below
# re-runs only when that pin moves, and refuses anything but `pnpm@x.y.z`
# (a `+sha512…` suffix is stripped: npm can't install it).
FROM --platform=$BUILDPLATFORM node:26-alpine@sha256:454d0b047f8c94058fee4e5c4c05c6ff84eb61989321c334cbb6f343f295a9eb AS manifest
WORKDIR /app
COPY package.json ./
RUN node -e 'const fs = require("fs"); const p = JSON.parse(fs.readFileSync("package.json", "utf8")); delete p.version; fs.writeFileSync("package.json", JSON.stringify(p, null, 2) + "\n"); const m = /^(pnpm@\d+\.\d+\.\d+)(\+.*)?$/.exec(p.packageManager || ""); if (!m) throw new Error("packageManager must be pnpm@x.y.z, got " + p.packageManager); fs.writeFileSync("pnpm-spec", m[1] + "\n")'

# ---- Stage 1: Build the React frontend ----
# Pinned to the build host's own platform, not the target one: this stage's
# output (static JS/CSS/HTML) is architecture-independent, so building it
# under arm64 QEMU emulation on a multi-arch buildx run would just be a much
# slower way to produce the exact same files.
FROM --platform=$BUILDPLATFORM node:26-alpine@sha256:454d0b047f8c94058fee4e5c4c05c6ff84eb61989321c334cbb6f343f295a9eb AS frontend
WORKDIR /app

# pnpm is installed with npm at exactly package.json's "packageManager" pin.
# Node 25 and later ship no corepack, which this stage used up to Node 24.
# Installing the pin keeps package.json the one place the version lives, with
# no separately pinned bootstrap tool for Dependabot to miss. Checked
# 2026-12-06 on node:26-alpine, arm64 and amd64: pnpm 11 is plain JS, and pnpm
# 12's native binary comes from its @pnpm/exe.linux-*-musl optional
# dependency. The arm64 failure that once pushed this to corepack ("no
# @pnpm/exe.<platform> native binary was found") no longer happens.
COPY --from=manifest /app/pnpm-spec ./
RUN npm install -g --no-fund --no-audit --no-update-notifier "$(cat pnpm-spec)" \
    && pnpm --version

COPY --from=manifest /app/package.json ./
COPY pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile

COPY index.html lingui.config.ts vite.config.ts tsconfig.json tsconfig.node.json ./
COPY src ./src
COPY public ./public

# VERSION also feeds vite.config.ts's sentryVitePlugin release name, so uploaded
# source maps match the release string the running app reports to Sentry.
ARG VERSION=dev
ENV VERSION=$VERSION

# Optional: bake a Sentry DSN into this build so the app reports errors. Left
# empty by default — the published multi-arch image is built without one, so
# Sentry stays off unless a deployment explicitly opts in with its own DSN.
ARG VITE_SENTRY_DSN=""
ENV VITE_SENTRY_DSN=$VITE_SENTRY_DSN

# Optional: upload source maps for this release to Sentry (readable stack
# traces). Passed as a BuildKit secret, not a build-arg, so the token never
# lands in image layers/history. Skipped silently if not mounted.
RUN --mount=type=secret,id=sentry_auth_token \
    SENTRY_AUTH_TOKEN="$(cat /run/secrets/sentry_auth_token 2>/dev/null || true)" pnpm build


# ---- Stage 2: Build the Go backend ----
# Also pinned to the build host's own platform, same reasoning as the
# frontend stage: the only Go dependency that ever needed a C toolchain was
# mattn/go-sqlite3, and this app uses modernc.org/sqlite (pure Go, no cgo)
# instead — see db/db.go. With CGO_ENABLED=0, `go build` cross-compiles for
# TARGETARCH natively, no QEMU emulation needed here either.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS backend
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# Every Go file of the main package, not main.go by name: the server's
# frontend and compression handlers live beside it (static.go, compress.go),
# and naming files here broke the build when they were added. _test.go files
# are copied too and ignored by go build.
COPY *.go ./
COPY api ./api
COPY db ./db
COPY --from=frontend /app/dist ./dist

ARG VERSION=dev
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH GOOS=linux go build -ldflags="-X main.version=${VERSION}" -o fatura-cloud .


# ---- Stage 3: Runtime image ----
# Debian, not Alpine: libreoffice-calc (needed for the PDF export path —
# db/pdf_convert.go, GET /api/invoices/{id}/export?format=pdf) crashes on
# startup on Alpine/musl (`terminate called after throwing an instance of
# 'com::sun::star::uno::RuntimeException'`, unfixed by every standard
# workaround — see git history for the abandoned attempt) but runs cleanly
# on Debian, headless and as a non-root user, verified directly against this
# exact soffice invocation on both amd64 and arm64 (the latter matching a
# Raspberry Pi deployment target). The trade is image size: ~700MB here vs.
# ~80MB on Alpine, almost entirely libreoffice-calc and its own
# dependencies — accepted deliberately so PDF export actually works in the
# shipped image instead of always 503ing.
FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS runtime
WORKDIR /app

# --no-install-recommends keeps this to libreoffice-calc's own dependency
# tree, not the full LibreOffice suite's optional extras (Writer/Impress
# filters, spell-check dictionaries, etc. this app never touches).
# fonts-liberation is metric-compatible with Arial/Times New Roman/Courier —
# an org's uploaded .xlsx template (issue #115) can specify any font, and
# without a reasonable substitute installed LibreOffice's fallback can shift
# column widths enough to visibly misalign a template that looked fine in
# Excel. fonts-dejavu-core covers the rest as a general-purpose fallback.
# `upgrade` first: the digest pins the base's own packages to the day it was
# published, so a Debian security fix (zlib CVE-2026-85091/76844 in v3.74.3)
# otherwise waited for the next digest bump. This only works when the layer
# actually runs: the release build's registry cache keys it on the digest and
# this RUN line, so docker.yml passes `no-cache-filters: runtime` to rebuild
# this stage on every tag. Without that, v3.75.2 reused the cached layer and
# reshipped OpenSSL 3.5.9 (#611).
RUN apt-get update \
    && apt-get upgrade -y --no-install-recommends \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        tzdata \
        libreoffice-calc \
        fonts-liberation \
        fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*

# Run as a non-root user with a fixed UID/GID (1000:1000) rather than a
# system-assigned one — /data is meant to be bind-mounted from a host
# directory in production, and the host side needs a stable UID to chown to
# that won't shift across image rebuilds. 1000 also matches the default
# first user on most Linux distros (including Raspberry Pi OS), so the host
# directory needs no chown at all in the common case. `-M` skips creating a
# home directory (soffice's per-request profile lives under a temp dir
# instead, see db/pdf_convert.go's `-env:UserInstallation`, not `~`).
RUN groupadd -g 1000 fatura && useradd -M -u 1000 -g fatura fatura \
    && mkdir -p /data \
    && chown -R fatura:fatura /app /data

COPY --from=backend --chown=fatura:fatura /app/fatura-cloud .

USER fatura

VOLUME ["/data"]
EXPOSE 8080

ENV PORT=8080

# The binary checks itself (`fatura-cloud healthcheck` asks /api/healthz):
# the slim runtime image has no curl or wget. A wedged process turns the
# container unhealthy, which an orchestrator or autoheal can restart
# (audit F181). The start period covers migrations on a large database.
HEALTHCHECK --interval=30s --timeout=10s --start-period=60s --retries=3 \
    CMD ["./fatura-cloud", "healthcheck"]

CMD ["./fatura-cloud"]
