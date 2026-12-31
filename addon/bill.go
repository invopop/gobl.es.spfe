package addon

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// invoiceNumberRegexp accepts up to 60 characters from ASCII 32 to 126 (BR-ES-32).
var invoiceNumberRegexp = regexp.MustCompile(`^[ -~]{1,60}$`)

// documentTypeCodesL1 lists the UNTDID 1001 document type codes of Annex I list L1.
var documentTypeCodesL1 = []cbc.Code{"380", "384", "388", "389", "471"}

var invoiceCorrectionDefinitions = tax.CorrectionSet{
	{
		Schema: bill.ShortSchemaInvoice,
		Extensions: []cbc.Key{
			ExtKeyCorrectionType,
		},
		CopyTax:    true,
		Normalizer: new(billCorrectionNormalizer),
	},
}

// -- Normalisation --------------------------------------------------------

// billCorrectionNormalizer implements tax.CorrectionNormalizer, which GOBL calls
// when it corrects an invoice.
type billCorrectionNormalizer struct{}

// Normalize moves the correction type from the preceding document to the
// invoice, in place of the type of the corrected invoice.
func (*billCorrectionNormalizer) Normalize(doc any) {
	in, ok := doc.(*bill.CorrectionNormalize)
	if !ok || in == nil || in.Invoice == nil || len(in.Invoice.Preceding) == 0 {
		return
	}
	inv := in.Invoice
	ref := inv.Preceding[0]
	if inv.Tax == nil {
		inv.Tax = new(bill.Tax)
	}
	// With no code, this removes the type of the corrected invoice.
	inv.Tax.Ext = inv.Tax.Ext.Set(ExtKeyCorrectionType, ref.Ext.Get(ExtKeyCorrectionType))
	ref.Ext = ref.Ext.Delete(ExtKeyCorrectionType)
}

func normalizeInvoice(inv *bill.Invoice) {
	if inv == nil {
		return
	}
	// The VAT total must be the sum of the breakdown (BR-CO-14).
	if inv.Tax == nil {
		inv.Tax = new(bill.Tax)
	}
	inv.Tax.Rounding = tax.RoundingRuleCurrency
	normalizeCorrectionExt(inv)
	normalizeLegalIdentity(inv.Supplier)
	normalizeLegalIdentity(inv.Customer)
}

func normalizeCorrectionExt(inv *bill.Invoice) {
	var mode cbc.Code
	switch inv.Type {
	case bill.InvoiceTypeCreditNote, bill.InvoiceTypeDebitNote:
		mode = CorrectionModeDifferences
	case bill.InvoiceTypeCorrective:
		mode = CorrectionModeSubstitution
	default:
		return
	}
	inv.Tax.Ext = inv.Tax.Ext.
		SetIfEmpty(ExtKeyCorrectionType, CorrectionTypeR1).
		Set(ExtKeyCorrectionMode, mode)
}

// normalizeLegalIdentity adds the Spanish NIF as the legal identity of a party
// that has none (BR-ES-CO-10, BR-AE-02). It has no ISO scheme, as the NIF has no
// ISO/IEC 6523 code yet (BR-CL-11).
func normalizeLegalIdentity(p *org.Party) {
	if p == nil || p.TaxID == nil {
		return
	}
	if p.TaxID.Country != l10n.ES.Tax() || p.TaxID.Code == cbc.CodeEmpty {
		return
	}
	// Both rules need it for a NIF, not for a VAT number.
	if p.TaxID.Scheme == tax.CategoryVAT {
		return
	}
	for _, id := range p.Identities {
		if id != nil && id.Scope.Has(org.IdentityScopeLegal) {
			return
		}
	}
	p.Identities = append(p.Identities, &org.Identity{
		Scope: org.IdentityScopeLegal,
		Code:  p.TaxID.Code,
	})
}

func normalizeLineCharge(lc *bill.LineCharge) {
	if lc == nil {
		return
	}
	lc.Ext = lc.Ext.SetIfEmpty(ExtKeyChargeTax, ChargeTaxResto)
}

// -- Rule sets ------------------------------------------------------------

