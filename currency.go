// SPDX-License-Identifier: GPL-3.0-only

package invoice

import (
	"strconv"
	"strings"
)

// Currency says how amounts in cents are written.
type Currency struct {
	// Symbol is written before the amount, spacing included ("R$ ", "$").
	Symbol           string `json:"symbol"`
	Grouper          string `json:"grouper"`
	GroupSize        int    `json:"group_size"`
	DecimalSeparator string `json:"decimal_separator"`
	DecimalSize      int    `json:"decimal_size"`
}

var (
	USD = Currency{Symbol: "$", Grouper: ",", GroupSize: 3, DecimalSeparator: ".", DecimalSize: 2}
	BRL = Currency{Symbol: "R$ ", Grouper: ".", GroupSize: 3, DecimalSeparator: ",", DecimalSize: 2}
	EUR = Currency{Symbol: "€", Grouper: ".", GroupSize: 3, DecimalSeparator: ",", DecimalSize: 2}
)

var byCode = map[string]Currency{"USD": USD, "BRL": BRL, "EUR": EUR}

// CurrencyByCode returns a known currency by its ISO 4217 code.
func CurrencyByCode(code string) (Currency, bool) {
	c, ok := byCode[strings.ToUpper(code)]
	return c, ok
}

// Format writes an amount in cents, with the minus sign before the symbol.
func (c Currency) Format(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	digits := strconv.FormatInt(cents, 10)
	if pad := c.DecimalSize + 1 - len(digits); pad > 0 {
		digits = strings.Repeat("0", pad) + digits
	}
	whole, fraction := digits[:len(digits)-c.DecimalSize], digits[len(digits)-c.DecimalSize:]
	if c.GroupSize > 0 {
		var groups []string
		for len(whole) > c.GroupSize {
			groups = append([]string{whole[len(whole)-c.GroupSize:]}, groups...)
			whole = whole[:len(whole)-c.GroupSize]
		}
		whole = strings.Join(append([]string{whole}, groups...), c.Grouper)
	}
	if fraction != "" {
		whole += c.DecimalSeparator + fraction
	}
	return sign + c.Symbol + whole
}
