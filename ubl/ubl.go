// Package ubl adds the Spanish SPFE UBL formats on top of the gobl.ubl base
// import and export, and registers them with gobl.ubl and the GOBL convert
// register. Import it for its side effects:
//
//	import _ "github.com/invopop/gobl.es.spfe/ubl"
package ubl

import (
	"github.com/invopop/gobl.es.spfe/addon"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/schema"
)

// Format keys.
const (
	Key         cbc.Key = "ubl+es-spfe-v1"
	KeyFaithful cbc.Key = "ubl+es-spfe-v1+faithful"
)

// SPFE specification and business process identifiers (BT-24, BT-23).
const (
	CustomizationID = "urn:cen.eu:en16931:2026#conformant#urn:aeat.es:spfe:1.0.0:extended"
	// The AEAT refuses the value of Orden HAC/1028/2026, which has "ubl:" before
	// "schema", and expects this one.
	ProfileID = "urn:aeat:names:specification:schema:profile:B2B"
)

// Format defines the UBL import and export format for Spanish SPFE invoices
// and status messages. A status message has no CustomizationID to detect it by,
// so the format must be given to import it, and Import does not list it.
var Format = goblubl.Format{
	Key:             Key,
	Name:            i18n.NewString("UBL Spain SPFE 1"),
	Countries:       []l10n.Code{l10n.ES},
	Import:          []schema.ID{schema.Lookup(bill.Invoice{})},
	Export:          []schema.ID{schema.Lookup(bill.Invoice{}), schema.Lookup(bill.Status{})},
	CustomizationID: CustomizationID,
	ProfileID:       ProfileID,
	Addons:          []cbc.Key{addon.V1},
	ExportFuncs:     []goblubl.ExportFunc{exportInvoice, exportStatus},
	ImportFuncs:     []goblubl.ImportFunc{importInvoice, importStatus},
}

// FormatFaithful defines the UBL export format for faithful copies of Spanish
// SPFE invoices exchanged outside the public solution (BT-ES-1).
var FormatFaithful = goblubl.Format{
	Key:             KeyFaithful,
	Name:            i18n.NewString("UBL Spain SPFE 1 (Faithful copy)"),
	Countries:       []l10n.Code{l10n.ES},
	Export:          []schema.ID{schema.Lookup(bill.Invoice{})},
	CustomizationID: CustomizationID,
	ProfileID:       ProfileID,
	Addons:          []cbc.Key{addon.V1},
	ExportFuncs:     []goblubl.ExportFunc{exportInvoice, exportCopy},
}

func init() {
	goblubl.RegisterFormats(Format, FormatFaithful)
}
