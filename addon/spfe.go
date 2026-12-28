// Package addon implements the Spanish B2B e-invoicing addon (es-spfe-v1)
// for GOBL: the extensions, complements, normalizers, scenarios and
// validation rules required by Orden HAC/1028/2026 (Annexes I and II) and the
// AEAT SPFE rule sets.
package addon

import (
	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

const (
	// Namespace is the rules namespace for the Spanish SPFE addon.
	Namespace rules.Code = "ES-SPFE"

	// Key identifies the Spanish SPFE addon family.
	Key cbc.Key = "es-spfe"

	// V1 is the key of the addon for version 1.0.0 of the SPFE specification.
	V1 cbc.Key = Key + "-v1"
)

func init() {
	tax.RegisterAddonDef(newAddon())
	rules.RegisterWithGuard(
		Key.String(),
		rules.GOBL.Add(Namespace),
		is.InContext(tax.AddonIn(V1)),
		billInvoiceRules(),
		billLineRules(),
		billDiscountRules(),
		billChargeRules(),
		billLineDiscountRules(),
		billLineChargeRules(),
		billStatusRules(),
		billStatusLineRules(),
		orgAttributeRules(),
		taxComboRules(),
	)
	norm.RegisterWithGuard(
		is.InContext(tax.AddonIn(V1)),
		norm.For(normalizeInvoice),
		norm.For(normalizeLineCharge),
		norm.For(normalizeStatus),
		norm.For(normalizeAttribute),
		norm.For(normalizeTaxCombo),
		norm.For(normalizeTaxNote),
	)
}

func newAddon() *tax.AddonDef {
	return &tax.AddonDef{
		Key: V1,
		// The 2017 EN 16931 addon until EN 16931:2026 support is available.
		Requires: []cbc.Key{
			en16931.V2017,
		},
		Name: i18n.String{
			i18n.EN: "Spain SPFE v1",
			i18n.ES: "España SPFE v1",
		},
		Description: i18n.String{
			i18n.EN: here.Doc(`
				Support for Spanish B2B electronic invoicing under Ley 18/2022
				("Crea y Crece") and the AEAT public solution (SPFE, Solución
				Pública de Facturación Electrónica), implementing the terms,
				code lists and rules of Orden HAC/1028/2026 (Annexes I and II).
			`),
			i18n.ES: here.Doc(`
				Soporte para la facturación electrónica B2B en España conforme
				a la Ley 18/2022 («Crea y Crece») y la Solución Pública de
				Facturación Electrónica (SPFE) de la AEAT, aplicando los
				términos, listas de códigos y reglas de la Orden HAC/1028/2026
				(Anexos I y II).
			`),
		},
		Sources: []*cbc.Source{
			{
				Title: i18n.String{
					i18n.EN: "Orden HAC/1028/2026 (BOE-A-2026-20587)",
					i18n.ES: "Orden HAC/1028/2026 (BOE-A-2026-20587)",
				},
				URL: "https://www.boe.es/buscar/doc.php?id=BOE-A-2026-20587",
			},
			{
				Title: i18n.String{
					i18n.EN: "Real Decreto 238/2026 (BOE-A-2026-7295)",
					i18n.ES: "Real Decreto 238/2026 (BOE-A-2026-7295)",
				},
				URL: "https://www.boe.es/buscar/doc.php?id=BOE-A-2026-7295",
			},
			{
				Title: i18n.String{
					i18n.EN: "AEAT: Factura electrónica (SPFE)",
					i18n.ES: "AEAT: Factura electrónica (SPFE)",
				},
				URL: "https://sede.agenciatributaria.gob.es/Sede/iva/factura-electronica.html",
			},
		},
		Extensions: extensions,
		Tags: []*tax.TagSet{
			{
				Schema: bill.ShortSchemaInvoice,
				List: []*cbc.Definition{
					{
						Key: tax.TagReplacement,
						Name: i18n.String{
							i18n.EN: "Replacement Invoice",
							i18n.ES: "Factura de Sustitución",
						},
						Desc: i18n.String{
							i18n.EN: here.Doc(`
								Indicates that this invoice is issued in replacement of
								previously issued simplified invoices (UNTDID 1001 code 388).
							`),
							i18n.ES: here.Doc(`
								Indica que la factura se emite en sustitución de facturas
								simplificadas expedidas anteriormente (código UNTDID 1001 388).
							`),
						},
					},
				},
			},
		},
		Scenarios:   scenarios,
		Corrections: invoiceCorrectionDefinitions,
	}
}
