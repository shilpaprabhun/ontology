# Domain model

Pick & Parcel models one shop, one stock location, and purchases of physical products. Field definitions live in the [schema dictionary](schemas.md).

The first sections cover the original shopping journey. The [model extension](#model-extension) adds category hierarchy, promotions, stock reservations, cash on delivery, loyalty tiers, returns and refunds. The database and seed data hold both parts.

## Bounded contexts and entity ownership

The original six domains contain eight bounded contexts. Merchandising separates product identity from pricing. Sales separates a shopper's editable cart from the purchase recorded at placement. Each context owns its terms and records. All contexts share one deployment.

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

## Relationships and cardinalities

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

## Business rules

- **CAT-01.** A product has a nonblank description and brand name. Its `brandId` references an existing Brand, and its `brandName` matches that brand's `name`. Brand owns the name. The seed loader copies it into product records for catalog reads.
- **INV-01 (Stock availability).** Available stock is a nonnegative integer. Selecting a product in a cart leaves stock available to other shoppers.
- **MONEY-01 (Pricing).** Every monetary value uses the shared `Money` schema. Pricing owns one current price per SKU. Each cart or order uses one currency throughout its lines and total. A payment matches the order total (ORD-05) in both amount and currency. [Money schema](schemas.md#shared-types)
- **CART-01 (Shopping cart).** Quantities on cart lines are positive integers. A cart's estimated total is the sum of quantity × current unit price, before discounts and shipping. An empty cart returns zero in the shop currency.
- **ORD-01 (Ordering).** Quantities on order lines are positive integers. At placement, Ordering copies the SKUs and quantities and captures each unit price, before discounts, with its currency. It also captures each line's discounts and return window. Later cart edits, price changes and policy changes leave those lines intact. ORD-05 defines the order total.
- **PAY-01 (Payment capture).** A prepaid order is captured at or after placement. A cash on delivery order is captured at or after delivery. A cancelled order has no payment.
- **SHIP-01.** Dispatch of a prepaid order requires a captured payment. A cash on delivery order is dispatched at or after placement, in one shipment containing every unit ordered. A cancelled order has no shipments. Each shipment contains positive integer quantities and lists each SKU at most once. For each order line, the sum dispatched across all shipments must be at most the quantity ordered. An order is fully dispatched when every line reaches its ordered quantity. Each shipment's delivery time must be at or after its own dispatch time. A shipment is either delivered or refused, never both, and a refusal is at or after dispatch. Replacement shipments follow RET-06 and are left out of these payment and quantity checks.

## Model extension

This extension grows the model from thirteen entities to twenty and from eight bounded contexts to ten. The [extension fields](schemas.md#extension-fields) list the matching schema changes.

The seed loader checks every rule here that stored records can show, using the sample products, customers and service areas as they stood at placement. Three rules describe decisions and have no code yet: CAT-03, CAT-05 and the placement-time checks of ORD-02 for sellability and stock. The GraphQL schema does not expose the new fields yet. The API uses the extension only for the order total (ORD-05).

The shop owner agreed the amounts, percentages and periods in these rules on 23 December 2026.

### New entities and ownership

| Domain | Bounded context | Entities and their meaning |
| --- | --- | --- |
| Merchandising | Promotions (new) | **Promotion** reduces the price of a product, or of every product in a category or brand. **Coupon** reduces an order that meets its conditions. |
| After-sales | Returns (new) | **ReturnPolicy** sets how long a delivered product can be returned. **Return** records one request to send back delivered units for a refund or an exchange. **ReturnLine** records the units, reason and condition for one SKU from one shipment. |
| Payments | Payment capture | **Refund** records money given back for one return. |
| Fulfillment | Shipping | **ServiceArea** is a postal code the shop delivers to, and states whether cash on delivery is offered there. |

Shopper profiles owns the loyalty tier. Stock availability owns the available quantity. Both are calculated from other records. The seed keeps a copy of the available quantity on each stock record for reads, and the loader rejects a copy that differs from INV-02.

### New relationships and cardinalities

| Relationship | Cardinality and meaning |
| --- | --- |
| Category contains Category | A category has zero or one parent and zero or more children. |
| ReturnPolicy governs Category | A category names zero or one policy of its own. A policy applies to zero or more categories. |
| Promotion targets Product, Category or Brand | Each promotion targets exactly one product, category or brand. Each of these can have zero or more promotions. |
| Coupon is limited to Category and Brand | A coupon names zero or more categories and zero or more brands. |
| Cart selects Coupon | A cart has zero or one coupon. A coupon can be in many carts. |
| Order uses Coupon | An order has zero or one coupon. A coupon can be used by many orders. |
| OrderLine uses Promotion | An order line has zero or one promotion. A promotion can apply to many order lines. |
| Order ships to ServiceArea | Each order has one delivery postal code, which was a service area at placement. A service area receives zero or more orders. |
| Order has Return | An order has zero or more returns. Each return belongs to exactly one order. |
| Return contains ReturnLine | A return has one or more lines. Each line belongs to exactly one return. |
| ReturnLine sends back ShipmentLine | Each return line references one shipment line of the same order. A shipment line can have return lines in zero or more returns. |
| Return has Refund | A return for refund has zero or one refund. An exchange has none. Each refund belongs to exactly one return. |
| Return has replacement Shipment | An exchange has zero or one replacement shipment. A return for refund has none. Each shipment replaces the units of zero or one return. |
| Payment has Refund | A payment has zero or more refunds. Each refund belongs to exactly one payment. |

### Extension rules

**Product catalog**

- **CAT-02 (Hierarchy).** Categories form a tree with no cycles. Products belong only to categories without children. A category without its own return policy uses that of its nearest ancestor that has one. Every top-level category has a policy.
- **CAT-03 (Sellable).** A product is sellable when it has a current price and the product, its brand, its category and every ancestor category are active. Past orders keep products that are no longer sellable.
- **CAT-04 (Age restriction).** A customer can order a product with a minimum age only when their verified minimum age is at least that age.
- **CAT-05 (Substitutes).** A substitute is a different product in the same category that is sellable and has available stock. Its list price is within 15% of the original's, inclusive. The customer must satisfy CAT-04 and INV-04 for it. Without a known customer, age-restricted products are excluded.

**Promotions**

- **PROMO-01 (Coupon eligibility).** A coupon is valid from its start up to, but not including, its end. The customer's tier must be one it allows, and neither its total nor its per-customer limit may be reached. Orders that were not cancelled count as uses. An eligible line matches one of its categories, including their descendants, and one of its brands. An empty list means no restriction. The eligible lines, after product discounts, must reach the minimum spend.
- **PROMO-02 (Stacking).** Each order line gets at most one promotion, the valid one that saves the most. Ties go to the lowest `promotionId`. A category promotion covers its descendants. The order can then use one coupon, applied to the reduced value of the eligible lines. No discount exceeds the value it applies to. Percentage discounts round half up to the currency's minor unit.
- **PROMO-04 (Allocation).** A coupon discount is split across eligible lines in proportion to their value after product discounts. Shares are rounded down to the minor unit. Leftover units go one each to the lines of highest value, with ties in ascending `productId` order. The shares add up to the coupon discount exactly.

A promotion or coupon keeps its discount and conditions once an order uses it. Changed terms need a new record.

**Shopper profiles**

- **CUST-01 (Loyalty tier).** At any moment, the tier depends on spend on units delivered in the preceding 12 months. Gold starts at INR 25,000 and Platinum at INR 75,000. Everyone else is Silver. A unit counts once its return window and the 48-hour reporting period in RET-02 have both ended, provided it was not returned. Its value is what was paid for it after discounts, excluding shipping.

**Stock availability**

- **INV-02 (Reservations).** Available quantity is on hand − reserved − safety stock, or zero if that is negative. Reserved units are those ordered but not yet dispatched on orders that were not cancelled, plus replacement units requested but not yet dispatched. Placing an order or requesting an exchange reserves units. Adding to a cart does not.
- **INV-04 (Purchase limits).** For a product with a purchase limit, the units in a new order plus those the customer ordered in the preceding 30 days cannot exceed the limit. Cancelled orders do not count.

**Ordering**

- **ORD-02 (Placement).** Every line must be sellable (CAT-03), allowed for the customer (CAT-04, INV-04) and within available stock (INV-02). The delivery postal code must be a service area. A selected coupon must satisfy PROMO-01, and cash on delivery must satisfy PAY-02. If any check fails, the whole order is rejected with every reason. The checks apply at placement and are not repeated on past orders.
- **ORD-04 (Cancellation).** Only a whole order can be cancelled, at or after placement, and only before any payment capture or dispatch.
- **ORD-05 (Total).** The order total is the sum of quantity × captured unit price, less product and coupon discounts, plus the shipping charge. Prices and the shipping charge include tax.

**Payment capture**

- **PAY-02 (Cash on delivery).** Cash on delivery requires an order total of at most INR 20,000, a service area that offers it, and only products that allow it. The customer must have fewer than two refused shipments in the 180 days before placement.
- **PAY-03 (Refund limit).** A refund requires a captured payment and a valid return for refund, and is issued at or after the request. Across an order, item refunds never exceed the amount paid for its items, and shipping refunds never exceed its shipping charge.

**Returns**

- **RET-01 (Return window).** A unit can be returned from its shipment's delivery until the return window captured on its order line ends. The window comes from the category policy at placement (CAT-02) and is zero for final-sale products. Each day is 24 hours.
- **RET-02 (Exclusions and exceptions).** Opened hygiene products cannot be returned. A damaged or wrong item reported within 48 hours of delivery can always be returned, whatever its window, final-sale status or condition.
- **RET-03 (Quantity).** Return quantities are positive integers. Across all returns, the units returned from a shipment line cannot exceed the units delivered on it.
- **RET-04 (Item refund).** The item refund is the amount paid for all items, less the value of the units kept, less earlier item refunds, and never below zero. Exchanged units count as kept. Kept units are valued at their price after both discounts while the order still meets the coupon's minimum spend. Otherwise they lose the coupon discount and are valued after product discounts only. The minimum-spend check includes units returned as damaged or wrong, so those returns never cost the customer the coupon. Part of a line is valued in proportion to its quantity, rounded half up to the minor unit.
- **RET-06 (Exchange).** Only damaged or wrong items can be exchanged. The replacement is the same SKU and quantity and needs available stock at the request. It ships in one shipment, at or after the request, at no extra charge. An exchange refunds neither the items nor the shipping charge. A replacement can itself be returned, with its return window starting at its own delivery.
- **RET-07 (Shipping refund).** A return for refund that includes a damaged or wrong item also refunds the order's full shipping charge, once per order. Returns of unwanted items alone do not refund shipping.

### Refund example

A customer buys a jacket for INR 3,000 and shoes for INR 2,000 with a coupon for INR 500 off a minimum spend of INR 4,000. They pay INR 4,500 for the items and INR 100 for shipping. PROMO-04 allocates INR 300 to the jacket and INR 200 to the shoes.

| Case | Item refund (RET-04) | Shipping refund (RET-07) | Total |
| --- | --- | --- | --- |
| Shoes returned as unwanted | 4,500 − 3,000 (jacket without coupon) = 1,500 | 0 | INR 1,500 |
| Jacket then also returned as unwanted | 4,500 − 0 − 1,500 already refunded = 3,000 | 0 | INR 3,000 |
| Damaged shoes returned for refund instead | 4,500 − 2,700 (jacket keeps its coupon share) = 1,800 | 100 | INR 1,900 |
| Damaged shoes exchanged instead | 4,500 − 4,500 (both items kept) = 0 | 0 | No refund and no extra charge |

### Left for later

These areas have no entities or rules in this version. Add them only when an agreed read needs them.

- Tax classes, price history, maximum retail price and floor prices
- Shipping charge rules, delivery dates and dangerous goods
- Automatic expiry of unpaid orders, partial cancellation, and cancellation after payment
- Refund of prepaid orders refused at delivery, and replacements refused at delivery
- Exchanges for a different product or size
- Refund methods, return inspection, warranties, reviews, fraud holds and pre-orders
