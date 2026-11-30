# libinvoice

Renders invoice PDFs in Go, on [gpdf](https://github.com/gpdf-dev/gpdf). The
same params always give the same PDF bytes. The package reads no files and no
environment; [invoice-cli](../invoice-cli) is the command line around it.

```go
import invoice "software.drimotta.dev/libinvoice"

err := invoice.Render(w, params,
	invoice.WithCurrency(invoice.BRL),
	invoice.WithLabels(invoice.LabelsFor("pt-BR")))

var v *invoice.ValidationError
if errors.As(err, &v) {
	for _, p := range v.Problems { fmt.Println(p.Field, p.Message) }
}
```

- `Params` holds the number, the issue and due dates (`YYYY-MM-DD`), the
  issuer (name, document, address lines, an SVG logo the caller has already
  sanitized, and banking fields: holder, location, bank, bank address,
  SWIFT, IBAN, routing, branch and account, each printed only when set), the payer, the items and optional notes.
  `testdata/invoice.json` shows the JSON form.
- Each item has its own `discount_cents`. When any item has a discount, the
  table gets a discount column and the totals show the subtotal, the
  discounts and the total.
- `Currency` writes cents with its symbol, grouping and decimals
  (`BRL.Format(1234567)` is `BRL12.345,67`, as in invoice-cli.md). `USD`, `BRL` and `EUR` are
  built in, and `CurrencyByCode` looks them up. USD is the default.
- `LabelsFor` gives the words and date format for `en-US` (the default),
  `pt-BR` or `es-LA`, so the PDF follows the payer's language.
- `Render` checks everything first, and returns a `*ValidationError` that
  lists every problem by its JSON field.

Text is set in Liberation Sans, which is embedded in the package (SIL OFL
1.1, see `fonts/OFL.txt`), so accented text looks the same in every viewer.

## Tests

```bash
make test   # go vet, gofmt and go test
```

The text checks read the PDF with `pdftotext` (poppler: `brew install
poppler`, `apt install poppler-utils`) and skip themselves when it is
missing.

## License

GPL-3.0-only. See `LICENSE`. The embedded fonts are under the SIL Open Font
License 1.1.
