package shop

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

const ShopCurrency = "INR"

//go:embed iso4217.xml
var currencyTable []byte

var currencyPrecision = parseCurrencyTable()
var decimalAmount = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type Charge struct {
	Quantity int
	Price    Money
}

func parseCurrencyTable() map[string]int {
	var list struct {
		Entries []struct {
			Code      string `xml:"Ccy"`
			MinorUnit string `xml:"CcyMnrUnts"`
		} `xml:"CcyTbl>CcyNtry"`
	}
	if err := xml.Unmarshal(currencyTable, &list); err != nil {
		panic(err)
	}
	precision := make(map[string]int)
	for _, entry := range list.Entries {
		if digits, err := strconv.Atoi(entry.MinorUnit); err == nil && entry.Code != "" {
			precision[entry.Code] = digits
		}
	}
	return precision
}

func (m Money) minorUnits() (*big.Int, error) {
	digits, ok := currencyPrecision[m.Currency]
	if !ok {
		return nil, fmt.Errorf("MONEY-01: currency %q has no assigned numeric minor unit", m.Currency)
	}
	if !decimalAmount.MatchString(m.Amount) {
		return nil, fmt.Errorf("MONEY-01: invalid decimal amount %q", m.Amount)
	}
	whole, fraction, _ := strings.Cut(m.Amount, ".")
	if len(fraction) > digits {
		return nil, fmt.Errorf("MONEY-01: amount exceeds %s precision", m.Currency)
	}
	value, _ := new(big.Int).SetString(whole+fraction+strings.Repeat("0", digits-len(fraction)), 10)
	return value, nil
}

func (m Money) Validate() error {
	_, err := m.minorUnits()
	return err
}

func (m Money) Equal(other Money) bool {
	left, leftErr := m.minorUnits()
	right, rightErr := other.minorUnits()
	return leftErr == nil && rightErr == nil && m.Currency == other.Currency && left.Cmp(right) == 0
}

func Total(charges []Charge) (Money, error) {
	currency := ShopCurrency
	if len(charges) > 0 {
		currency = charges[0].Price.Currency
	}
	total := new(big.Int)
	for _, charge := range charges {
		if charge.Quantity <= 0 {
			return Money{}, fmt.Errorf("quantity must be positive")
		}
		if charge.Price.Currency != currency {
			return Money{}, fmt.Errorf("MONEY-01: mixed currencies")
		}
		value, err := charge.Price.minorUnits()
		if err != nil {
			return Money{}, err
		}
		total.Add(total, value.Mul(value, big.NewInt(int64(charge.Quantity))))
	}
	return fromMinorUnits(total, currency), nil
}

func fromMinorUnits(value *big.Int, currency string) Money {
	amount := value.String()
	if digits := currencyPrecision[currency]; digits > 0 {
		if padding := digits + 1 - len(amount); padding > 0 {
			amount = strings.Repeat("0", padding) + amount
		}
		index := len(amount) - digits
		amount = amount[:index] + "." + amount[index:]
	}
	return Money{Amount: amount, Currency: currency}
}

// minorUnitsIn rejects a value in any currency other than the one given.
func (m Money) minorUnitsIn(currency string) (*big.Int, error) {
	if m.Currency != currency {
		return nil, fmt.Errorf("MONEY-01: mixed currencies %q and %q", m.Currency, currency)
	}
	return m.minorUnits()
}

// portion returns value × part ÷ whole, rounded half up to the minor unit.
func portion(value *big.Int, part, whole int) *big.Int {
	doubled := new(big.Int).Mul(value, big.NewInt(int64(2*part)))
	doubled.Add(doubled, big.NewInt(int64(whole)))
	return doubled.Quo(doubled, big.NewInt(int64(2*whole)))
}

// lineValue holds an order line's value before discounts, after its product
// discount, and after both discounts.
type lineValue struct {
	gross, afterProduct, net *big.Int
}

func (o Order) currency() string {
	if len(o.Lines) == 0 {
		return o.ShippingCharge.Currency
	}
	return o.Lines[0].UnitPrice.Currency
}

func (o Order) lineValues() ([]lineValue, error) {
	currency := o.currency()
	values := make([]lineValue, 0, len(o.Lines))
	for _, line := range o.Lines {
		if line.Quantity <= 0 {
			return nil, fmt.Errorf("ORD-01: quantity must be positive")
		}
		price, err := line.UnitPrice.minorUnitsIn(currency)
		if err != nil {
			return nil, err
		}
		product, err := line.ProductDiscount.minorUnitsIn(currency)
		if err != nil {
			return nil, err
		}
		coupon, err := line.CouponDiscount.minorUnitsIn(currency)
		if err != nil {
			return nil, err
		}
		value := lineValue{gross: price.Mul(price, big.NewInt(int64(line.Quantity)))}
		value.afterProduct = new(big.Int).Sub(value.gross, product)
		value.net = new(big.Int).Sub(value.afterProduct, coupon)
		if value.net.Sign() < 0 {
			return nil, fmt.Errorf("PROMO-02: discounts exceed the value of %s", line.ProductID)
		}
		values = append(values, value)
	}
	return values, nil
}

// Total applies ORD-05.
func (o Order) Total() (Money, error) {
	values, err := o.lineValues()
	if err != nil {
		return Money{}, err
	}
	total, err := o.ShippingCharge.minorUnitsIn(o.currency())
	if err != nil {
		return Money{}, err
	}
	for _, value := range values {
		total.Add(total, value.net)
	}
	return fromMinorUnits(total, o.currency()), nil
}

func (c Cart) Quote(prices map[string]Money) (Money, error) {
	charges := make([]Charge, 0, len(c.Lines))
	for _, line := range c.Lines {
		price, ok := prices[line.ProductID]
		if !ok {
			return Money{}, fmt.Errorf("CART-01: no current price for %s", line.ProductID)
		}
		charges = append(charges, Charge{Quantity: line.Quantity, Price: price})
	}
	return Total(charges)
}
