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
terms and rules. Sending invoices to the AEAT is not part of this module.

## Layout

- `addon/` — the GOBL addon (`es-spfe-v1`): extensions, normalizers, scenarios,
  and validation rules of Orden HAC/1028/2026, Annex I, on top of
  `eu-en16931-v2017`.
- `ubl/` — the SPFE UBL format (upcoming), built on the base import and export of
  [gobl.ubl](https://github.com/invopop/gobl.ubl).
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

## Extensions

| Key | Description |
| --- | --- |
| `es-spfe-correction-type` | Reason of a corrective invoice, credit note, or debit note (list L2.A). `R1` when missing. |
| `es-spfe-correction-mode` | Whether a correction is by differences or by substitution (list L2.B). Always set from the invoice type. |
| `es-spfe-regime` | Regime key of a VAT, IGIC, or IPSI tax (lists L3A, L3B, L3C). `01` when missing, or `02` for VAT exports. Tags such as `cash-basis` do not set it. |
| `es-spfe-regime-additional` | Second regime key of the tax, when the AEAT allows two on a line, such as cash basis (`07`) and rental of business premises (`11`). The lowest one is always kept in `es-spfe-regime`. |
| `es-spfe-withholding` | Type of an IRPF or IRNR withholding (list L5), always required. `01` when missing with the rates `pro` and `pro-start`. |
| `es-spfe-property-situation` | Situation of a leased property (list L6), on the item attribute with its cadastral reference. |
| `es-spfe-charge-tax` | Tax other than VAT that a charge stands for (list L9). `RESTO` when missing on a line charge. |

An invoicing authorization of the tax agency (`BT-ES-26`) goes in the `identities` of the
supplier, with the key `es-invoicing-authorization`, its number as the `code` and its
`description`. Add it only to the invoices issued under it.

## Limitations

- `BT-118`, `BT-151`: the VAT categories `N` (equivalence surcharge), `D`, and `F`
  (margin schemes), IGIC categories other than `L`, and IPSI categories other than
  `M` are not supported.

## Development

```sh
go test -race ./...
golangci-lint run
```

Regenerate the expected files after intentional changes:

```sh
go test . -run TestExamples -update
```

## Sources

- [Ley 18/2022](https://www.boe.es/buscar/act.php?id=BOE-A-2022-15818), art. 12
- [Real Decreto 238/2026](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-7295)
- [Orden HAC/1028/2026](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-20587), Annex I
- [AEAT: Factura electrónica (SPFE)](https://sede.agenciatributaria.gob.es/Sede/iva/factura-electronica.html), technical information
- UNE-EN 16931-1:2026

## License

Apache 2.0 — see [LICENSE](./LICENSE).
