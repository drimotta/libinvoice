// SPDX-License-Identifier: GPL-3.0-only

package invoice

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func example(t *testing.T) Params {
	t.Helper()
	data, err := os.ReadFile("testdata/invoice.json")
	if err != nil {
		t.Fatal(err)
	}
	var p Params
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func render(t *testing.T, p Params, opts ...Option) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := Render(&buf, p, opts...); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// text extracts the PDF's text with pdftotext, or skips the test.
func text(t *testing.T, pdf []byte) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext (poppler) not installed")
	}
	path := filepath.Join(t.TempDir(), "invoice.pdf")
	if err := os.WriteFile(path, pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("pdftotext", "-layout", path, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The table in invoice-cli.md, row by row.
func TestCurrencyFormatFollowsTheSpec(t *testing.T) {
	cases := []struct {
		symbol      string
		groupSize   int
		grouper     string
		decimalSize int
		decimalSep  string
		in          int64
		want        string
	}{
		{"JPY", 0, "", 0, "", 12345, "JPY12345"},
		{"BRL", 3, ".", 2, ",", 1234567, "BRL12.345,67"},
		{"USD", 3, ",", 2, ".", 1234567, "USD12,345.67"},
	}
	for _, tc := range cases {
		c := Currency{Symbol: tc.symbol, Grouper: tc.grouper, GroupSize: tc.groupSize,
			DecimalSeparator: tc.decimalSep, DecimalSize: tc.decimalSize}
		if got := c.Format(tc.in); got != tc.want {
			t.Errorf("%+v %d: got %q want %q", c, tc.in, got, tc.want)
		}
	}
}

func TestCurrencyFormat(t *testing.T) {
	cases := []struct {
		c    Currency
		in   int64
		want string
	}{
		{BRL, 1234567, "BRL12.345,67"},
		{USD, 1234567, "USD12,345.67"},
		{USD, 5, "USD0.05"},
		{USD, 123456, "USD1,234.56"},
		{USD, 100000, "USD1,000.00"},
		{USD, -2500, "-USD25.00"},
		{EUR, 99, "EUR0,99"},
		{Currency{Symbol: "X", Grouper: " ", GroupSize: 2, DecimalSize: 0}, 1234567, "X1 23 45 67"},
	}
	for _, tc := range cases {
		if got := tc.c.Format(tc.in); got != tc.want {
			t.Errorf("%+v %d: got %q want %q", tc.c, tc.in, got, tc.want)
		}
	}
}

func TestCurrencyByCode(t *testing.T) {
	for code, want := range map[string]Currency{"BRL": BRL, "usd": USD, "EUR": EUR} {
		got, ok := CurrencyByCode(code)
		if !ok || got != want {
			t.Errorf("%s: got %+v, %v", code, got, ok)
		}
	}
	if _, ok := CurrencyByCode("XYZ"); ok {
		t.Error("unknown code accepted")
	}
}

func TestTotalsApplyPerItemDiscounts(t *testing.T) {
	p := example(t)
	tot := p.Totals()
	if tot.Subtotal != 15000*40+1234567 || tot.Discounts != 34567 || tot.Total != 15000*40+1200000 {
		t.Errorf("got %+v", tot)
	}
	if got := p.Items[1].AmountCents(); got != 1200000 {
		t.Errorf("line amount %d", got)
	}
}

func TestRenderWritesAPDF(t *testing.T) {
	pdf := render(t, example(t))
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("not a PDF: %q", pdf[:min(len(pdf), 16)])
	}
}

func TestTheSameParamsGiveTheSameBytes(t *testing.T) {
	a := render(t, example(t), WithCurrency(BRL), WithLabels(LabelsFor("pt-BR")))
	b := render(t, example(t), WithCurrency(BRL), WithLabels(LabelsFor("pt-BR")))
	if !bytes.Equal(a, b) {
		t.Fatal("two renders of the same params differ")
	}
}

func TestEnglishAndDollarsByDefault(t *testing.T) {
	out := text(t, render(t, example(t)))
	for _, want := range []string{
		"INVOICE", "2026-0042", "November 30, 2026", "December 10, 2026",
		"Bill to", "Example Corp", "Consulting", "USD150.00", "USD6,000.00",
		"Discounts", "-USD345.67", "Total", "USD18,000.00",
		"Banco Exemplo", "EXMPBRSP", "Av. Paulista, 1000", "Location: São Paulo, Brazil", "Rua das Acácias, 10", "Thank you.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestThePayersLanguageAndCurrency(t *testing.T) {
	out := text(t, render(t, example(t), WithCurrency(BRL), WithLabels(LabelsFor("pt-BR"))))
	for _, want := range []string{"FATURA", "30 de novembro de 2026", "Vencimento", "BRL18.000,00", "Agência", "Descontos"} {
		if !strings.Contains(out, want) {
			t.Errorf("pt-BR: missing %q in:\n%s", want, out)
		}
	}
	out = text(t, render(t, example(t), WithLabels(LabelsFor("es-LA"))))
	for _, want := range []string{"FACTURA", "10 de diciembre de 2026", "Vencimiento"} {
		if !strings.Contains(out, want) {
			t.Errorf("es-LA: missing %q in:\n%s", want, out)
		}
	}
}

func TestLabelsFallBackToEnglish(t *testing.T) {
	if LabelsFor("fr-FR").Invoice != "INVOICE" || LabelsFor("pt-br").Invoice != "FATURA" {
		t.Error("bad fallback or case")
	}
	if got := Languages(); strings.Join(got, ",") != "en-US,es-LA,pt-BR" {
		t.Errorf("languages %v", got)
	}
}

func TestWithoutDiscountsThereIsNoDiscountLine(t *testing.T) {
	p := example(t)
	p.Items[1].DiscountCents = 0
	out := text(t, render(t, p))
	if strings.Contains(out, "Discounts") {
		t.Errorf("discount line without discounts:\n%s", out)
	}
}

func TestEveryProblemIsReportedWithItsField(t *testing.T) {
	p := example(t)
	p.Number = " "
	p.DueOn = "10/12/2026"
	p.IssuedOn = ""
	p.Items[0].Quantity = 0
	p.Items[1].UnitPriceCents = -1
	p.Items[1].DiscountCents = 99999999
	p.Payer.Name = ""
	p.Issuer.Name = ""
	p.Issuer.LogoSVG = "logo.png"
	err := Render(&bytes.Buffer{}, p)
	var v *ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("not a ValidationError: %v", err)
	}
	var fields []string
	for _, f := range v.Problems {
		fields = append(fields, f.Field)
	}
	want := []string{
		"number", "issued_on", "due_on", "issuer.name", "issuer.logo_svg", "payer.name",
		"items[0].quantity", "items[1].unit_price_cents", "items[1].discount_cents",
	}
	if strings.Join(fields, " ") != strings.Join(want, " ") {
		t.Errorf("got %v\nwant %v", fields, want)
	}
	if !strings.Contains(err.Error(), "due_on: must be YYYY-MM-DD") {
		t.Errorf("message: %v", err)
	}
}

func TestNoItemsIsAProblem(t *testing.T) {
	p := example(t)
	p.Items = nil
	var v *ValidationError
	if err := Render(&bytes.Buffer{}, p); !errors.As(err, &v) || v.Problems[0].Field != "items" {
		t.Fatalf("got %v", err)
	}
}

func TestDueBeforeIssueIsAProblem(t *testing.T) {
	p := example(t)
	p.DueOn = "2026-11-01"
	var v *ValidationError
	if err := Render(&bytes.Buffer{}, p); !errors.As(err, &v) || v.Problems[0].Field != "due_on" {
		t.Fatalf("got %v", err)
	}
}

func TestBankingIsOptionalAndOnlyFilledFieldsShow(t *testing.T) {
	p := example(t)
	p.Issuer.Banking = Banking{Routing: "026009593"}
	out := text(t, render(t, p))
	if !strings.Contains(out, "Routing: 026009593") || strings.Contains(out, "SWIFT") {
		t.Errorf("banking:\n%s", out)
	}
	p.Issuer.Banking = Banking{}
	p.Issuer.LogoSVG = ""
	render(t, p)
}
