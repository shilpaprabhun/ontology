# Entity schemas and storage

This dictionary defines the proposed fields and persistence mapping. IDs, names, and descriptions are strings. Quantities are integers. All fields are required except where marked. Fields described as derived or supplied on read appear in responses. [Entity ownership and business rules](domain-model.md)

## Shared types

**Money.** Use two required fields, for example `{"amount":"450.00","currency":"INR"}`. Store and return the same two-field object. `amount` is a nonnegative decimal string in the currency's major unit. Perform arithmetic with exact decimals. `currency` is an assigned uppercase ISO 4217 alphabetic code. Validate fractional precision for that currency. The sample shop uses INR. [ISO 4217 currency codes and minor units](https://www.six-group.com/en/products-services/financial-information/market-reference-data/data-standards.html)

**Dates and times.** Store and return UTC timestamps using the RFC 3339 profile of ISO 8601, for example `2026-12-04T09:30:00Z`. [RFC 3339 timestamp format](https://www.rfc-editor.org/rfc/rfc3339.html#section-5.6)

## Entity fields and collection keys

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
