# GOBL ➡️ Spanish B2B e-invoicing (SPFE)

Spanish B2B e-invoicing (Crea y Crece, SPFE) addon and UBL format for [GOBL](https://github.com/invopop/gobl).

Released under the Apache 2.0 [LICENSE](LICENSE), Copyright 2026 [Invopop S.L.](https://invopop.com).

[![Lint](https://github.com/invopop/gobl.es.spfe/actions/workflows/lint.yaml/badge.svg)](https://github.com/invopop/gobl.es.spfe/actions/workflows/lint.yaml)
[![Test Go](https://github.com/invopop/gobl.es.spfe/actions/workflows/test.yaml/badge.svg)](https://github.com/invopop/gobl.es.spfe/actions/workflows/test.yaml)
[![codecov](https://codecov.io/gh/invopop/gobl.es.spfe/graph/badge.svg)](https://codecov.io/gh/invopop/gobl.es.spfe)
[![Go Reference](https://pkg.go.dev/badge/github.com/invopop/gobl.es.spfe.svg)](https://pkg.go.dev/github.com/invopop/gobl.es.spfe)
![Latest Tag](https://img.shields.io/github/v/tag/invopop/gobl.es.spfe)

Spain makes electronic invoices mandatory between companies and professionals
(Ley 18/2022, "Crea y Crece"). The tax agency (AEAT) runs the public solution,
the SPFE, which takes UBL 2.5 invoices based on EN 16931-1:2026 with Spanish
terms and rules. This module writes and reads those invoices. Sending them to the
AEAT is not part of it.

## Layout

- `addon/` — the GOBL addon (`es-spfe-v1`): extensions, normalizers, scenarios,
  and validation rules of Orden HAC/1028/2026, Annex I, on top of
  `eu-en16931-v2017`.
- `ubl/` — the SPFE UBL format (`ubl+es-spfe-v1`), built on the base import and
  export of [gobl.ubl](https://github.com/invopop/gobl.ubl).
- the module root is reserved for other SPFE tooling built on top of them.

## Usage

Add a blank import of the **addon** so it registers itself, then use GOBL as
normal:

```go
import (
	"github.com/invopop/gobl"
	_ "github.com/invopop/gobl.es.spfe/addon"
)
```

Declare `es-spfe-v1` on a document and `Calculate` + `Validate` will run the SPFE
normalization and rules. The rules require some data that GOBL leaves optional, such
as the NIF of the customer, the province in the `region` of an address, and the
reason of a discount or charge. The normalization sets `tax.rounding` to `currency`
and adds the NIF of each party as its legal identity. See the [examples](examples/).

To convert to and from UBL, import the `ubl` package, which registers the format
and the addon:

```go
import (
	spfe "github.com/invopop/gobl.es.spfe/ubl"
	"github.com/invopop/gobl/convert"
)

out, err := convert.Export(env, spfe.Key) // XML in out.Data
in, err := convert.Import(data)           // GOBL envelope in in.Envelope
```

With gobl.ubl directly, pass `ubl.WithFormat(spfe.Format)` to `ubl.Export`, as it
writes plain EN 16931 without it. For a faithful copy, add `spfe.ExportFaithfulCopy` to
the `ExportFuncs` of a copy of that format.

## Extensions

| Key | Description |
| --- | --- |
| `es-spfe-correction-type` | Reason of a corrective invoice, credit note, or debit note (list L2.A). `R1` when missing. |
| `es-spfe-correction-mode` | Whether a correction is by differences or by substitution (list L2.B). Always set from the invoice type. For a substitution, correct the invoice with GOBL's `copy_tax` option: it copies the tax totals of the original invoice, which are written as the rectified amounts (`BT-ES-29`). |
| `es-spfe-regime` | Regime key of a VAT, IGIC, or IPSI tax (lists L3A, L3B, L3C). `01` when missing, `02` for VAT and IGIC exports, or `19` for exempt IPSI. Tags such as `cash-basis` do not set it. Used goods (`03`) and travel agencies (`05`) also need `key: exempt` on the tax. |
| `es-spfe-regime-additional` | Second regime key of the tax, when the AEAT allows two on a line, such as cash basis (`07`) and rental of business premises (`11`). The lowest one is always kept in `es-spfe-regime`. |
| `es-spfe-withholding` | Type of an IRPF or IRNR withholding (list L5), always required. `01` when missing with the rates `pro` and `pro-start`. |
| `es-spfe-property-situation` | Situation of a leased property (list L6), on the item attribute with its cadastral reference. |
| `es-spfe-charge-tax` | Tax other than VAT that a charge stands for (list L9). `RESTO` when missing on a line charge. |

Exempt and not-subject taxes, and travel agencies, need a `cef-vatex` code, as the AEAT
refuses a text alone. When missing, reverse charge gets `VATEX-EU-AE` and used goods
`VATEX-EU-F`. The AEAT refuses the code on exports and on a group of entities (`06`),
which can only have a note.

Spanish tax IDs are written as NIFs. Set `tax_id.scheme: VAT` to write one as a VAT
number.

With an IBAN, use the payment key `credit-transfer`, as the AEAT refuses it with
`credit-transfer+sepa`.

An invoicing authorization of the tax agency (`BT-ES-26`) goes in the `identities` of the
supplier, with the key `es-invoicing-authorization`, its number as the `code` and its
`description`. Add it only to the invoices issued under it.

## With another Spanish addon

An invoice can also have the addon of VERI\*FACTU, the SII, TicketBAI, or
FacturaE:

- Add them all before signing, and run VERI\*FACTU or TicketBAI first: the QR
  comes from their stamp.
- Each addon has its own regime key and correction type, so set them in both.
- Used goods and travel agencies need `key: exempt` here, which VERI\*FACTU and the
  SII send as exempt (`E1`), while the AEAT expects `S1` there.

## Limitations

### Not supported from Annex I

- `BT-10`: the buyer references after the first, as GOBL has one field for them.
- `BG-17`: the bank accounts after the first.
- `BT-116`: the tax base at cost of a group of entities (`06`).
- `BT-120`: the exemption texts of a group of entities (`06`) with more than one, on
  export.
- `BT-166`: the issue time. It is not exported, and it is imported without its time
  zone, until gobl#1060.
- `BT-ES-10`, `BT-ES-15`: expenses paid for the buyer (`SUPL`) and amounts returned
  (`MINO`), until gobl#1059. On import they are only part of the amount due.
- `BT-ES-11` to `BT-ES-14`: taxes collected for a third party (`IEDMT`, `OTROS`). On
  import they are only part of the amount due.

### Not supported from the rest of EN 16931-1:2026

- `BT-7`: the tax point date in `value_date`, on export. Only `op_date` is written.
- `BT-10-1`: the scheme of the buyer reference.
- `BT-11` to `BT-17`: the series of these references, on export. Put the whole number
  in `code`.
- `BT-18`: the invoiced object, on export. The AEAT refuses it (`SPFE-LIST-17`).
- `BT-122` to `BT-125`: attachments, on export, also with `convert.WithAttachments`.
  They are left out without an error: the AEAT refuses links (`SPFE-LIST-17`), and the
  Order does not allow embedded files (arts. 3.6 and 4.4).
- `BT-158-2`: the version of an item classification scheme.
- `BT-160`: the label of an item attribute, on export. Annex I only allows fixed names,
  so it becomes `INFO`, or `RCAT` for a cadastral reference.
- `BT-162` to `BT-165`: the third line of an address.
- `BT-170` to `BT-172`, `BT-181` to `BT-183`: early payment discounts and late
  payment penalties, until gobl#1051.
- `BT-177`, `BT-193`: the tax codes of list 5153 on charges. On import they end up
  in `untdid-charge`, where the same code can mean something else.
- `BT-185` to `BT-187`, `BT-203` to `BT-209`: the delivery of a line, until
  gobl#1053.
- `BT-188`: the purchase order of a line.
- `BT-189` to `BT-192`, `BT-197` to `BT-201`, `BT-217` to `BT-220`: delivery notes,
  and the despatch, receiving, sales order, and preceding invoice references of a
  line, until gobl#1053.
- `BT-196`, `BT-210`, `BT-213`, `BT-214`: the goods or services code.
- `BT-211`: the code of an item attribute.
- `BT-215`, `BT-216`: the bank and the name of the debited account, until
  gobl#1052.

### Import

Importing does not validate the invoice, but declares the addon on it, so `Validate`
runs these rules. These values are lost or change:

- `BG-33`: the payment terms before the last.
- `BT-90`: the SEPA creditor, which becomes an identity of the supplier.
- `BT-95`, `BT-102`: the tax of an untaxed discount or charge in IGIC or IPSI, which is
  read as VAT when no line has its category.
- `BT-123`: the descriptions of the correction type and mode, which are always exported
  with the text of their code.
- `BT-125`: embedded files, which `convert.Import` returns in `Attachments`.
- `BT-151`: the tax key of a group of entities (`06`) with no tax due, which is read as
  `zero`.
- `BT-180`: the description of a withholding.
- `BT-ES-1`: the copy indicator.
- `BT-ES-2`: the date of a payment without a prepaid amount.
- `BT-ES-3`, `BT-ES-4`: the third parties after the first, as gobl.ubl reads only one.
  With two, the issuer can end up with the name of one and the NIF of the other.
- `BG-ES-2`: the taxes of a charge after the first.
- `BT-ES-21`: an IRNR withholding, which is read as IRPF.
- `BT-ES-25`: the QR, which becomes a link of the envelope header with the category
  `verification`. It is not exported from there.
- `BT-ES-29`: the rectified amounts, without a preceding invoice. With several, the
  first one gets the sum. They are read as one VAT rate with a calculated percent.

The UBL does not say which lines have a withholding. It goes on every line when it is
the only one and its base is the whole invoice. Otherwise, or when the totals do not
match, the UBL totals are kept under the `bypass` tag. The same goes for an invoice with
a tax on a charge whose base and rate do not give its amount (`BT-ES-6` to `BT-ES-8`).

## Development

```sh
go test -race ./...
golangci-lint run
```

Regenerate the expected files after intentional changes:

```sh
go test . -run TestExamples -update
go test ./ubl -run TestConvert -update
go test ./ubl -run TestParse -update
```

## Sources

- [Ley 18/2022](https://www.boe.es/buscar/act.php?id=BOE-A-2022-15818), art. 12
- [Real Decreto 238/2026](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-7295)
- [Orden HAC/1028/2026](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-20587), Annex I
- [AEAT: Factura electrónica (SPFE)](https://sede.agenciatributaria.gob.es/Sede/iva/factura-electronica.html), technical information
- UNE-EN 16931-1:2026

## License

Apache 2.0 — see [LICENSE](./LICENSE).
