// SPDX-License-Identifier: GPL-3.0-only

package invoice

import (
	"fmt"
	"strconv"
	"strings"
)

// Currency says how amounts in cents are written, as in invoice-cli.md:
// the symbol, then the amount with its groups and decimals ("BRL12.345,67").
type Currency struct {
	// Symbol is written right before the amount, as it is ("BRL", "USD").
	Symbol           string `json:"symbol"`
	Grouper          string `json:"grouper"`
	GroupSize        int    `json:"group_size"`
	DecimalSeparator string `json:"decimal_separator"`
	DecimalSize      int    `json:"decimal_size"`
}

var (
	USD = Currency{Symbol: "USD", Grouper: ",", GroupSize: 3, DecimalSeparator: ".", DecimalSize: 2}
	BRL = Currency{Symbol: "BRL", Grouper: ".", GroupSize: 3, DecimalSeparator: ",", DecimalSize: 2}
	EUR = Currency{Symbol: "EUR", Grouper: ".", GroupSize: 3, DecimalSeparator: ",", DecimalSize: 2}
)

var byCode = map[string]Currency{"USD": USD, "BRL": BRL, "EUR": EUR}

// CurrencyByCode returns a known currency by its ISO 4217 code.
func CurrencyByCode(code string) (Currency, bool) {
	c, ok := byCode[strings.ToUpper(code)]
	return c, ok
}

// Format writes an amount in cents with the algorithm of invoice-cli.md:
// the digits reversed, the decimal separator after DecimalSize of them,
// the grouper after every GroupSize after that, then reversed back and
// written after the symbol. Amounts under one unit get leading zeros
// ("USD0.05"), and a negative amount has its minus sign before the symbol.
func (c Currency) Format(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	digits := []rune(strconv.FormatInt(cents, 10))
	for len(digits) <= c.DecimalSize {
		digits = append([]rune{'0'}, digits...)
	}
	reversed := reverse(digits)
	var out []rune
	for i, d := range reversed {
		whole := i - c.DecimalSize // position among the whole digits
		switch {
		case c.DecimalSize > 0 && i == c.DecimalSize:
			out = append(out, reverse([]rune(c.DecimalSeparator))...)
		case c.GroupSize > 0 && whole > 0 && whole%c.GroupSize == 0:
			out = append(out, reverse([]rune(c.Grouper))...)
		}
		out = append(out, d)
	}
	return fmt.Sprintf("%s%s%s", sign, c.Symbol, string(reverse(out)))
}

func reverse(r []rune) []rune {
	out := make([]rune, len(r))
	for i, c := range r {
		out[len(r)-1-i] = c
	}
	return out
}
