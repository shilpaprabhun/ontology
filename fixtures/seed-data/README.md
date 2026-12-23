# Seed data

These files are the single source of the seed data. The seed command reads them through [seed.go](../seed.go), checks them against the [business rules](../../contracts/domain-model.md#business-rules), and loads them into MongoDB.

The data describes an Indian online store on 8 December 2026 at 12:00 UTC. It has real brands and recognisable products, invented customers, and orders placed from September to December 2026. Prices, stock levels and product details are illustrative and have not been checked against live listings.

## Files

Each file holds one MongoDB collection, with one record per line. The fields are in the [schema dictionary](../../contracts/schemas.md).

| File | Records | Links to |
| --- | --- | --- |
| [categories.json](categories.json) | 26 | Parent category, return policy |
| [brands.json](brands.json) | 83 | |
| [products.json](products.json) | 117 | Category, brand |
| [prices.json](prices.json) | 117 | Product |
| [stock.json](stock.json) | 117 | Product |
| [customers.json](customers.json) | 40 | |
| [carts.json](carts.json) | 27 | Customer, products |
| [orders.json](orders.json) | 74 | Customer, products, promotion, coupon, service area |
| [payments.json](payments.json) | 67 | Order |
| [shipments.json](shipments.json) | 72 | Order, products |
| [return-policies.json](return-policies.json) | 4 | |
| [service-areas.json](service-areas.json) | 15 | |
| [promotions.json](promotions.json) | 4 | Product, category or brand |
| [coupons.json](coupons.json) | 3 | Categories, brands |
| [returns.json](returns.json) | 8 | Order, shipment, products |
| [refunds.json](refunds.json) | 5 | Order, return |

After an edit, run `make verify`. It rejects a broken link or rule, and checks the record counts. Then load the files with `./scripts/reseed.sh local` or `make seed-railway`. Both delete records that are not in these files.

## Records the tests rely on

| Case | ID |
| --- | --- |
| Shopper followed from cart to delivery | `customer-1001` (Ananya Iyer) |
| Product that shopper buys, ordered at INR 450.00 and now INR 500.00 | `sku-nivia-storm-football-5` |
| Brand of that product | `brand-nivia` |
| That shopper's order, sent in two shipments | `order-1050` |
| Category with no products | `cat-musical-instruments` |
| Sold-out product | `sku-google-pixel-8a-128gb` |
| Product with exactly 7 in stock | `sku-samsung-crystal-4k-55` |
| Customer with no orders and no cart | `customer-1040` (Swati Saxena) |
| Customer with two orders placed at the same moment | `customer-1002` (Rohan Mehta) |
| The two orders placed at the same moment | `order-1038`, `order-1039` |
| The order placed 30 minutes before them | `order-1037` |
| Customer with an empty cart | `customer-1012` (Rahul Verma) |
| Order awaiting payment | `order-1060` |
| Paid order awaiting dispatch | `order-1056` |

## Records for the extension rules

| Case | ID |
| --- | --- |
| Unwanted shoes, then the jacket, returned and refunded | `order-1064` |
| Damaged shoes returned, with shipping refunded | `order-1065` |
| Damaged shoes exchanged | `order-1066` |
| Best of two promotions, plus a coupon | `order-1067` |
| Cash on delivery: paid, refused, on its way | `order-1068`, `order-1069`, `order-1070` |
| Cancelled order | `order-1071` |
| Age-restricted product and its verified buyer | `sku-rockstar-gta-v-ps5`, `customer-1010` |
| Coupon for Gold and Platinum customers | `order-1073` |
| Coupon that covers only some of the order | `order-1074` |
| Return waiting for its refund | `order-1043` |
| Exchange waiting for its replacement, which reserves a unit | `order-1048` |
| Product no longer sold but on a past order | `sku-philips-air-purifier-ac1215`, `order-1032` |
| Unsellable units held as safety stock | `sku-voltas-split-ac-1-5t` |
