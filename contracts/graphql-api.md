# GraphQL read contract

The Go service exposes the eleven agreed reads as fields on one GraphQL `Query` root at `POST /graphql`. A client can select several fields in one request. Each root accepts the business key for its read, so Stock, for example, can ship independently of the priced Product view. Each feature contributes its fields to the shared schema. Entity meanings, stored fields and business rules belong to the [domain model](domain-model.md) and [schema dictionary](schemas.md).

## Fields and access paths

These signatures guide incremental delivery of the executable SDL. Parent-scoped pages are nullable so a caller can distinguish an absent parent from an existing parent with zero children.

| Query field | Resolver access path |
| --- | --- |
| `categories(limit: Int, cursor: String): CategoryPage` | Browse Categories in ascending categoryId order. |
| `brand(brandId: ID!): Brand` | Read Brands by brandId. |
| `categoryProducts(categoryId: ID!, limit: Int, cursor: String): ProductPage` | Check the Category, then use the (categoryId, productId) index in ascending SKU order. Batch current prices for the page when listPrice is selected. |
| `product(productId: ID!): Product` | Read Products by SKU. Resolve the selected catalog fields and current listPrice. |
| `stock(productId: ID!): StockItem` | Read Stock by SKU. Zero is a valid availableQuantity. |
| `customer(customerId: ID!): Customer` | Read Customers by customerId. |
| `customerOrders(customerId: ID!, limit: Int, cursor: String): OrderPage` | Check the Customer, then paginate on (customerId, placedAt descending, orderId descending). |
| `cart(customerId: ID!): Cart` | Read Carts by customerId. A quote prices the selected SKUs together and derives estimatedTotal using CART-01. |
| `order(orderId: ID!): Order` | Read Orders by orderId. Derive total from captured line prices. |
| `payment(orderId: ID!): Payment` | Read Payments by orderId for the capture amount, currency, and time. |
| `orderShipments(orderId: ID!, limit: Int, cursor: String): ShipmentPage` | Check the Order, then use the (orderId, shipmentId) key in ascending shipmentId order. |

Model business keys as `ID!`. A page has a required list `items: [T!]!` for its concrete item type and a nullable `nextCursor: String`. Use an opaque cursor scoped to the field, parent and full sort key. A final or empty page has `nextCursor: null`. The default page size is 20. The maximum is 100. Values outside 1 through 100 produce a field error.

The schema does not yet expose the [extension fields](schemas.md#extension-fields). `Order.total` applies ORD-05, so it includes discounts and shipping. For the original fields, the SDL follows the field dictionary for non-null values, including `Product.listPrice: Money!`, `Money.amount: String!` and `Money.currency: String!`. Represent time with a UTC RFC 3339 scalar. A selected unknown `Shipment.deliveredAt` returns null. Clients receive only selected fields. The Money rules also apply when clients select only one member of the object.

## Response behavior

Send a JSON request containing a query document, optional variables and operationName. Use `application/graphql-response+json` for the response. Use `GET /ready` for readiness. Requests have a 64 KiB JSON body limit, a five-second execution timeout, and a complexity budget of 2,000. The budget counts aliases and multiplies page selections by the effective page size. [GraphQL over HTTP working draft](https://http-spec.graphql.org/draft/)

- Successful execution returns HTTP 200 with the selected fields in `data`. An absent lookup or absent parent returns null for that field without an error. An existing parent with an empty collection returns an empty page. A stored empty cart returns an empty line list and a zero estimate in the shop currency.
- Malformed JSON and invalid query documents or variables fail before resolver execution. Return a 4xx response with `errors` and no `data`. A cursor or page size rejected by a resolver yields a field error with `extensions.code = BAD_USER_INPUT` and the response path, before any database call for that field.
- A store failure or a missing required price yields a sanitized field error with `extensions.code = INTERNAL_SERVER_ERROR`. Follow GraphQL non-null propagation to the nearest nullable field. An executed operation with surviving sibling data returns HTTP 200 with both `data` and `errors`. Log diagnostics server-side.

## Example acceptance operation

~~~graphql
query CompareAmounts($customer: ID!, $order: ID!) {
  cart(customerId: $customer) { estimatedTotal { amount currency } }
  order(orderId: $order) { total { amount currency } }
  payment(orderId: $order) { capturedAmount { amount currency } }
}
~~~

With `customer-1001` and `order-1050`, expect INR 1000.00, 900.00 and 900.00 respectively, with no errors. With an unknown order ID and the same customer, the cart estimate still succeeds and both order fields are null. [Seed cases](../fixtures/README.md)
