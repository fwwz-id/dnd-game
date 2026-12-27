#!/bin/sh
# Builds this checkout and puts it live. If the build fails, the running version is not touched.
set -eu
cd "$(dirname "$0")"
old=$(sudo docker images -q --no-trunc dungeon-night)
sudo docker compose build --quiet
if ! { sudo docker compose up -d && curl -fsS --retry 15 --retry-delay 1 --retry-all-errors -o /dev/null http://127.0.0.1:3000/api/me; }; then
	echo "The new version does not answer, so the last one goes back up." >&2
	sudo docker tag "$old" dungeon-night
	sudo docker compose up -d
	exit 1
fi
# The disk is small. Remove the replaced image, and keep only enough build cache for a quick next build.
sudo docker image prune -f --filter label=com.docker.compose.project=dungeon-night
sudo docker builder prune -f --max-used-space 1500MB | tail -1
echo "Live: $(git log -1 --format='%h %s')"
