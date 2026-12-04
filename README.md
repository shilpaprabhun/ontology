# ontology

## Pick & Parcel | E-commerce ontology spike

**Proposed plan for approval.** Pick & Parcel is a small online shop. The spike follows a product from the catalog to a shopper's cart, then through ordering, payment, and shipment. It should answer “What would my cart cost today?” and “What did I pay for the same product last time?”

**Simplicity is a mandatory design rule.** Every entity, field, index, and service must support a named business rule or an agreed read operation. When two designs satisfy those needs, choose the one with fewer moving parts.

### 1. Agree on the domain model

The six domains contain eight bounded contexts. Merchandising separates product identity from pricing. Sales separates a shopper's editable cart from the purchase recorded at placement. Each context owns its terms and records. All eight share one deployment.

| Domain | Bounded context | Entities and their meaning |
| --- | --- | --- |
| Merchandising | Product catalog | **Category** groups products for browsing. **Brand** identifies the label under which products are sold. **Product** describes one sellable SKU and identifies its category and brand. |
| Merchandising | Pricing | **ProductPrice** sets the current selling price of one SKU. Catalog reads and cart estimates use this price, and Ordering captures it at placement. |
| Customers | Shopper profiles | **Customer** is a registered shopper who can place orders. |
| Sales | Shopping cart | **Cart** holds a customer's current selections. **CartLine** records how many units of one SKU the shopper wants. |
| Sales | Ordering | **Order** records a purchase placed by one customer. **OrderLine** preserves the SKU, quantity, and unit price agreed at placement. |
| Inventory | Stock availability | **StockItem** records the units of one product currently available to sell at the shop's single stock location. |
| Payments | Payment capture | **Payment** records a successful capture of the full order amount. |
| Fulfillment | Shipping | **Shipment** records one dispatch for an order and, when known, its delivery. **ShipmentLine** records how many units of an ordered SKU went in that dispatch. |

### 2. Define relationships and business rules

| Relationship | Cardinality and meaning |
| --- | --- |
| Category groups Product | A category has zero or more products. Each product belongs to exactly one category. |
| Brand labels Product | A brand labels zero or more products. Each product belongs to exactly one brand. |
| Product has ProductPrice | Each product has exactly one current price. Each price applies to exactly one product. |
| Product has StockItem | Each product has exactly one stock record. Each stock record represents exactly one product, including when its quantity is zero. |
| Customer owns Cart | A customer has zero or one current cart. Each cart belongs to exactly one customer. |
| Cart contains CartLine | A cart contains zero or more lines. Each line belongs to exactly one cart. |
| CartLine refers to Product | Each cart line selects one product. A product can appear in many carts and at most once per cart. |
| Customer places Order | A customer places zero or more orders. Each order belongs to exactly one customer. |
| Order contains OrderLine | Each order contains one or more lines. Each line belongs to exactly one order. |
| OrderLine refers to Product | Each line refers to exactly one product. A product can appear on zero or more lines across orders and at most once per order. |
| Order has Payment | Each order has zero or one payment. Each payment belongs to exactly one order. |
| Order has Shipment | An order has zero or more shipments. Each shipment belongs to exactly one order. |
| Shipment contains ShipmentLine | A shipment has one or more lines. Each shipment line belongs to exactly one shipment. |
| ShipmentLine fulfills OrderLine | Each shipment line references one line of the same order by SKU. An order line can be fulfilled by zero or more shipment lines across different shipments. |

Use these rules as acceptance checks for both the model and its sample data.

- **CAT-01.** A product has a nonblank description and brand name. Its `brandId` references an existing Brand, and its `brandName` matches that brand's `name`. Brand owns the name. The seed loader copies it into product records for catalog reads.
- Quantities on cart and order lines are positive integers. Available stock is a nonnegative integer. Selecting a product in a cart leaves stock available to other shoppers.
- **MONEY-01.** Every monetary value uses the shared `Money` schema below. Pricing owns one current price per SKU. Each cart or order uses one currency throughout its lines and total. A payment matches the order in both amount and currency.
- A cart's estimated total is the sum of quantity × current unit price. An empty cart returns zero in the shop currency. At placement, Ordering copies the SKUs and quantities and captures each unit price with its currency. Later cart edits and price changes leave those lines intact.
- The order total is the sum of quantity × captured unit price over its lines. The spike models merchandise value only. Payment is captured at or after placement.
- **SHIP-01.** Dispatch requires a captured payment. Each shipment contains positive integer quantities and lists each SKU at most once. For each order line, the sum dispatched across all shipments must be at most the quantity ordered. An order is fully dispatched when every line reaches its ordered quantity. Each shipment's delivery time must be at or after its own dispatch time.

### 3. Specify schemas and storage

Publish a data dictionary and reusable schemas in the OpenAPI contract. For each entity, define its identifier, field types, required fields, units, constraints, references, and one valid example. IDs, names, and descriptions are strings. All fields are required except where marked.

**Money.** Use two required fields, for example `{"amount":"450.00","currency":"INR"}`. Store and return the same two-field object. `amount` is a nonnegative decimal string in the currency's major unit. Perform arithmetic with exact decimals. `currency` is an assigned uppercase ISO 4217 alphabetic code. Validate fractional precision for that currency. The sample shop uses INR. [ISO 4217 currency codes and minor units](https://www.six-group.com/en/products-services/financial-information/market-reference-data/data-standards.html)