func billInvoiceRules() *rules.Set {
	return rules.For(new(bill.Invoice),
		rules.Assert("01", "invoice series and code together must be 60 printable ASCII characters or fewer (BR-ES-32)",
			is.Func("valid invoice number", invoiceNumberValid),
		),
		rules.Assert("02", "invoice currency must be EUR or the invoice must provide an exchange rate to EUR (BT-6)",
			currency.CanConvertTo(currency.EUR),
		),
		rules.Field("preceding",
			rules.Each(
				rules.Field("issue_date",
					rules.Assert("03", "invoice preceding document issue date is required (BR-ES-7)",
						is.Present,
					),
				),
			),
		),
		rules.Assert("04", "invoice preceding document issue date must be on or before the invoice issue date (BR-ES-CO-9)",
			is.Func("preceding issue date not after issue date", invoicePrecedingDatesValid),
		),
		rules.Field("tax",
			rules.Field("ext",
				rules.Assert("05", fmt.Sprintf("invoice type is not supported: tax ext '%s' must be one of %s (list L1)", untdid.ExtKeyDocumentType, strings.Join(cbc.CodeStrings(documentTypeCodesL1), ", ")),
					tax.ExtensionsHasCodes(untdid.ExtKeyDocumentType, documentTypeCodesL1...),
				),
				rules.Assert("06", fmt.Sprintf("invoice tax ext '%s' must be a valid L2.A code (BR-ES-29)", ExtKeyCorrectionType),
					tax.ExtensionHasValidCode(ExtKeyCorrectionType),
				),
				rules.Assert("07", fmt.Sprintf("invoice tax ext '%s' must be a valid L2.B code (BR-ES-30)", ExtKeyCorrectionMode),
					tax.ExtensionHasValidCode(ExtKeyCorrectionMode),
				),
			),
		),
		rules.When(
			bill.InvoiceTypeIn(bill.InvoiceTypeCorrective, bill.InvoiceTypeCreditNote, bill.InvoiceTypeDebitNote),
			rules.Field("tax",
				rules.Field("ext",
					rules.Assert("08", fmt.Sprintf("invoice tax ext '%s' is required for corrective invoices (BR-ES-29)", ExtKeyCorrectionType),
						tax.ExtensionsRequire(ExtKeyCorrectionType),
					),
					rules.Assert("09", fmt.Sprintf("invoice tax ext '%s' is required for corrective invoices (BR-ES-30)", ExtKeyCorrectionMode),
						tax.ExtensionsRequire(ExtKeyCorrectionMode),
					),
				),
			),
		),
		rules.When(
			is.Not(bill.InvoiceTypeIn(bill.InvoiceTypeCorrective, bill.InvoiceTypeCreditNote, bill.InvoiceTypeDebitNote)),
			rules.Field("tax",
				rules.Field("ext",
					rules.Assert("10", fmt.Sprintf("invoice tax ext '%s' and '%s' are only allowed on corrective invoices (SPFE-CORE-51)", ExtKeyCorrectionType, ExtKeyCorrectionMode),
						tax.ExtensionsExclude(ExtKeyCorrectionType, ExtKeyCorrectionMode),
					),
				),
			),
		),
		rules.Field("supplier",
			rules.Field("tax_id",
				rules.Field("country",
					rules.Assert("11", "invoice supplier tax ID country must be ES (BT-31, BT-32)",
						is.In(l10n.ES.Tax()),
					),
				),
			),
			rules.AssertIfPresent("12", "invoice supplier legal identity code must match the Spanish NIF (BR-ES-CO-10)",
				is.Func("legal identity matches NIF", partyLegalIdentityMatchesTaxID),
			),
			rules.Field("addresses",
				rules.Each(
					rules.Field("street",
						rules.Assert("13", "invoice supplier address street is required (BR-ES-8)",
							is.Present,
						),
					),
					rules.When(
						is.Func("address country is ES", addressIsES),
						rules.Field("locality",
							rules.Assert("14", "invoice supplier address locality is required when country is ES (BR-ES-9)",
								is.Present,
							),
						),
						rules.Field("code",
							rules.Assert("15", "invoice supplier address postal code is required when country is ES (BR-ES-9)",
								is.Present,
							),
						),
						rules.Field("region",
							rules.Assert("16", "invoice supplier address region (province) is required when country is ES (BR-ES-9)",
								is.Present,
							),
						),
					),
				),
			),
		),
		rules.Field("customer",
			rules.Assert("17", "invoice customer is required (BR-07, BR-10)",
				is.Present,
			),
			rules.Field("tax_id",
				rules.Assert("18", "invoice customer tax ID is required (BT-47, BT-48)",
					is.Present,
				),
				rules.Field("country",
					rules.Assert("19", "invoice customer tax ID country must be ES (BT-47, BT-48)",
						is.In(l10n.ES.Tax()),
					),
				),
				rules.Field("code",
					rules.Assert("20", "invoice customer tax ID code is required (BT-47, BT-48)",
						is.Present,
					),
				),
			),
			rules.AssertIfPresent("21", "invoice customer legal identity code must match the Spanish NIF (SPFE-CORE-29)",
				is.Func("legal identity matches NIF", partyLegalIdentityMatchesTaxID),
			),
			rules.Field("addresses",
				rules.Each(
					rules.Field("street",
						rules.Assert("22", "invoice customer address street is required (BR-ES-10)",
							is.Present,
						),
					),
					rules.When(
						is.Func("address country is ES", addressIsES),
						rules.Field("locality",
							rules.Assert("23", "invoice customer address locality is required when country is ES (BR-ES-11)",
								is.Present,
							),
						),
						rules.Field("code",
							rules.Assert("24", "invoice customer address postal code is required when country is ES (BR-ES-11)",
								is.Present,
							),
						),
						rules.Field("region",
							rules.Assert("25", "invoice customer address region (province) is required when country is ES (BR-ES-11)",
								is.Present,
							),
						),
					),
				),
			),
		),
		rules.Field("ordering",
			rules.Field("period",
				rules.Field("start",
					rules.Assert("26", "invoice ordering period start date is required (BR-ES-2)",
						is.Present,
					),
				),
				rules.Field("end",
					rules.Assert("27", "invoice ordering period end date is required (BR-ES-2)",
						is.Present,
					),
				),
				rules.AssertIfPresent("28", "invoice ordering period start and end dates must be in the same month and year; remove the period when the invoice is not a summary invoice (BR-ES-3)",
					is.Func("period same month and year", periodSameMonthAndYear),
				),
			),
			rules.Field("issuer",
				rules.Field("name",
					rules.Assert("29", "invoice ordering issuer name is required (BT-ES-3)",
						is.Present,
					),
				),
				rules.Field("tax_id",
					rules.Assert("30", "invoice ordering issuer tax ID is required (BT-ES-4)",
						is.Present,
					),
					rules.Field("country",
						rules.Assert("31", "invoice ordering issuer tax ID country must be ES (SPFE-IDEN-03)",
							is.In(l10n.ES.Tax()),
						),
					),
					rules.Field("code",
						rules.Assert("32", "invoice ordering issuer tax ID code is required (BT-ES-4)",
							is.Present,
						),
					),
				),
				rules.AssertIfPresent("33", "invoice ordering issuer legal identity code must match the Spanish NIF (SPFE-CORE-30)",
					is.Func("legal identity matches NIF", partyLegalIdentityMatchesTaxID),
				),
			),
		),
		rules.Assert("34", "invoice ordering period end date must be on or before the invoice issue date; remove the period when the invoice is not a summary invoice (BR-ES-5)",
			is.Func("period end not after issue date", invoicePeriodEndNotAfterIssueDate),
		),
		rules.When(
			is.Func("is due corrective invoice or debit note", isDueCorrectiveOrDebitNote),
			rules.Field("payment",
				rules.Assert("35", "invoice payment details are required when a corrective invoice or debit note has an amount due (BR-CO-25)",
					is.Present,
				),
				rules.Field("terms",
					rules.Assert("36", "invoice payment terms are required when a corrective invoice or debit note has an amount due (BR-CO-25)",
						is.Present,
					),
				),
			),
		),
		rules.When(
			is.Func("has no ordering period", invoiceHasNoPeriod),
			rules.Field("tax",
				rules.Field("point",
					rules.Assert("37", "invoice tax point must not be set without an ordering period (BR-ES-2)",
						is.Empty,
					),
				),
			),
		),
	)
}

