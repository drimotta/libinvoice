// SPDX-License-Identifier: GPL-3.0-only

// Package invoice renders invoice PDFs. It reads no files and no
// environment: the caller passes everything, and the same params always
// give the same PDF bytes.
package invoice

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Params are the contents of one invoice.
type Params struct {
	// Number identifies the invoice, as the issuer numbers them.
	Number string `json:"number"`
	// IssuedOn and DueOn are dates, YYYY-MM-DD.
	IssuedOn string `json:"issued_on"`
	DueOn    string `json:"due_on"`
	Issuer   Issuer `json:"issuer"`
	Payer    Party  `json:"payer"`
	Items    []Item `json:"items"`
	// Notes are printed at the end, one paragraph per line.
	Notes string `json:"notes,omitempty"`
}

// Party is who pays the invoice.
type Party struct {
	Name string `json:"name"`
	// Document is the tax id, as it should be printed.
	Document string   `json:"document,omitempty"`
	Address  []string `json:"address,omitempty"`
}

// Issuer is who is paid, with where to pay.
type Issuer struct {
	Party
	// LogoSVG is an SVG document, already sanitized by the caller.
	LogoSVG string  `json:"logo_svg,omitempty"`
	Banking Banking `json:"banking"`
}

// Banking holds where the payer sends the money. Only the fields that are
// set are printed.
type Banking struct {
	Holder string `json:"holder,omitempty"`
	// Location is where the account holder is, as banks ask for it.
	Location    string `json:"location,omitempty"`
	Bank        string `json:"bank,omitempty"`
	BankAddress string `json:"bank_address,omitempty"`
	SWIFT       string `json:"swift,omitempty"`
	IBAN        string `json:"iban,omitempty"`
	Routing     string `json:"routing,omitempty"`
	Branch      string `json:"branch,omitempty"`
	Account     string `json:"account,omitempty"`
}

// Item is one line of the invoice.
type Item struct {
	Description    string `json:"description"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	Quantity       int64  `json:"quantity"`
	// DiscountCents is taken off this line's amount.
	DiscountCents int64 `json:"discount_cents,omitempty"`
}

// GrossCents is the price times the quantity.
func (it Item) GrossCents() int64 { return it.UnitPriceCents * it.Quantity }

// AmountCents is what the line costs after its discount.
func (it Item) AmountCents() int64 { return it.GrossCents() - it.DiscountCents }

// Totals are the sums of the lines.
type Totals struct {
	Subtotal, Discounts, Total int64
}

// Totals adds the lines up.
func (p Params) Totals() Totals {
	var t Totals
	for _, it := range p.Items {
		t.Subtotal += it.GrossCents()
		t.Discounts += it.DiscountCents
	}
	t.Total = t.Subtotal - t.Discounts
	return t
}

// FieldError is one problem with the params.
type FieldError struct {
	// Field is the JSON path, as in "items[1].quantity".
	Field   string
	Message string
}

// ValidationError lists every problem found in the params, in field order.
type ValidationError struct {
	Problems []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		parts[i] = p.Field + ": " + p.Message
	}
	return "invalid invoice: " + strings.Join(parts, "; ")
}

// Validate returns a *ValidationError with every problem, or nil.
func (p Params) Validate() error {
	var v ValidationError
	bad := func(field, format string, args ...any) {
		v.Problems = append(v.Problems, FieldError{field, fmt.Sprintf(format, args...)})
	}
	required := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			bad(field, "is required")
		}
	}
	date := func(field, value string) (time.Time, bool) {
		t, err := time.Parse(time.DateOnly, value)
		if err != nil {
			bad(field, "must be YYYY-MM-DD, got %q", value)
		}
		return t, err == nil
	}

	required("number", p.Number)
	issued, issuedOK := date("issued_on", p.IssuedOn)
	if due, ok := date("due_on", p.DueOn); ok && issuedOK && due.Before(issued) {
		bad("due_on", "is before issued_on")
	}
	required("issuer.name", p.Issuer.Name)
	if p.Issuer.LogoSVG != "" && !strings.Contains(p.Issuer.LogoSVG, "<svg") {
		bad("issuer.logo_svg", "must be an SVG document")
	}
	required("payer.name", p.Payer.Name)
	if len(p.Items) == 0 {
		bad("items", "at least one is required")
	}
	for i, it := range p.Items {
		f := "items[" + strconv.Itoa(i) + "]"
		required(f+".description", it.Description)
		if it.UnitPriceCents < 0 {
			bad(f+".unit_price_cents", "cannot be negative, got %d", it.UnitPriceCents)
		}
		if it.Quantity <= 0 {
			bad(f+".quantity", "must be positive, got %d", it.Quantity)
		}
		if it.DiscountCents < 0 || it.DiscountCents > max(it.GrossCents(), 0) {
			bad(f+".discount_cents", "must be between 0 and the line's amount, got %d", it.DiscountCents)
		}
	}
	if len(v.Problems) > 0 {
		return &v
	}
	return nil
}
