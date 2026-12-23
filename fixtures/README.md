# Fixtures

Store small synthetic examples with stable identifiers, timestamps, and independently specified expected results. Include relevant invalid examples and point each case to the contract or rule it exercises. Give generated datasets a fixed seed and a reproducible generation command when they are introduced.

## Seed dataset and acceptance cases

The examples exercise the [domain rules](../contracts/domain-model.md#business-rules) and the [schema dictionary](../contracts/schemas.md).

Use one repeatable seed command that loads the records in [seed-data](seed-data/README.md), with stable IDs and synthetic shopper names. The set has 20 categories, 82 brands, 114 products with one price and one stock record each, and 40 customers. It gives 27 customers a cart, including 3 empty carts. It has 63 orders with 112 embedded order lines. Of the 59 paid orders, 49 have one shipment each and 6 have two shipments each, for 61 shipments. This leaves 4 orders awaiting payment and 4 paid orders awaiting their first dispatch.

1. Validate the dataset against the schemas and business rules before loading it. Include a category with no products, a customer with no orders, a sold-out product, and an order whose captured price differs from today's list price.
2. Load brands, categories, and customers first, then products, prices, and stock, then carts, orders, payments, and shipments. Retry unfinished writes. Rerunning the same seed against the spike collections must converge on the same records and counts.
3. Read the loaded records back, check references and cardinalities in both directions, and recompute cart and order totals. Exercise all eleven GraphQL reads, including empty and absent carts, absent payments, orders with zero, one, or multiple shipments, and pagination across at least two pages.
4. Demonstrate one shopper who ordered two units at INR 450.00 each and now has two of the same SKU in their cart at INR 500.00 each. Expect INR 1,000.00 in the cart and INR 900.00 on the order and payment. Dispatch one unit in each of two shipments. The first leaves one unit outstanding and the second completes dispatch.
5. Check invalid examples separately from the seed data. Reject a product with a blank description or a mismatched brand name (CAT-01), a missing currency, unassigned code, or payment in a different currency (MONEY-01), and a third unit dispatched against a two-unit order line (SHIP-01).

The spike is complete when the example responses satisfy the API schemas, the loaded data passes the business rules, and a second seed run reproduces the dataset.
