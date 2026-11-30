// SPDX-License-Identifier: GPL-3.0-only

package invoice

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// Labels are the words of the invoice, in the payer's language.
type Labels struct {
	Invoice, Number, IssuedOn, DueOn, BillTo                         string
	Item, UnitPrice, Quantity, Discount, Amount                      string
	Subtotal, Discounts, Total                                       string
	PaymentDetails, Holder, Location, Bank, BankAddress, SWIFT, IBAN string
	Routing, Branch, Account                                         string
	Notes                                                            string
	// Months are January to December.
	Months [12]string
	// DateLayout writes a date with {day}, {month} and {year}.
	DateLayout string
}

// Date writes t with the language's month names and layout.
func (l Labels) Date(t time.Time) string {
	return strings.NewReplacer(
		"{day}", strconv.Itoa(t.Day()),
		"{month}", l.Months[t.Month()-1],
		"{year}", strconv.Itoa(t.Year()),
	).Replace(l.DateLayout)
}

var labels = map[string]Labels{
	"en-US": {
		Invoice: "INVOICE", Number: "Invoice", IssuedOn: "Issued", DueOn: "Payment due", BillTo: "Bill to",
		Item: "Item", UnitPrice: "Unit price", Quantity: "Qty", Discount: "Discount", Amount: "Amount",
		Subtotal: "Subtotal", Discounts: "Discounts", Total: "Total",
		PaymentDetails: "Payment details", Bank: "Bank", Branch: "Branch", Account: "Account",
		Holder: "Account holder", IBAN: "IBAN", SWIFT: "SWIFT", Notes: "Notes",
		Location: "Location", BankAddress: "Bank address", Routing: "Routing",
		Months: [12]string{"January", "February", "March", "April", "May", "June", "July",
			"August", "September", "October", "November", "December"},
		DateLayout: "{month} {day}, {year}",
	},
	"pt-BR": {
		Invoice: "FATURA", Number: "Fatura", IssuedOn: "Emissão", DueOn: "Vencimento", BillTo: "Cobrar de",
		Item: "Item", UnitPrice: "Preço unitário", Quantity: "Qtd.", Discount: "Desconto", Amount: "Valor",
		Subtotal: "Subtotal", Discounts: "Descontos", Total: "Total",
		PaymentDetails: "Dados para pagamento", Bank: "Banco", Branch: "Agência", Account: "Conta",
		Holder: "Titular", IBAN: "IBAN", SWIFT: "SWIFT", Notes: "Observações",
		Location: "Localização", BankAddress: "Endereço do banco", Routing: "Routing (ABA)",
		Months: [12]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho",
			"agosto", "setembro", "outubro", "novembro", "dezembro"},
		DateLayout: "{day} de {month} de {year}",
	},
	"es-LA": {
		Invoice: "FACTURA", Number: "Factura", IssuedOn: "Emisión", DueOn: "Vencimiento", BillTo: "Facturar a",
		Item: "Concepto", UnitPrice: "Precio unitario", Quantity: "Cant.", Discount: "Descuento", Amount: "Importe",
		Subtotal: "Subtotal", Discounts: "Descuentos", Total: "Total",
		PaymentDetails: "Datos de pago", Bank: "Banco", Branch: "Sucursal", Account: "Cuenta",
		Holder: "Titular", IBAN: "IBAN", SWIFT: "SWIFT", Notes: "Notas",
		Location: "Ubicación", BankAddress: "Dirección del banco", Routing: "Routing (ABA)",
		Months: [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio",
			"agosto", "septiembre", "octubre", "noviembre", "diciembre"},
		DateLayout: "{day} de {month} de {year}",
	},
}

// LabelsFor returns the labels of a language tag such as "pt-BR", ignoring
// case; unknown languages get English.
func LabelsFor(language string) Labels {
	for tag, l := range labels {
		if strings.EqualFold(tag, language) {
			return l
		}
	}
	return labels["en-US"]
}

// Languages lists the language tags with built-in labels, sorted.
func Languages() []string {
	tags := make([]string, 0, len(labels))
	for tag := range labels {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	return tags
}
