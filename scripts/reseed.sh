#!/bin/sh
# Make the parcel database match fixtures/seed-data exactly. Safe to rerun.
#
#   scripts/reseed.sh local     the Docker Compose MongoDB
#   scripts/reseed.sh railway   the production MongoDB on Railway
#
# Records that are not in the seed files are deleted. The loader runs inside the
# MongoDB container, so the database stays private and no password leaves it. Each
# run uses a temporary database user that can only manage the parcel database. The
# run updates the collection rules and indexes before it loads the records.
set -eu
cd "$(dirname "$0")/.."

project=32ec19f7-7d8a-4ba7-bbcc-ff22dcc2d97f
api=https://api-production-34be3a5a.up.railway.app

target=${1:-}
case "$target" in
local) in_mongo() { docker compose exec -T mongo "$@"; } ;;
railway)
	command -v railway >/dev/null || { echo "Install the Railway CLI and run: railway login" >&2; exit 1; }
	in_mongo() { railway ssh --project "$project" --environment production --service mongo -- "$@"; }
	# The services sleep when idle. A readiness check wakes the API and MongoDB.
	curl -fsS --retry 6 --retry-delay 5 --retry-all-errors --max-time 30 -o /dev/null "$api/ready"
	;;
*) echo "usage: $0 local|railway" >&2; exit 2 ;;
esac

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

case "$(in_mongo uname -m </dev/null | tr -d '\r')" in
*x86_64*) arch=amd64 ;;
*aarch64*) arch=arm64 ;;
*) echo "Could not reach the $target MongoDB container." >&2; exit 1 ;;
esac
CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -mod=readonly -trimpath -ldflags='-s -w' -o "$work/parcel" ./cmd/parcel

{
	cat <<'REMOTE'
set -eu
work=$(mktemp -d)
export SEED_PASSWORD="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"
as_admin() {
	ACTION=$1 mongosh --quiet --nodb --eval '
		const env = process.env;
		const login = encodeURIComponent(env.MONGO_INITDB_ROOT_USERNAME) + ":" + encodeURIComponent(env.MONGO_INITDB_ROOT_PASSWORD);
		const parcel = new Mongo("mongodb://" + login + "@127.0.0.1:27017/?authSource=admin").getDB("parcel");
		if (parcel.getUser("parcel_reseed")) parcel.dropUser("parcel_reseed");
		if (env.ACTION === "create") parcel.createUser({user: "parcel_reseed", pwd: env.SEED_PASSWORD, roles: ["readWrite", "dbAdmin"]});
	' >/dev/null
}
trap 'as_admin drop; rm -rf "$work"' EXIT
base64 -d <<'BINARY' | gzip -d >"$work/parcel"
REMOTE
	gzip -c "$work/parcel" | base64
	cat <<'REMOTE'
BINARY
chmod 700 "$work/parcel"
as_admin create
export MONGO_URL="mongodb://parcel_reseed:$SEED_PASSWORD@127.0.0.1:27017/parcel?authSource=parcel"
"$work/parcel" init
"$work/parcel" reseed
echo reseed-complete
REMOTE
} >"$work/remote.sh"

in_mongo sh -s <"$work/remote.sh" 2>&1 | tee "$work/log"
grep -q '^reseed-complete' "$work/log" || { echo "The $target reseed failed." >&2; exit 1; }
echo "The $target database now matches fixtures/seed-data."
