package shop

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"
)

// categoryTree applies CAT-02. Paths run from a category up to its top-level ancestor.
type categoryTree struct {
	paths       map[string][]string
	hasChildren map[string]bool
}

func (data Dataset) validateCategories(categories map[string]Category) (categoryTree, error) {
	tree := categoryTree{paths: make(map[string][]string), hasChildren: make(map[string]bool)}
	policies, err := index(data.ReturnPolicies, func(row ReturnPolicy) string { return row.ID })
	if err != nil {
		return tree, fmt.Errorf("RET-01: return policies: %w", err)
	}
	for _, policy := range data.ReturnPolicies {
		if strings.TrimSpace(policy.Name) == "" || policy.WindowDays < 0 {
			return tree, fmt.Errorf("RET-01: invalid return policy %s", policy.ID)
		}
	}
	for _, category := range data.Categories {
		if _, ok := policies[category.ReturnPolicyID]; category.ReturnPolicyID != "" && !ok {
			return tree, fmt.Errorf("CAT-02: unknown return policy for %s", category.ID)
		}
		if category.ParentID == "" && category.ReturnPolicyID == "" {
			return tree, fmt.Errorf("CAT-02: top-level category %s has no return policy", category.ID)
		}
		var path []string
		for id := category.ID; id != ""; id = categories[id].ParentID {
			if _, ok := categories[id]; !ok {
				return tree, fmt.Errorf("CAT-02: missing parent %s", id)
			}
			if slices.Contains(path, id) {
				return tree, fmt.Errorf("CAT-02: category cycle at %s", id)
			}
			path = append(path, id)
		}
		tree.paths[category.ID] = path
		if category.ParentID != "" {
			tree.hasChildren[category.ParentID] = true
		}
	}
	return tree, nil
}

type offers struct {
	tree       categoryTree
	promotions []Promotion // ascending ID, so the first of equal savings wins
	coupons    map[string]Coupon
}

func validTerms(percent *int, amount *Money, starts, ends time.Time) bool {
	if (percent == nil) == (amount == nil) || starts.IsZero() || !starts.Before(ends) {
		return false
	}
	if percent != nil {
		return *percent >= 1 && *percent <= 100
	}
	value, err := amount.minorUnits()
	return err == nil && value.Sign() > 0
}

func inPeriod(at, starts, ends time.Time) bool {
	return !at.Before(starts) && at.Before(ends)
}

func (data Dataset) validateOffers(tree categoryTree, products map[string]Product, brands map[string]Brand) (offers, error) {
	result := offers{tree: tree, promotions: slices.Clone(data.Promotions)}
	if _, err := index(data.Promotions, func(row Promotion) string { return row.ID }); err != nil {
		return result, fmt.Errorf("PROMO-02: promotions: %w", err)
	}
	slices.SortFunc(result.promotions, func(a, b Promotion) int { return strings.Compare(a.ID, b.ID) })
	for _, promotion := range data.Promotions {
		var known bool
		switch promotion.TargetType {
		case TargetProduct:
			_, known = products[promotion.TargetID]
		case TargetCategory:
			_, known = tree.paths[promotion.TargetID]
		case TargetBrand:
			_, known = brands[promotion.TargetID]
		}
		if !known || !validTerms(promotion.PercentOff, promotion.AmountOff, promotion.StartsAt, promotion.EndsAt) {
			return result, fmt.Errorf("PROMO-02: invalid promotion %s", promotion.ID)
		}
	}
	var err error
	if result.coupons, err = index(data.Coupons, func(row Coupon) string { return row.Code }); err != nil {
		return result, fmt.Errorf("PROMO-01: coupons: %w", err)
	}
	for _, coupon := range data.Coupons {
		valid := validTerms(coupon.PercentOff, coupon.AmountOff, coupon.StartsAt, coupon.EndsAt) &&
			coupon.MinimumSpend.Validate() == nil &&
			(coupon.UsageLimit == nil || *coupon.UsageLimit > 0) &&
			(coupon.PerCustomerLimit == nil || *coupon.PerCustomerLimit > 0)
		for _, id := range coupon.CategoryIDs {
			_, ok := tree.paths[id]
			valid = valid && ok
		}
		for _, id := range coupon.BrandIDs {
			_, ok := brands[id]
			valid = valid && ok
		}
		for _, tier := range coupon.Tiers {
			valid = valid && (tier == Silver || tier == Gold || tier == Platinum)
		}
		if !valid {
			return result, fmt.Errorf("PROMO-01: invalid coupon %s", coupon.Code)
		}
	}
	return result, nil
}

// bestPromotion applies PROMO-02 to one line.
func (o offers) bestPromotion(product Product, line OrderLine, gross *big.Int, at time.Time) (string, *big.Int, error) {
	bestID, best := "", new(big.Int)
	for _, promotion := range o.promotions {
		matches := promotion.TargetType == TargetProduct && promotion.TargetID == product.ID ||
			promotion.TargetType == TargetBrand && promotion.TargetID == product.BrandID ||
			promotion.TargetType == TargetCategory && slices.Contains(o.tree.paths[product.CategoryID], promotion.TargetID)
		if !matches || !inPeriod(at, promotion.StartsAt, promotion.EndsAt) {
			continue
		}
		var saving *big.Int
		if promotion.PercentOff != nil {
			saving = portion(gross, *promotion.PercentOff, 100)
		} else {
			amount, err := promotion.AmountOff.minorUnitsIn(line.UnitPrice.Currency)
			if err != nil {
				return "", nil, err
			}
			saving = amount.Mul(amount, big.NewInt(int64(line.Quantity)))
			if saving.Cmp(gross) > 0 {
				saving = gross
			}
		}
		if saving.Cmp(best) > 0 {
			bestID, best = promotion.ID, saving
		}
	}
	return bestID, best, nil
}

