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
	amount := total.String()
	if digits := currencyPrecision[currency]; digits > 0 {
		if padding := digits + 1 - len(amount); padding > 0 {
			amount = strings.Repeat("0", padding) + amount
		}
		index := len(amount) - digits
		amount = amount[:index] + "." + amount[index:]
	}
	return Money{Amount: amount, Currency: currency}, nil
}

func (o Order) Total() (Money, error) {
	charges := make([]Charge, 0, len(o.Lines))
	for _, line := range o.Lines {
		charges = append(charges, Charge{Quantity: line.Quantity, Price: line.UnitPrice})
	}
	return Total(charges)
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
