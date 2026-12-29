# The image of one bot, for docs/deploy.md: docker build --build-arg BOT=azumi .
FROM golang:1.27.5-trixie AS build

ARG BOT

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

# The commit, which `bot report` names.
ARG VERSION=

RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X github.com/risinghq/botkit/internal/cli.linked=$VERSION" -o /bot "./cmd/${BOT:?name one of cmd/}"

FROM debian:trixie-slim AS tools

ADD --checksum=sha256:64dc23fcd1838b1c085d20b4e60c63add7d8847f93348f58f28dc91ddf9a07cf \
    https://github.com/yt-dlp/yt-dlp/releases/download/2026.12.12/yt-dlp /tools/yt-dlp
ADD --checksum=sha256:a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c \
    https://github.com/typst/typst/releases/download/v0.15.1/typst-x86_64-unknown-linux-musl.tar.xz /typst.tar.xz

RUN apt-get update \
    && apt-get install -y --no-install-recommends xz-utils \
    && tar -xJf /typst.tar.xz --strip-components=1 -C /tools --wildcards '*/typst' \
    && chmod 0755 /tools/*

FROM debian:trixie-slim

# yt-dlp runs on python3. util-linux, which Debian always has, brings prlimit.
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates chromium ffmpeg fonts-dejavu fonts-liberation fonts-noto-color-emoji python3 tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 10001 --home-dir /tmp --shell /usr/sbin/nologin bot \
    && install -d -o bot -g bot -m 0700 /data

COPY --from=tools /tools/ /usr/local/bin/
COPY --from=build /bot /usr/local/bin/bot

ENV HOME=/tmp BOTKIT_STORE_PATH=/data/botkit.db BOTKIT_HTTP_ADDR=:8080

USER bot
WORKDIR /data
VOLUME /data
EXPOSE 8080

ENTRYPOINT ["bot"]
CMD ["run"]
