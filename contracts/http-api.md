# HTTP read contract

This reference covers the eleven domain GET routes. Product detail and product lists include the catalog fields and current price. Collection routes use the stable ordering specified below. [Entity field definitions](schemas.md)

| Read operation | Result and access path |
| --- | --- |
| `GET /categories` | Browse the small category list in `categoryId` order. |
| `GET /brands/{brandId}` | Read a brand's ID and name from the Brands collection. |
| `GET /categories/{categoryId}/products` | Browse products using a compound index on `categoryId` and `productId`. Each product includes its description, brand ID, and brand name. Fetch the current prices for the page's SKUs together and include `listPrice` (Money) on each product. |
| `GET /products/{productId}`, `GET /products/{productId}/stock` | Product detail combines catalog fields and the current price by SKU. The stock route reads available quantity by the same SKU. |
| `GET /customers/{customerId}`, `GET /customers/{customerId}/orders` | Read a shopper by ID or query their orders newest first using a compound index on `customerId`, descending `placedAt`, and descending `orderId`. |
| `GET /customers/{customerId}/cart` | Read the cart by customer ID and fetch current prices for its SKUs together. Return the lines and estimated total, including a zero total for an empty cart. Return `404` when the cart is absent. |
| `GET /orders/{orderId}` | Read the order, its lines with captured prices, and its calculated total. |
| `GET /orders/{orderId}/payment` | Read the captured amount and currency by order ID. |
| `GET /orders/{orderId}/shipments` | Query the Shipments collection by `orderId` and paginate in `shipmentId` order using its compound key. Return each shipment with its own ID, lines, dispatch time, and optional delivery time. An existing order awaiting dispatch returns `200` with empty `items`. |

Return `200` for a successful read, including an empty collection for an existing parent, `404` for a missing resource or parent, and `400` for invalid pagination. Collection routes accept `limit` and an opaque `cursor`, and return `items` plus `nextCursor` when a page can be continued. Nested collections check that the parent exists. [MongoDB compound indexes](https://www.mongodb.com/docs/manual/core/indexes/index-types/index-compound/)