func billLineRules() *rules.Set {
	return rules.For(new(bill.Line),
		rules.Field("taxes",
			rules.Assert("01", "line taxes must include VAT, IGIC, or IPSI (BR-CO-04)",
				tax.SetHasOneOf(tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI),
			),
		),
	)
}

func billDiscountRules() *rules.Set {
	return rules.For(new(bill.Discount),
		rules.Field("reason",
			rules.Assert("01", "discount reason is required (BT-97)",
				is.Present,
			),
		),
		rules.Field("taxes",
			rules.Assert("02", "discount taxes must include VAT, IGIC, or IPSI (BR-32)",
				tax.SetHasOneOf(tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI),
			),
		),
	)
}

func billChargeRules() *rules.Set {
	return rules.For(new(bill.Charge),
		rules.Field("reason",
			rules.Assert("01", "charge reason is required (BT-104)",
				is.Present,
			),
		),
		rules.Field("taxes",
			rules.Assert("02", "charge taxes must include VAT, IGIC, or IPSI (BR-37)",
				tax.SetHasOneOf(tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI),
			),
		),
		rules.Field("ext",
			rules.Assert("03", fmt.Sprintf("charge ext '%s' must be a valid L9 code (BT-ES-9)", ExtKeyChargeTax),
				tax.ExtensionHasValidCode(ExtKeyChargeTax),
			),
		),
		rules.When(
			is.Func("charge has a tax type other than IMPTAS", chargeTaxNeedsPercent),
			rules.Field("percent",
				rules.Assert("04", fmt.Sprintf("charge percent is required when ext '%s' is not %s (BR-ES-13)", ExtKeyChargeTax, ChargeTaxOtherTaxesFees),
					is.Present,
				),
			),
		),
	)
}

