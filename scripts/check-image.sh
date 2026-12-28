#!/usr/bin/env bash
# Starts the image $1 as docs/deploy.md does, and checks that its website opens with
# the link of the first start and that its programs work inside the container.
set -euo pipefail

export IMAGE=$1 PORT=${PORT:-8099}
site=http://localhost:$PORT

folder=$(mktemp -d)
cp "$(dirname "$0")"/../contrib/compose/{compose.yml,chrome.json} "$folder"
cd "$folder"

compose() { docker compose --project-name botkit-check "$@"; }

finish() {
  local status=$?
  [ "$status" = 0 ] || compose logs || true
  compose down --volumes --timeout 15
  rm -r "$folder"
}
trap finish EXIT

compose up --detach

link=
for _ in $(seq 30); do
  link=$(compose logs --no-log-prefix | grep -o 'link\.[^" ]*' || true)
  [ -z "$link" ] || break
  sleep 1
done

echo "sign in with the link of the first start"
curl --fail --silent --show-error --retry 5 --retry-all-errors --retry-delay 1 \
  --header 'Content-Type: application/json' --data "{\"link\":\"$link\"}" --output /dev/null "$site/site/session"

echo "print another link"
compose exec -T bot bot sign-in | grep --quiet "$site/dashboard#link\."

echo "take a picture with Chrome in its sandbox"
compose exec -T bot sh -c '
  chromium --headless --user-data-dir=/tmp/profile --screenshot=/tmp/page.png about:blank 2>/dev/null
  test -s /tmp/page.png'

echo "run the other programs"
compose exec -T bot sh -c 'yt-dlp --version && typst --version && ffmpeg -version && prlimit --version' > /dev/null

echo "the image works"
