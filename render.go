// SPDX-License-Identifier: GPL-3.0-only

package invoice

import (
	_ "embed"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/pdf"
	"github.com/gpdf-dev/gpdf/template"
)

// Liberation Sans (SIL OFL 1.1, see fonts/OFL.txt) is embedded so accented
// text renders the same everywhere: the PDF base fonts cannot be relied on
// outside ASCII.
var (
	//go:embed fonts/LiberationSans-Regular.ttf
	regular []byte
	//go:embed fonts/LiberationSans-Bold.ttf
	bold []byte
)

const family = "LiberationSans"

// Option changes how the invoice is written.
type Option func(*settings)

type settings struct {
	currency Currency
	labels   Labels
}

// WithCurrency writes amounts in c. The default is USD.
func WithCurrency(c Currency) Option { return func(s *settings) { s.currency = c } }

// WithLabels writes the invoice with l, usually LabelsFor(payer's language).
// The default is English.
func WithLabels(l Labels) Option { return func(s *settings) { s.labels = l } }

// Render validates p and writes the invoice PDF to w. Invalid params give a
// *ValidationError and write nothing.
func Render(w io.Writer, p Params, opts ...Option) error {
	if err := p.Validate(); err != nil {
		return err
	}
	s := settings{currency: USD, labels: LabelsFor("en-US")}
	for _, o := range opts {
		o(&s)
	}
	doc := template.New(
		template.WithPageSize(document.A4),
		template.WithMargins(document.UniformEdges(document.Mm(20))),
		template.WithFont(family, regular),
		template.WithFont(family+"-Bold", bold),
		template.WithDefaultFont(family, 10),
		template.WithMetadata(document.DocumentMetadata{
			Title:  s.labels.Number + " " + p.Number,
			Author: p.Issuer.Name,
		}),
	)
	r := renderer{p: p, s: s, page: doc.AddPage()}
	r.header()
	r.payer()
	r.items()
	r.issuer()
	r.notes()
	return doc.Render(w)
}

type renderer struct {
	p    Params
	s    settings
	page *template.PageBuilder
}

func (r renderer) date(value string) string {
	t, _ := time.Parse(time.DateOnly, value) // validated
	return r.s.labels.Date(t)
}

func (r renderer) money(cents int64) string { return r.s.currency.Format(cents) }

// lines writes one text per line, so multiline text keeps its breaks.
func lines(c *template.ColBuilder, text []string, opts ...template.TextOption) {
	for _, l := range text {
		c.Text(l, opts...)
	}
}

func (r renderer) spacer(mm float64) {
	r.page.AutoRow(func(row *template.RowBuilder) {
		row.Col(12, func(c *template.ColBuilder) { c.Spacer(document.Mm(mm)) })
	})
}

func (r renderer) header() {
	l := r.s.labels
	r.page.AutoRow(func(row *template.RowBuilder) {
		row.Col(6, func(c *template.ColBuilder) {
			c.Text(l.Invoice, template.FontSize(24), template.Bold())
			c.Text(l.Number + " #" + r.p.Number)
			c.Text(l.IssuedOn + " " + r.date(r.p.IssuedOn))
			c.Text(l.DueOn+" "+r.date(r.p.DueOn), template.Bold())
		})
		row.Col(6, func(c *template.ColBuilder) {
			if r.p.Issuer.LogoSVG != "" {
				c.Image([]byte(r.p.Issuer.LogoSVG), template.FitWidth(document.Pct(100)))
			}
		})
	})
	r.spacer(8)
}

func party(c *template.ColBuilder, p Party) {
	c.Text(p.Name, template.Bold())
	if p.Document != "" {
		c.Text(p.Document)
	}
	lines(c, p.Address)
}

func (r renderer) payer() {
	r.page.AutoRow(func(row *template.RowBuilder) {
		row.Col(12, func(c *template.ColBuilder) {
			c.Text(r.s.labels.BillTo, template.Bold())
			party(c, r.p.Payer)
		})
	})
	r.spacer(8)
}

func (r renderer) items() {
	l := r.s.labels
	discounts := r.p.Totals().Discounts > 0
	header := []string{l.Item, l.UnitPrice, l.Quantity}
	widths := []float64{46, 20, 10}
	if discounts {
		header = append(header, l.Discount)
		widths = []float64{38, 18, 8, 16}
	}
	header = append(header, l.Amount)
	widths = append(widths, 100-sum(widths))

	var rows [][]string
	var t Totals // added up while writing the lines
	for _, it := range r.p.Items {
		row := []string{it.Description, r.money(it.UnitPriceCents), strconv.FormatInt(it.Quantity, 10)}
		if discounts {
			discount := ""
			if it.DiscountCents > 0 {
				discount = r.money(-it.DiscountCents)
			}
			row = append(row, discount)
		}
		rows = append(rows, append(row, r.money(it.AmountCents())))
		t.Subtotal += it.GrossCents()
		t.Discounts += it.DiscountCents
	}
	t.Total = t.Subtotal - t.Discounts
	blank := make([]string, len(header)-2)
	total := func(label string, cents int64) []string {
		return append(append([]string{label}, blank...), r.money(cents))
	}
	if discounts {
		rows = append(rows, total(l.Subtotal, t.Subtotal), total(l.Discounts, -t.Discounts))
	}
	rows = append(rows, total(l.Total, t.Total))

	aligns := []document.TextAlign{document.AlignLeft}
	for range header[1:] {
		aligns = append(aligns, document.AlignRight)
	}
	r.page.AutoRow(func(row *template.RowBuilder) {
		row.Col(12, func(c *template.ColBuilder) {
			c.Table(header, rows,
				template.ColumnWidths(widths...),
				template.ColumnAlign(aligns...),
				template.TableHeaderStyle(template.Bold(), template.TextColor(pdf.White), template.BgColor(pdf.Gray(0.2))),
			)
		})
	})
	r.spacer(10)
}

func sum(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}

func (r renderer) issuer() {
	l, b := r.s.labels, r.p.Issuer.Banking
	var banking []string
	for _, f := range []struct{ label, value string }{
		{l.Holder, b.Holder}, {l.Location, b.Location}, {l.Bank, b.Bank}, {l.BankAddress, b.BankAddress},
		{l.SWIFT, b.SWIFT}, {l.IBAN, b.IBAN}, {l.Routing, b.Routing}, {l.Branch, b.Branch},
		{l.Account, b.Account},
	} {
		if f.value != "" {
			banking = append(banking, f.label+": "+f.value)
		}
	}
	r.page.AutoRow(func(row *template.RowBuilder) {
		row.Col(6, func(c *template.ColBuilder) { party(c, r.p.Issuer.Party) })
		row.Col(6, func(c *template.ColBuilder) {
			if len(banking) > 0 {
				c.Text(l.PaymentDetails, template.Bold())
				lines(c, banking)
			}
		})
	})
}

func (r renderer) notes() {
	if strings.TrimSpace(r.p.Notes) == "" {
		return
	}
	r.spacer(8)
	r.page.AutoRow(func(row *template.RowBuilder) {
		row.Col(12, func(c *template.ColBuilder) {
			c.Text(r.s.labels.Notes, template.Bold())
			lines(c, strings.Split(strings.ReplaceAll(r.p.Notes, "\r\n", "\n"), "\n"))
		})
	})
}