func (o offers) eligible(coupon Coupon, product Product) bool {
	inCategory := len(coupon.CategoryIDs) == 0
	for _, id := range coupon.CategoryIDs {
		inCategory = inCategory || slices.Contains(o.tree.paths[product.CategoryID], id)
	}
	return inCategory && (len(coupon.BrandIDs) == 0 || slices.Contains(coupon.BrandIDs, product.BrandID))
}

// allocate splits a coupon discount over the values of the eligible lines under PROMO-04.
func allocate(discount *big.Int, values map[string]*big.Int) map[string]*big.Int {
	total := new(big.Int)
	ids := make([]string, 0, len(values))
	for id, value := range values {
		total.Add(total, value)
		ids = append(ids, id)
	}
	shares := make(map[string]*big.Int, len(values))
	left := new(big.Int).Set(discount)
	for _, id := range ids {
		share := new(big.Int)
		if total.Sign() > 0 {
			share.Quo(share.Mul(discount, values[id]), total)
		}
		shares[id] = share
		left.Sub(left, share)
	}
	slices.SortFunc(ids, func(a, b string) int {
		if order := values[b].Cmp(values[a]); order != 0 {
			return order
		}
		return strings.Compare(a, b)
	})
	for i := 0; left.Sign() > 0 && i < len(ids); i++ {
		shares[ids[i]].Add(shares[ids[i]], big.NewInt(1))
		left.Sub(left, big.NewInt(1))
	}
	return shares
}

// validateDiscounts applies PROMO-01, PROMO-02 and PROMO-04 to every placed order.
func (data Dataset) validateDiscounts(history *history, offers offers, products map[string]Product) error {
	uses := make(map[string]int)
	customerUses := make(map[[2]string]int)
	for _, order := range data.Orders {
		values, err := order.lineValues()
		if err != nil {
			return err
		}
		coupon, known := offers.coupons[order.CouponCode]
		if order.CouponCode != "" && !known {
			return fmt.Errorf("PROMO-01: unknown coupon on %s", order.ID)
		}
		eligible := make(map[string]*big.Int)
		spend := new(big.Int)
		for i, line := range order.Lines {
			product := products[line.ProductID]
			promotionID, saving, err := offers.bestPromotion(product, line, values[i].gross, order.PlacedAt)
			if err != nil {
				return err
			}
			given := new(big.Int).Sub(values[i].gross, values[i].afterProduct)
			if line.PromotionID != promotionID || given.Cmp(saving) != 0 {
				return fmt.Errorf("PROMO-02: %s on %s does not use its best promotion", line.ProductID, order.ID)
			}
			if known && offers.eligible(coupon, product) {
				eligible[line.ProductID] = values[i].afterProduct
				spend.Add(spend, values[i].afterProduct)
			}
		}
		var shares map[string]*big.Int
		if known {
			minimum, err := coupon.MinimumSpend.minorUnitsIn(order.currency())
			if err != nil {
				return err
			}
			if len(eligible) == 0 || spend.Cmp(minimum) < 0 || !inPeriod(order.PlacedAt, coupon.StartsAt, coupon.EndsAt) {
				return fmt.Errorf("PROMO-01: %s does not qualify for %s", order.ID, coupon.Code)
			}
			if len(coupon.Tiers) > 0 {
				tier, err := history.loyaltyTier(order.CustomerID, order.PlacedAt)
				if err != nil {
					return err
				}
				if !slices.Contains(coupon.Tiers, tier) {
					return fmt.Errorf("PROMO-01: %s customer cannot use %s", tier, coupon.Code)
				}
			}
			if order.CancelledAt == nil {
				uses[coupon.Code]++
				customerUses[[2]string{coupon.Code, order.CustomerID}]++
			}
			if coupon.UsageLimit != nil && uses[coupon.Code] > *coupon.UsageLimit ||
				coupon.PerCustomerLimit != nil && customerUses[[2]string{coupon.Code, order.CustomerID}] > *coupon.PerCustomerLimit {
				return fmt.Errorf("PROMO-01: usage limit exceeded for %s", coupon.Code)
			}
			discount := new(big.Int)
			if coupon.PercentOff != nil {
				discount = portion(spend, *coupon.PercentOff, 100)
			} else if discount, err = coupon.AmountOff.minorUnitsIn(order.currency()); err != nil {
				return err
			}
			if discount.Cmp(spend) > 0 {
				discount = spend
			}
			shares = allocate(discount, eligible)
		}
		for i, line := range order.Lines {
			want := shares[line.ProductID]
			if want == nil {
				want = new(big.Int)
			}
			if given := new(big.Int).Sub(values[i].afterProduct, values[i].net); given.Cmp(want) != 0 {
				return fmt.Errorf("PROMO-04: wrong coupon share for %s on %s", line.ProductID, order.ID)
			}
		}
	}
	return nil
}
