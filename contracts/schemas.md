# Entity schemas and storage

This dictionary defines the fields and persistence mapping in use today. [Extension fields](#extension-fields) lists the fields and entities added by the model extension. IDs, names, and descriptions are strings. Quantities are integers. All fields are required except where marked. Fields described as derived or supplied on read appear in responses. [Entity ownership and business rules](domain-model.md)

## Shared types

**Money.** Use two required fields, for example `{"amount":"450.00","currency":"INR"}`. Store and return the same two-field object. `amount` is a nonnegative decimal string in the currency's major unit. Perform arithmetic with exact decimals. `currency` is an assigned uppercase ISO 4217 alphabetic code. Validate fractional precision for that currency. The sample shop uses INR. [ISO 4217 currency codes and minor units](https://www.six-group.com/en/products-services/financial-information/market-reference-data/data-standards.html)

**Dates and times.** Store and return UTC timestamps using the RFC 3339 profile of ISO 8601, for example `2026-12-04T09:30:00Z`. [RFC 3339 timestamp format](https://www.rfc-editor.org/rfc/rfc3339.html#section-5.6)

## Entity fields and collection keys

| Entity | Fields | MongoDB representation |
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

The original model has thirteen business entities and ten collections. Cart, order, and shipment lines live inside their respective parent documents. Pricing owns the current price. Each order keeps the historical price it needs to reproduce its total.

## Extension fields

These fields support the [model extension](domain-model.md#model-extension). The database and seed data contain them. The GraphQL schema does not expose them yet. Fields are required unless marked optional.

### Additions to existing entities

ProductPrice, CartLine, Payment and ShipmentLine keep their current fields.

| Entity | Added fields | Rules |
| --- | --- | --- |
| Category | `active` (boolean), optional `parentCategoryId`, optional `returnPolicyId` | CAT-02, CAT-03 |
| Brand | `active` (boolean) | CAT-03 |
| Product | `active`, `hygiene`, `finalSale`, `cashOnDeliveryAllowed` (booleans), optional `minimumAge` (years), optional `purchaseLimit` (units per 30 days) | CAT-03, CAT-04, INV-04, PAY-02, RET-01, RET-02 |
| Customer | Optional `verifiedMinimumAge` (years). `loyaltyTier` is derived and not stored. | CAT-04, CUST-01 |
| Cart | Optional `couponCode` | PROMO-01 |
| StockItem | `onHandQuantity`, `safetyStock`. `availableQuantity` is a stored copy of the derived value. | INV-02 |
| Order | `paymentMethod`, `deliveryPostalCode`, `shippingCharge` (Money), optional `couponCode`, optional `cancelledAt` | ORD-04, ORD-05, PAY-02, PROMO-01 |
| OrderLine | `productDiscount` (Money), `couponDiscount` (Money), `returnWindowDays`, optional `promotionId` | PROMO-02, PROMO-04, RET-01, RET-04 |
| Shipment | Optional `refusedAt`, optional `replacementForReturnId` | PAY-02, RET-06, SHIP-01 |

Discounts on an order line are for the whole line, not per unit, and are zero when none applies. `onHandQuantity` counts the units physically in stock, so it falls at dispatch. All quantities, ages, limits and day counts are integers. Safety stock and return windows can be zero. Ages and limits are positive.

### New entities

| Entity | Fields | MongoDB representation |
| --- | --- | --- |
| ReturnPolicy | `returnPolicyId`, `name`, `windowDays` | Return policies collection keyed by `returnPolicyId` |
| Promotion | `promotionId`, `targetType`, `targetId`, `percentOff` or `amountOff` (Money per unit), `startsAt`, `endsAt` | Promotions collection keyed by `promotionId` |
| Coupon | `couponCode`, `percentOff` or `amountOff` (Money per order), `minimumSpend` (Money), `startsAt`, `endsAt`, `categoryIds[]`, `brandIds[]`, `tiers[]`, optional `usageLimit`, optional `perCustomerLimit` | Coupons collection keyed by `couponCode` |
| Return | `orderId`, `returnId`, `resolution`, `requestedAt`, `lines[]` | Returns collection with a unique compound key on `orderId` and `returnId` |
| ReturnLine | `shipmentId`, `productId`, `quantity`, `reason`, `condition` | Embedded in its return, identified by `shipmentId` and `productId` within that return |
| Refund | `orderId`, `returnId`, `itemAmount` (Money), `shippingAmount` (Money), `refundedAt`. The response includes derived `total` (Money). | Refunds collection with a unique compound key on `orderId` and `returnId` |
| ServiceArea | `postalCode`, `cashOnDelivery` (boolean) | Service areas collection keyed by `postalCode` |

Promotions and coupons set exactly one of `percentOff`, an integer from 1 to 100, and `amountOff`. Their `endsAt` is after `startsAt`. This adds seven entities and six collections, for a total of twenty entities and sixteen collections.

### Allowed values

No ISO code set covers these values, so the shop defines them. Postal codes are six-digit Indian PIN codes stored as strings.

| Field | Values |
| --- | --- |
| `paymentMethod` | `PREPAID`, `CASH_ON_DELIVERY` |
| `loyaltyTier`, `tiers[]` | `SILVER`, `GOLD`, `PLATINUM` |
| `targetType` | `PRODUCT`, `CATEGORY`, `BRAND` |
| `resolution` | `REFUND`, `EXCHANGE` |
| `reason` | `UNWANTED`, `DAMAGED`, `WRONG_ITEM` |
| `condition` | `UNOPENED`, `OPENED` |
