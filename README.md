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
terms and rules. This module writes and reads those invoices and their status
messages. Sending them to the AEAT is not part of it.

## Layout

- `addon/` — the GOBL addon (`es-spfe-v1`): extensions, complements, normalizers,
  scenarios, and validation rules of Orden HAC/1028/2026, Annexes I and II, on top
  of `eu-en16931-v2017`.
- `ubl/` — the SPFE UBL formats, built on the base import and export of
  [gobl.ubl](https://github.com/invopop/gobl.ubl): the original invoice and the
  status messages (`ubl+es-spfe-v1`), and the faithful copy of an invoice exchanged
  outside the SPFE (`ubl+es-spfe-v1+faithful`, export only).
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

To convert to and from UBL, import the `ubl` package, which registers the formats
and the addon:

```go
import (
	spfe "github.com/invopop/gobl.es.spfe/ubl"
	"github.com/invopop/gobl/convert"
)

out, err := convert.Export(env, spfe.Key) // XML in out.Data
in, err := convert.Import(data)           // GOBL envelope in in.Envelope
```

Use `spfe.KeyFaithful` for a faithful copy. With gobl.ubl directly, pass
`ubl.WithFormat(spfe.Format)` to `ubl.Export`, as it writes plain EN 16931 without it.

Status messages have no `cbc:CustomizationID` to detect them by, and `convert.Import`
reads them as plain UBL, without their SPFE terms. Import them with gobl.ubl and the
same option.

The AEAT answers with a UBL `DocumentStatus`, which `ubl.DecodeDocumentStatus` from
gobl.ubl reads. `ImportDocumentStatus` of this module converts the statuses in the
answer to a query. When it cannot read some of them, it returns the rest with the error.

`CancelInvoice` of this module builds the message that cancels an invoice in the SPFE,
or its faithful copy, from the invoice.

## Extensions

| Key | Description |
| --- | --- |
| `es-spfe-correction-type` | Reason of a corrective invoice, credit note, or debit note (list L2.A). `R1` when missing. |
| `es-spfe-correction-mode` | Whether a correction is by differences or by substitution (list L2.B). Always set from the invoice type. For a substitution, correct the invoice with GOBL's `copy_tax` option: it copies the tax totals of the original invoice, which are written as the rectified amounts (`BT-ES-29`). |
| `es-spfe-regime` | Regime key of a VAT, IGIC, or IPSI tax (lists L3A, L3B, L3C). `01` when missing, `02` for VAT and IGIC exports, or `19` for exempt IPSI. Tags such as `cash-basis` do not set it. Used goods (`03`) and travel agencies (`05`) also need `key: exempt` on the tax. |
| `es-spfe-withholding` | Type of an IRPF or IRNR withholding (list L5), always required. `01` when missing with the rates `pro` and `pro-start`. |
| `es-spfe-property` | Situation of a leased property (list L6), on the item attribute with its cadastral reference. |
| `es-spfe-tax-type` | Tax other than VAT that a charge stands for (list L9). `RESTO` when missing on a line charge. |
| `es-spfe-status` | Status message about an invoice (Annex II), always required on a status line. The status type and the line key are always set from it: `PAYMENT` (`response`, `paid`), `REJECTION` (`response`, `rejected`), `SETTLEMENT` (`update`, `paid`), `DEFAULT` for a non-payment (`update`, `other`), and the codes that cancel a message, such as `CANCELPAYMENT` (`other`, with the type of that message). |
| `es-spfe-status-indicator` | Indicator of a payment or collection (Annex II). `CorrectedInvoice` for the payment of an invoice that was corrected before, `NegativeAmountInvoice` for that of a corrective invoice, and `FinancingArrangement` for a collection through a financing arrangement. Never set by default. |
| `es-spfe-status-rejection` | Type of a rejection (Annex II, list L1). Never set by default. |

Exempt and not-subject taxes, and travel agencies, need a `cef-vatex` code, as the AEAT
refuses a text alone. When missing, reverse charge gets `VATEX-EU-AE` and used goods
`VATEX-EU-F`.

Spanish tax IDs are written as NIFs. Set `tax_id.scheme: VAT` to write one as a VAT
number.

The supplier of a status is always the issuer of the invoice, and the line date of a
non-payment is the date it was due. A payment also needs the due date of the invoice,
optional on a collection, in a complement of the line:

```json
{ "$schema": "https://spfe.gobl.org/v1/status-dates", "due_date": "2026-12-20" }
```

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

- `BG-17`: the bank accounts after the first.
- `BT-160`: the label of an item attribute, on export. It becomes `INFO`, or `RCAT` for
  a cadastral reference.
- `BT-161`: a second regime key on a line, such as rental of business premises
  (`11`) with cash basis (`07`). On import the first one is kept, and the category
  can change with it (`D` with `09` and then `05` is read as `E`).
- `BT-166`: the issue time. It is not exported, and it is imported without its time
  zone, until gobl#1060.
- `BT-ES-10`, `BT-ES-15`: expenses paid for the buyer (`SUPL`) and amounts returned
  (`MINO`), until gobl#1059. On import they are only part of the amount due.
- `BT-ES-11` to `BT-ES-14`: taxes collected for a third party (`IEDMT`, `OTROS`). On
  import they are only part of the amount due.
- `BT-ES-26`: the invoicing authorisation.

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

### Not supported from Annex II

- `ShipmentDate`, `ReceptionDate`: the dates when the goods or services, and the
  invoice, were received.

The customer and the key of a reason are not written, and neither is a due date, an
indicator, or a rejection type on a message without that field.

### Import

Importing does not validate the invoice, but declares the addon on it, so `Validate`
runs these rules. These values are lost or change:

- `BT-10`: the buyer references after the first.
- `BT-21`: the `cash-basis` tag and its tax note, which come back only as a note.
- `BT-90`: the SEPA creditor, which becomes an identity of the supplier.
- `BT-123`: the descriptions of the correction type and mode.
- `BT-125`: embedded files, which `convert.Import` returns in `Attachments`.
- `BT-180`: the description of a withholding.
- `BT-ES-1`, `BT-ES-25`: the copy indicator and the QR.
- `BT-ES-2`: the date of a payment without a prepaid amount.
- `BT-ES-3`, `BT-ES-4`: the third parties after the first. With two, the issuer can
  end up with the name of one and the NIF of the other.
- `BT-ES-6`, `BT-ES-7`: the base and rate of a tax on a charge, when they do not
  give its amount.
- `BT-ES-21`: an IRNR withholding, which is read as IRPF.
- `BT-ES-29`: the rectified amounts, without a preceding invoice. With several, the
  first one gets the sum. They are read as one VAT rate with a calculated percent.

A withholding goes on the only line with its base as total, on all lines when its
base is their sum, or on all lines, discounts, and charges when its base is the total
without tax. When one fits nowhere, two go on the same line, or the totals do not
match, the UBL totals are kept under the `bypass` tag.

The supplier of a status message is the issuer of its invoices, and its sender and
receiver are not read. A message about invoices of several issuers is refused, as a
status has only one supplier.

The answer to a query does not have the issuer name, the due date of a collection, or
the description of a rejection. Its statuses are not valid until the supplier has a
name.

## Development

```sh
go test -race ./...
golangci-lint run
```

Regenerate the expected files after intentional changes:

```sh
go test . -run TestExamples -update
go test ./ubl -update
```

## Sources

- [Ley 18/2022](https://www.boe.es/buscar/act.php?id=BOE-A-2022-15818), art. 12
- [Real Decreto 238/2026](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-7295)
- [Orden HAC/1028/2026](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-20587), Annexes I and II
- [AEAT: Factura electrónica (SPFE)](https://sede.agenciatributaria.gob.es/Sede/iva/factura-electronica.html), technical information
- UNE-EN 16931-1:2026

## License

Apache 2.0 — see [LICENSE](./LICENSE).
