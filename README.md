# Pick & Parcel

Pick & Parcel is an e-commerce ontology spike. Its demonstration follows one shopper from a product's current price through a cart quote, a historical order, payment, and split shipments.

## Project documents

- [Domain model](contracts/domain-model.md) owns the vocabulary, bounded contexts, entity relationships, cardinalities, and business rules.
- [Entity schemas and storage](contracts/schemas.md) owns the field dictionary, shared types, document shapes, and collection keys.
- [GraphQL read contract](contracts/graphql-api.md) defines the eleven query fields, their read paths, pagination, and response behavior.
- [Seed data](fixtures/seed-data/README.md) holds the store records that the seed command loads.
- [Seed dataset and examples](fixtures/README.md) owns the target volumes and the expected results for the demonstration.
- [Implementation plan](Plans/implementation-plan.md) describes the phased implementation and acceptance checks for review.
- [Feature specs and tasks](Plans/features/README.md) describe the delivery slices, their implementation tasks, and integration checks.

See [project rules](AGENTS.md) and the [work item template](factory/work-item.md) before proposing or implementing changes.

## Run locally

Use Go 1.27.4 and Docker Compose. Prepare Go dependencies with `go mod download all` and run `make verify`. Generate URL-safe values for `MONGO_ROOT_PASSWORD`, `MONGO_API_PASSWORD`, `MONGO_INIT_PASSWORD`, and `MONGO_SEED_PASSWORD` in a local `.env` file. Compose reads this file for interpolation and injects the read-only URL into the API service.

~~~sh
set -a
. ./.env
set +a

docker compose up -d --wait mongo
docker compose build api

MONGO_URL="mongodb://parcel_admin:$MONGO_ROOT_PASSWORD@mongo:27017/admin?authSource=admin" \
  docker compose run --rm --no-deps -e MONGO_URL -e MONGO_API_PASSWORD \
    -e MONGO_INIT_PASSWORD -e MONGO_SEED_PASSWORD api /usr/local/bin/parcel provision
MONGO_URL="mongodb://parcel_init:$MONGO_INIT_PASSWORD@mongo:27017/parcel?authSource=parcel" \
  docker compose run --rm --no-deps -e MONGO_URL api /usr/local/bin/parcel init
MONGO_URL="mongodb://parcel_seed:$MONGO_SEED_PASSWORD@mongo:27017/parcel?authSource=parcel" \
  docker compose run --rm --no-deps -e MONGO_URL api /usr/local/bin/parcel seed

docker compose up -d api
PARCEL_TEST_URL=http://127.0.0.1:8080 make verify-integration
~~~

The seed loader validates all records before writing, upserts by business key, and verifies the stored records on readback. Rerun `init` or `seed` after an interrupted run. The seed command never deletes records. After you change the seed files, run `./scripts/reseed.sh local` to make the local database match them exactly, or `make seed-railway` for the [Railway database](factory/railway-release.md#reseed-the-database). `parcel check-seed` verifies the complete dataset with a read-only credential.

## Query the API

Send `POST /graphql` to the local or hosted base URL. The hosted copy still holds the [earlier seed data](Plans/railway-release-evidence.md), so the IDs below work only against the local service until it is reseeded. The query below returns the current football price and the captured order total. [Hosted GraphQL endpoint](https://api-production-34be3a5a.up.railway.app/graphql) · [Railway verification](Plans/railway-release-evidence.md)

~~~sh
curl -fsS "$PARCEL_URL/graphql" \
  -H 'Content-Type: application/json' \
  -d '{"query":"{ product(productId:\"sku-nivia-storm-football-5\"){listPrice{amount currency}} order(orderId:\"order-1050\"){total{amount currency}} }"}'
~~~