**Dates and times.** Store and return UTC timestamps using the RFC 3339 profile of ISO 8601, for example `2026-12-04T09:30:00Z`. [RFC 3339 timestamp format](https://www.rfc-editor.org/rfc/rfc3339.html#section-5.6)

| Entity | Proposed fields | MongoDB representation |
| --- | --- | --- |
| Category | `categoryId`, `name` | Categories collection keyed by `categoryId` |
| Brand | `brandId`, `name` | Brands collection keyed by `brandId` |
| Product | `productId` (SKU), `categoryId`, `name`, `description`, `brandId`, `brandName` | Products collection keyed by `productId` |
| ProductPrice | `productId`, `listPrice` (Money) | Prices collection keyed by `productId` |
| Customer | `customerId`, `displayName` | Customers collection keyed by `customerId` |
| Cart | `customerId`, `lines[]`. The response includes derived `estimatedTotal` (Money). | Carts collection keyed by `customerId` |
| CartLine | `productId`, `quantity`. The response includes the current `listPrice` (Money) from Pricing. | Embedded in its cart, identified by `productId` within that cart |
| Order | `orderId`, `customerId`, `placedAt`, `lines[]`. The response includes derived `total` (Money). | Orders collection keyed by `orderId` |
| OrderLine | `productId`, `quantity`, `unitPrice` (Money) | Embedded in its order, identified by `productId` within that order |
| StockItem | `productId`, `availableQuantity` | Stock collection keyed by `productId` |
| Payment | `orderId`, `capturedAmount` (Money), `capturedAt` | Payments collection keyed by `orderId` |
| Shipment | `orderId`, `shipmentId`, `lines[]`, `dispatchedAt`, optional `deliveredAt` | Shipments collection with a unique compound key on `orderId` and `shipmentId` |
| ShipmentLine | `productId`, `quantity` | Embedded in its shipment, identified by `productId` within that shipment |

This gives thirteen business entities and ten collections. Cart, order, and shipment lines live inside their respective parent documents. Pricing owns the current price. Each order keeps the historical price it needs to reproduce its total.

### 4. Specify the GET API and its MongoDB read paths

Use one read-only HTTP API service and one private, single-node MongoDB service in the same Railway Free project. Connect over the private network using `MONGO_URL`. The seed loader writes directly to the MongoDB collections. Run the same API and MongoDB locally with Docker Compose. [Railway MongoDB](https://docs.railway.com/databases/mongodb)

Railway Free includes $5 in shared monthly usage credits. Services stop for the billing cycle if the credit runs out. MongoDB typically sleeps after 5 to 10 minutes without outbound traffic and wakes on the next connection. The first read may take longer. Configure the API to avoid background database traffic that would keep MongoDB awake. [Railway Free](https://docs.railway.com/pricing/free-plan) · [Railway idle detection](https://docs.railway.com/deployments/serverless)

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

Deliver an OpenAPI document with parameters, response schemas, and examples. Specify `200` for a successful read, including an empty collection for an existing parent, `404` for a missing resource or parent, and `400` for invalid pagination. Collection routes accept `limit` and an opaque `cursor`, and return `items` plus `nextCursor` when a page can be continued. Nested collections check that the parent exists. [MongoDB compound indexes](https://www.mongodb.com/docs/manual/core/indexes/index-types/index-compound/)

### 5. Seed the collections and verify the spike

Use one repeatable seed command with a fixed random seed, stable IDs, and synthetic shopper names. Target 20 categories, 25 brands, 500 products with one price and one stock record each, and 1,000 customers. Give 600 customers a cart, including 50 empty carts. Seed 3,000 orders with about 9,000 embedded order lines. Of the 2,400 paid orders, give 1,500 one shipment each and 300 two shipments each, for 2,100 shipments. This leaves 600 orders awaiting payment and 600 paid orders awaiting their first dispatch.

1. Generate and validate the dataset against the schemas and business rules before loading it. Include a category with no products, a customer with no orders, a sold-out product, and an order whose captured price differs from today's list price.
2. Load brands, categories, and customers first, then products, prices, and stock, then carts, orders, payments, and shipments. Retry unfinished writes. Rerunning the same seed against the spike collections must converge on the same records and counts.
3. Read the loaded records back, check references and cardinalities in both directions, and recompute cart and order totals. Exercise every GET route, including empty and absent carts, absent payments, orders with zero, one, or multiple shipments, and pagination across at least two pages.
4. Demonstrate one shopper who ordered two units at INR 450.00 each and now has two of the same SKU in their cart at INR 500.00 each. Expect INR 1,000.00 in the cart and INR 900.00 on the order and payment. Dispatch one unit in each of two shipments. The first leaves one unit outstanding and the second completes dispatch.
5. Check invalid examples separately from the seed data. Reject a product with a blank description or a mismatched brand name (CAT-01), a missing currency, unassigned code, or payment in a different currency (MONEY-01), and a third unit dispatched against a two-unit order line (SHIP-01).

The spike is complete when the example responses satisfy the API schemas, the loaded data passes the business rules, and a second seed run reproduces the dataset.

Keep `make verify` usable offline. Check Railway separately by confirming MongoDB sleeps after outbound traffic stops, then using a GET route to verify it wakes and returns the seeded data.

**Approval requested** for the eight bounded contexts across six domains, the proposed GET routes, and seed volume. The spike assumes one shop using INR, one stock location, one brand and one current price per SKU, at most one active cart per shopper, and full payment before the first shipment. Approval starts work on the schemas and API contract, followed by the API implementation, data load, and verification.