func billLineDiscountRules() *rules.Set {
	return rules.For(new(bill.LineDiscount),
		rules.Field("reason",
			rules.Assert("01", "line discount reason is required (BT-139)",
				is.Present,
			),
		),
	)
}

func billLineChargeRules() *rules.Set {
	return rules.For(new(bill.LineCharge),
		rules.Field("reason",
			rules.Assert("01", "line charge reason is required (BT-144)",
				is.Present,
			),
		),
		rules.Field("ext",
			rules.Assert("02", fmt.Sprintf("line charge ext '%s' is required and must be a valid L9 code (BR-ES-23)", ExtKeyChargeTax),
				tax.ExtensionsRequire(ExtKeyChargeTax),
				tax.ExtensionHasValidCode(ExtKeyChargeTax),
			),
		),
	)
}

// -- Predicates -----------------------------------------------------------

// invoiceNumberValid checks the invoice number as it is written, with the
// series and the code joined (BT-1).
func invoiceNumberValid(val any) bool {
	inv, ok := val.(*bill.Invoice)
	return ok && inv != nil &&
		(inv.Code == cbc.CodeEmpty || invoiceNumberRegexp.MatchString(inv.Series.Join(inv.Code).String()))
}

func invoicePrecedingDatesValid(val any) bool {
	inv, ok := val.(*bill.Invoice)
	if !ok || inv == nil {
		return false
	}
	for _, ref := range inv.Preceding {
		if ref != nil && !dateNotAfter(ref.IssueDate, inv.IssueDate) {
			return false
		}
	}
	return true
}

func partyLegalIdentityMatchesTaxID(val any) bool {
	party, ok := val.(*org.Party)
	if !ok || party == nil {
		return false
	}
	if party.TaxID == nil || party.TaxID.Country != l10n.ES.Tax() || party.TaxID.Code == cbc.CodeEmpty {
		return true
	}
	for _, id := range party.Identities {
		if id != nil && id.Scope.Has(org.IdentityScopeLegal) && id.Code != party.TaxID.Code {
			return false
		}
	}
	return true
}

func addressIsES(val any) bool {
	addr, ok := val.(*org.Address)
	return ok && addr != nil && addr.Country == l10n.ES.ISO()
}

func periodSameMonthAndYear(val any) bool {
	p, ok := val.(*cal.Period)
	if !ok || p == nil {
		return false
	}
	// Other rules ask for the dates.
	if p.Start == nil || p.End == nil || p.Start.IsZero() || p.End.IsZero() {
		return true
	}
	return p.Start.Year == p.End.Year && p.Start.Month == p.End.Month
}

func invoiceHasNoPeriod(val any) bool {
	inv, ok := val.(*bill.Invoice)
	return ok && inv != nil && (inv.Ordering == nil || inv.Ordering.Period == nil)
}

func invoicePeriodEndNotAfterIssueDate(val any) bool {
	inv, ok := val.(*bill.Invoice)
	if !ok || inv == nil {
		return false
	}
	return inv.Ordering == nil || inv.Ordering.Period == nil || dateNotAfter(inv.Ordering.Period.End, inv.IssueDate)
}

func dateNotAfter(d *cal.Date, ref cal.Date) bool {
	if d == nil || d.IsZero() || ref.IsZero() {
		return true
	}
	return ref.DaysSince(d.Date) >= 0
}

// isDueCorrectiveOrDebitNote covers the types the en16931 addon leaves out. A
// credit note goes out with a negative amount due, which needs no terms.
func isDueCorrectiveOrDebitNote(val any) bool {
	inv, ok := val.(*bill.Invoice)
	if !ok || inv == nil || !inv.Type.In(bill.InvoiceTypeCorrective, bill.InvoiceTypeDebitNote) || inv.Totals == nil {
		return false
	}
	due := inv.Totals.Payable
	if inv.Totals.Due != nil {
		due = *inv.Totals.Due
	}
	return due.IsPositive()
}

func chargeTaxNeedsPercent(val any) bool {
	ch, ok := val.(*bill.Charge)
	return ok && ch != nil && !ch.Ext.Get(ExtKeyChargeTax).In(cbc.CodeEmpty, ChargeTaxOtherTaxesFees)
}
