# Pick & Parcel Railway release

The GraphQL API serves the synthetic dataset over public HTTPS. The MongoDB service uses Railway private networking and a persistent 500 MB volume. The API uses the scoped MongoDB reader. [Production deployment](https://railway.com/project/32ec19f7-7d8a-4ba7-bbcc-ff22dcc2d97f/service/bd134509-2c02-4909-bb3c-8e4a57e41fd2?id=0a0991b7-580a-47e7-8486-6e02a935c978)

- Railway project `believable-respect`, environment `production`, region `iad`.
- Current API release `3b8086cb-8364-42ee-896f-46e607b966ff`, deployed on 2026-12-23. See [model extension](#model-extension-on-2026-12-23). The next three lines describe the first release.
- Deployed API image digest `sha256:05d2ae82b3d68c27c8394e16cd13cd83470ace12b6cd8493344de17a01ca42fa`.
- Deployed source revision `90e0263206481fe13d308adc267d6ca78650bd70`.
- API release `0a0991b7-580a-47e7-8486-6e02a935c978`. MongoDB release `f4243b8b-3bdc-4033-bc6e-89efa83aebca`.
- Synthetic-data endpoint [POST /graphql](https://api-production-34be3a5a.up.railway.app/graphql). Health endpoint [GET /ready](https://api-production-34be3a5a.up.railway.app/ready).

## Local evidence

- `make verify` passed Go formatting, vet, tests, build, and offline GraphQL regeneration. `go test -race ./...` passed.
- Compose initialized and seeded real MongoDB twice using the scoped roles. The seed verified every stored record against the deterministic fixture. The reader role denied writes, MongoDB rejected malformed products and duplicate shipment keys, and a seed rerun recovered a missing shipment in the disposable database.
- Query plans used the category/SKU, customer/timestamp/order, and order/shipment indexes. MongoDB outage made readiness return HTTP 503. Readiness returned HTTP 200 on recovery.
- Changing the current SKU price to INR 550.00 made the cart quote INR 1,100.00 and preserved the INR 900.00 order and capture. Reading a two-unit cart selection left available stock at seven. The verification restored the original fixture and passed `parcel check-seed`.
- `PARCEL_TEST_URL=http://127.0.0.1:18080 make verify-integration` passed on the release revision. It covered all eleven GraphQL reads, empty and absent relationships, and cursor pagination.

## Hosted evidence

- The initial `railway config plan` added the two permanent services and volume with zero destructive changes. The temporary private bootstrap service provisioned database roles and ran the initializer and loader with their scoped credentials. Its first attempt hit MongoDB’s 500 MB default index-build disk reserve. A reviewed change lowered the reserve to 100 MB on the existing volume. The retry `cb0fe3c6-ea01-4867-9a83-0d6cef6b29dc` initialized and seeded successfully, verified the stored records, and exited. The temporary bootstrap service and its runtime variables were removed. [MongoDB index-build disk reserve](https://www.mongodb.com/docs/v8.0/reference/parameters/#mongodb-parameter-param.indexBuildMinAvailableDiskSpaceMB)
- Railway marked the API deployment successful. `railway private-network status --service mongo` showed `mongo.railway.internal` ready. Domain and TCP proxy listings for MongoDB were empty.
- `PARCEL_TEST_URL=https://api-production-34be3a5a.up.railway.app make verify-integration` returned HTTP 200 with matching fixture data for all eleven fields. The direct demo GraphQL invocation returned INR 500.00 list price, INR 1,000.00 cart, INR 900.00 historical order, INR 900.00 capture, and two one-unit shipments.
- Railway logged a clean MongoDB restart on the existing volume. The hosted integration suite passed a second time with the same fixture results after that restart. A final `railway config plan` reported the configuration up to date.
- The seed contains 20 categories, 25 brands, 500 products, 500 prices, 500 stock records, 1,000 customers, 600 carts, 3,000 orders, 2,400 payments, and 2,100 shipments.

## Reseed on 2026-12-23

- Before the change, the production database held the original 20 categories, 25 brands, 500 products, 1,000 customers and 3,000 orders, with no records outside that generated set.
- `make seed-railway` replaced them with [fixtures/seed-data](../fixtures/seed-data/README.md). Two consecutive runs succeeded, and the hosted integration suite passed after each.
- The database then held 20 categories, 82 brands, 114 products, 114 prices, 114 stock records, 40 customers, 27 carts, 63 orders, 59 payments, and 61 shipments. The temporary database user was gone. The API was not redeployed.
- To restore the original data, check out revision `14c3181`, clear the ten collections, and load its seed. The hosted evidence above describes that earlier data.

## Model extension on 2026-12-23

- Before the change, a read of the production database matched the committed seed exactly in all ten collections.
- `./scripts/reseed.sh railway` updated the collection rules and loaded the extended [seed data](../fixtures/seed-data/README.md). A read afterwards found 16 collections with the expected record counts.
- With the earlier API still running, the hosted suite failed one check: `order-1064` returned INR 5,000.00 instead of INR 4,600.00, because that release ignores discounts and shipping.
- API release `3b8086cb-8364-42ee-896f-46e607b966ff`, image `sha256:6da6ed1b18bc6f2606f786ac29214de1976face57fd53f94a1fe4f807ae32051`, was deployed with `railway up` from uncommitted changes on top of revision `e20b285`. The hosted integration suite then passed in full. `make verify` and the local integration suite had passed first. `railway config plan` was not run, since no infrastructure configuration changed.
- To roll back, redeploy release `0a0991b7-580a-47e7-8486-6e02a935c978`. It reads the extended data but shows order totals before discounts and shipping. To restore the earlier data as well, reseed from revision `e20b285` after removing the validators added here.

## Idle and wake verification

- Railway reported both services as `SLEEPING` at `2026-12-22T08:42:29Z`. Network flow logs showed that the API’s MongoDB connections closed after the last requests. The driver polls at 15-minute intervals, disables TCP keepalives, and closes idle pooled connections after one minute.
- The first `ColdDemo` GraphQL request returned HTTP 200 in 2.756356 seconds with the expected seeded prices, totals, and two dispatches. Railway then reported both services as `SUCCESS`.
- `railway usage` reported USD 0.0030 in workspace usage at verification, within the plan’s USD 5 budget. [Railway Serverless](https://docs.railway.com/deployments/serverless) · [Free-plan usage](https://docs.railway.com/pricing/free-plan)

## Rollback and recovery

Use the successful API deployment linked above as the initial rollback revision. Redeploy that release from the API service’s Railway deployment history and rerun the hosted verification with the MongoDB volume attached. [Railway rollback](https://docs.railway.com/deployments/deployment-actions#rollback)

For a fresh target, load securely stored URL-safe values into `PARCEL_RAILWAY_ROOT_PASSWORD`, `PARCEL_RAILWAY_API_PASSWORD`, `PARCEL_RAILWAY_INIT_PASSWORD`, and `PARCEL_RAILWAY_SEED_PASSWORD`. Preview with `PARCEL_RAILWAY_SET_SECRETS=1 railway config plan` and apply the reviewed plan with the same flag. To rebuild the synthetic dataset, enable the private one-off service with `PARCEL_RAILWAY_BOOTSTRAP=1` during preview and apply. Run `railway up --service bootstrap --detach`, verify the initialization and seed steps in the deployment logs, then remove the temporary service. The permanent API continues to run with its reader credential.
