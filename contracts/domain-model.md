# Domain model

Pick & Parcel models one shop, one stock location, and purchases of physical products. Field definitions live in the [schema dictionary](schemas.md).

## Bounded contexts and entity ownership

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
- **MONEY-01 (Pricing).** Every monetary value uses the shared `Money` schema. Pricing owns one current price per SKU. Each cart or order uses one currency throughout its lines and total. A payment matches the order in both amount and currency. [Money schema](schemas.md#shared-types)
- **CART-01 (Shopping cart).** Quantities on cart lines are positive integers. A cart's estimated total is the sum of quantity × current unit price. An empty cart returns zero in the shop currency.
- **ORD-01 (Ordering).** Quantities on order lines are positive integers. At placement, Ordering copies the SKUs and quantities and captures each unit price with its currency. Later cart edits and price changes leave those lines intact. The order total is the sum of quantity × captured unit price over its lines. The spike models merchandise value only.
- **PAY-01 (Payment capture).** Payment is captured at or after placement.
- **SHIP-01.** Dispatch requires a captured payment. Each shipment contains positive integer quantities and lists each SKU at most once. For each order line, the sum dispatched across all shipments must be at most the quantity ordered. An order is fully dispatched when every line reaches its ordered quantity. Each shipment's delivery time must be at or after its own dispatch time.
