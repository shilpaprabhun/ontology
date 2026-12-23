# Fixtures

Store small synthetic examples with stable identifiers, timestamps, and independently specified expected results. Include relevant invalid examples and point each case to the contract or rule it exercises. Give generated datasets a fixed seed and a reproducible generation command when they are introduced.

## Seed dataset and acceptance cases

The examples exercise the [domain rules](../contracts/domain-model.md#business-rules) and the [schema dictionary](../contracts/schemas.md).

Use one repeatable seed command that loads the records in [seed-data](seed-data/README.md), with stable IDs and synthetic shopper names. The set has 26 categories in a tree, 83 brands, 117 products with one price and one stock record each, and 40 customers. It gives 27 customers a cart, including 3 empty carts. It has 74 orders with 131 embedded order lines. Of the 67 paid orders, 63 have shipments: 56 have one and 7 have two. Two unpaid cash on delivery orders have one shipment each, for 72 in total. Of the other orders, 4 await payment, 4 are paid and await dispatch, and 1 is cancelled. The set also has 4 return policies, 15 service areas, 4 promotions, 3 coupons, 8 returns and 5 refunds.

1. Validate the dataset against the schemas and business rules before loading it. Include a category with no products, a customer with no orders, a sold-out product, and an order whose captured price differs from today's list price.
2. Load return policies, service areas, brands, categories, and customers first, then products, prices, and stock, then promotions, coupons, carts, orders, payments, shipments, returns, and refunds. Retry unfinished writes. Rerunning the same seed against the spike collections must converge on the same records and counts.
3. Read the loaded records back, check references and cardinalities in both directions, and recompute cart and order totals. Exercise all eleven GraphQL reads, including empty and absent carts, absent payments, orders with zero, one, or multiple shipments, and pagination across at least two pages.
4. Demonstrate one shopper who ordered two units at INR 450.00 each and now has two of the same SKU in their cart at INR 500.00 each. Expect INR 1,000.00 in the cart and INR 900.00 on the order and payment. Dispatch one unit in each of two shipments. The first leaves one unit outstanding and the second completes dispatch.
5. Check invalid examples separately from the seed data. Reject a product with a blank description or a mismatched brand name (CAT-01), a missing currency, unassigned code, or payment in a different currency (MONEY-01), and a third unit dispatched against a two-unit order line (SHIP-01). Reject at least one invalid case for each model extension rule that the loader checks.
6. Reproduce the [refund example](../contracts/domain-model.md#refund-example) from the stored orders `order-1064`, `order-1065` and `order-1066`.

The spike is complete when the example responses satisfy the API schemas, the loaded data passes the business rules, and a second seed run reproduces the dataset.
