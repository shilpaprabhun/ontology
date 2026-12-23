# Seed data

These files are the single source of the seed data. The seed command reads them through [seed.go](../seed.go), checks them against the [business rules](../../contracts/domain-model.md#business-rules), and loads them into MongoDB.

The data describes an Indian online store on 8 December 2026 at 12:00 UTC. It has real brands and recognisable products, invented customers, and orders placed from September to December 2026. Prices, stock levels and product details are illustrative and have not been checked against live listings.

## Files

Each file holds one MongoDB collection, with one record per line. The fields are in the [schema dictionary](../../contracts/schemas.md).

| File | Records | Links to |
| --- | --- | --- |
| [categories.json](categories.json) | 20 | |
| [brands.json](brands.json) | 82 | |
| [products.json](products.json) | 114 | Category, brand |
| [prices.json](prices.json) | 114 | Product |
| [stock.json](stock.json) | 114 | Product |
| [customers.json](customers.json) | 40 | |
| [carts.json](carts.json) | 27 | Customer, products |
| [orders.json](orders.json) | 63 | Customer, products |
| [payments.json](payments.json) | 59 | Order |
| [shipments.json](shipments.json) | 61 | Order, products |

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
