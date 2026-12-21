package ubl

import (
	"slices"
	"strings"

	"github.com/invopop/gobl.es.spfe/addon"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/tax"
)

const (
	// Collection line for the withholding (BT-ES-16, list L7).
	collectionRetention = "urn:aeat:names:specification:schema:add:RETE"

	// Fixed tax scheme and category of the withholding breakdown (BG-ES-4).
	taxSchemeWithholding  = "WTH"
	withholdingCategoryID = "S"
)

// withholdingPlacement holds the tax sets (of lines, document discounts or
// document charges) that take the IRPF combo of one withholding subtotal.
type withholdingPlacement struct {
	sets  []*tax.Set
	combo *tax.Combo
}

// exportWithholdings moves the retained taxes out of the VAT breakdown, to the
// withholding total and a RETE line (BG-ES-4, BR-ES-21).
func exportWithholdings(inv *bill.Invoice, out *goblubl.Invoice) {
	if inv.Totals == nil || inv.Totals.Taxes == nil || inv.Totals.RetainedTax == nil {
		return
	}
	var retained []cbc.Code
	for _, category := range inv.Totals.Taxes.Categories {
		if category.Retained {
			retained = append(retained, category.Code)
		}
	}
	withholdings := splitTaxSubtotals(inv.Totals.Taxes, out)
	writeWithholdingTotal(inv, out, withholdings, retained)
	stripRetainedAllowanceCharges(out, retained)
	setRetainedLineCategories(inv, out, retained)
}

// splitTaxSubtotals takes the subtotals of retained rates out of the VAT
// breakdown and returns them as withholdings (BT-ES-18 to BT-ES-21).
func splitTaxSubtotals(taxes *tax.Total, out *goblubl.Invoice) []goblubl.TaxSubtotal {
	// The base export writes one subtotal per rate, in the order of the totals.
	var vat, withholdings []goblubl.TaxSubtotal
	i := 0
	for _, category := range taxes.Categories {
		for _, rate := range category.Rates {
			subtotal := out.TaxTotal[0].TaxSubtotal[i]
			i++
			if !category.Retained {
				vat = append(vat, subtotal)
				continue
			}
			scheme := &goblubl.TaxScheme{ID: goblubl.IDType{Value: taxSchemeWithholding}}
			if code := rate.Ext.Get(addon.ExtKeyWithholding); code != cbc.CodeEmpty {
				scheme.TaxTypeCode = &goblubl.IDType{Value: code.String()}
			}
			withholdings = append(withholdings, goblubl.TaxSubtotal{
				TaxableAmount: subtotal.TaxableAmount,
				TaxAmount:     subtotal.TaxAmount,
				TaxCategory: goblubl.TaxCategory{
					ID:        &goblubl.IDType{Value: withholdingCategoryID},
					Percent:   subtotal.TaxCategory.Percent,
					TaxScheme: scheme,
				},
			})
		}
	}
	out.TaxTotal[0].TaxSubtotal = vat
	return withholdings
}

// writeWithholdingTotal writes the withholding total and the RETE collection
// line with the same amount negative (BG-ES-4, BT-ES-16, BR-CO-16).
func writeWithholdingTotal(inv *bill.Invoice, out *goblubl.Invoice, withholdings []goblubl.TaxSubtotal, retained []cbc.Code) {
	currencyID := inv.Currency.String()
	def := inv.Currency.Def()
	out.WithholdingTaxTotal = []goblubl.TaxTotal{
		{
			TaxAmount:   goblubl.Amount{CurrencyID: &currencyID, Value: def.Rescale(*inv.Totals.RetainedTax).String()},
			TaxSubtotal: withholdings,
		},
	}

	codes := make([]string, len(retained))
	for i, code := range retained {
		codes[i] = code.String()
	}
	description := "Retención " + strings.Join(codes, ", ")
	out.CollectionInvoiceLines = append(out.CollectionInvoiceLines, goblubl.CollectionInvoiceLine{
		ID: collectionRetention,
		TaxInclusiveLineExtensionAmount: &goblubl.Amount{
			CurrencyID: &currencyID,
			Value:      def.Rescale(inv.Totals.RetainedTax.Negate()).String(),
		},
		Item: &goblubl.Item{Description: &description},
	})
}

// stripRetainedAllowanceCharges drops the retained taxes from the tax
// categories of document allowances and charges (BG-20, BG-21).
func stripRetainedAllowanceCharges(out *goblubl.Invoice, retained []cbc.Code) {
	for i := range out.AllowanceCharge {
		var kept []*goblubl.TaxCategory
		for _, category := range out.AllowanceCharge[i].TaxCategory {
			if category.TaxScheme != nil && slices.Contains(retained, cbc.Code(category.TaxScheme.ID.Value)) {
				continue
			}
			kept = append(kept, category)
		}
		out.AllowanceCharge[i].TaxCategory = kept
	}
}

// setRetainedLineCategories writes the category of the first tax that is not
// retained (BG-30), in place of a retained first tax.
func setRetainedLineCategories(inv *bill.Invoice, out *goblubl.Invoice, retained []cbc.Code) {
	for i := range out.InvoiceLines {
		item := out.InvoiceLines[i].Item
		taxes := inv.Lines[i].Taxes
		first := slices.IndexFunc(taxes, func(combo *tax.Combo) bool {
			return !slices.Contains(retained, combo.Category)
		})
		if item == nil || first <= 0 {
			continue
		}
		// As the base export builds BT-151 and BT-152 from the first tax.
		combo := taxes[first]
		category := &goblubl.ClassifiedTaxCategory{
			TaxScheme: &goblubl.TaxScheme{ID: goblubl.IDType{Value: combo.Category.String()}},
		}
		if rate := combo.Ext.Get(untdid.ExtKeyTaxCategory).String(); rate != "" {
			category.ID = &goblubl.IDType{Value: rate}
		}
		if combo.Percent != nil {
			p := combo.Percent.StringWithoutSymbol()
			category.Percent = &p
		} else if category.ID == nil || category.ID.Value != en16931.TaxCategoryOutsideScope.String() {
			p := "0"
			category.Percent = &p
		}
		item.ClassifiedTaxCategory = category
	}
}

// importWithholdings restores the withholdings as IRPF taxes, or keeps the
// declared totals under bypass when no place fits or totals disagree (BG-ES-4).
func importWithholdings(in *goblubl.Invoice, inv *bill.Invoice) {
	if len(in.WithholdingTaxTotal) == 0 {
		return
	}
	var subtotals []goblubl.TaxSubtotal
	for _, withholding := range in.WithholdingTaxTotal {
		subtotals = append(subtotals, withholding.TaxSubtotal...)
	}

	// BT-114 takes part in the calculation.
	if rounding := parseOptAmount(in.LegalMonetaryTotal.PayableRoundingAmount, 0); rounding != nil && !rounding.IsZero() {
		if inv.Totals == nil {
			inv.Totals = new(bill.Totals)
		}
		inv.Totals.Rounding = rounding
	}
	if err := inv.Calculate(); err != nil {
		return
	}

	declared, declaredLines := declaredTotals(in, inv)

	if placements, ok := planWithholdings(subtotals, inv); ok {
		placeWithholdings(placements)
		if err := inv.Calculate(); err == nil && totalsAgree(inv, declared, declaredLines) {
			return
		}
		// Each set is a target once, and Calculate keeps the order of a set, so
		// the combo placed on it is still its last.
		for _, placement := range placements {
			for _, set := range placement.sets {
				*set = (*set)[:len(*set)-1]
			}
		}
	}

	// This runs before the base import drops conflicting base quantities, so an
	// invoice with one and a withholding falls back to bypass.
	recordDeclaredTotals(inv, declared, declaredLines)
}

// declaredTotals returns the document and line totals the XML declares, the
// withholding included, and calculates the ones it leaves out.
func declaredTotals(in *goblubl.Invoice, inv *bill.Invoice) (*bill.Totals, []*num.Amount) {
	exp := inv.Currency.Def().Zero().Exp()
	lineTotals := declaredLineTotals(in, len(inv.Lines), exp)

	totals := new(bill.Totals)
	if inv.Totals != nil {
		*totals = *inv.Totals
	}
	declaredDocumentTotals(totals, in.LegalMonetaryTotal, exp)

	taxes := new(tax.Total)
	declaredTaxTotal(totals, taxes, in, inv.Currency, exp)
	declaredRetainedTotal(totals, taxes, in, exp)
	totals.Taxes = nil
	if len(taxes.Categories) > 0 {
		totals.Taxes = taxes
	}

	declaredAmountDue(totals, in.LegalMonetaryTotal.PayableAmount, exp)
	return totals, lineTotals
}

// declaredLineTotals reads the net amount of each line (BT-131).
func declaredLineTotals(in *goblubl.Invoice, count int, exp uint32) []*num.Amount {
	lineTotals := make([]*num.Amount, count)
	i := 0
	for _, line := range in.InvoiceLines {
		if line.Price == nil {
			continue
		}
		if i >= count {
			break
		}
		if v, ok := parseAmount(line.LineExtensionAmount); ok {
			v = v.RescaleUp(exp)
			lineTotals[i] = &v
		}
		i++
	}
	return lineTotals
}

// declaredDocumentTotals reads the document totals that are present (BG-22).
func declaredDocumentTotals(totals *bill.Totals, monetary goblubl.MonetaryTotal, exp uint32) {
	if v, ok := parseAmount(monetary.LineExtensionAmount); ok {
		totals.Sum = v.RescaleUp(exp)
	}
	if v, ok := parseAmount(monetary.TaxExclusiveAmount); ok {
		totals.Total = v.RescaleUp(exp)
	}
	if v, ok := parseAmount(monetary.TaxInclusiveAmount); ok {
		totals.TotalWithTax = v.RescaleUp(exp)
	}
	if v := parseOptAmount(monetary.AllowanceTotalAmount, exp); v != nil {
		totals.Discount = v
	}
	if v := parseOptAmount(monetary.ChargeTotalAmount, exp); v != nil {
		totals.Charge = v
	}
	if v := parseOptAmount(monetary.PrepaidAmount, exp); v != nil {
		totals.Advances = v
	}
	if v := parseOptAmount(monetary.PayableRoundingAmount, exp); v != nil {
		totals.Rounding = v
	}
}

// declaredTaxTotal reads the tax total (BT-110) and breakdown (BG-23), and sets
// a missing total with tax (BT-112) to the total without tax plus the tax.
func declaredTaxTotal(totals *bill.Totals, taxes *tax.Total, in *goblubl.Invoice, cur currency.Code, exp uint32) {
	for _, taxTotal := range in.TaxTotal {
		if id := taxTotal.TaxAmount.CurrencyID; id != nil && currency.Code(strings.TrimSpace(*id)) == cur {
			if v, ok := parseAmount(taxTotal.TaxAmount); ok {
				totals.Tax = v.RescaleUp(exp)
			}
			for _, subtotal := range taxTotal.TaxSubtotal {
				appendVATSubtotal(taxes, subtotal, exp)
			}
		}
	}
	if _, ok := parseAmount(in.LegalMonetaryTotal.TaxInclusiveAmount); !ok {
		totals.TotalWithTax = totals.Total.MatchPrecision(totals.Tax).Add(totals.Tax)
	}
}

// appendVATSubtotal adds a declared VAT, IGIC or IPSI subtotal to the
// breakdown (BG-23).
func appendVATSubtotal(taxes *tax.Total, subtotal goblubl.TaxSubtotal, exp uint32) {
	category := subtotal.TaxCategory
	if category.TaxScheme == nil {
		return
	}
	rate, ok := declaredRate(subtotal, exp)
	if !ok {
		return
	}
	code := cbc.Code(strings.TrimSpace(category.TaxScheme.ID.Value))
	if category.ID != nil && strings.TrimSpace(category.ID.Value) != "" {
		rate.Ext = rate.Ext.Set(untdid.ExtKeyTaxCategory, cbc.Code(strings.TrimSpace(category.ID.Value)))
	}
	if reason := category.TaxExemptionReasonCode; reason != nil && strings.TrimSpace(*reason) != "" {
		rate.Ext = rate.Ext.Set(cef.ExtKeyVATEX, cbc.Code(strings.TrimSpace(*reason)))
	}

	categoryTotal := taxes.Category(code)
	if categoryTotal == nil {
		categoryTotal = &tax.CategoryTotal{Code: code}
		taxes.Categories = append(taxes.Categories, categoryTotal)
	}
	categoryTotal.Rates = append(categoryTotal.Rates, rate)
	categoryTotal.Amount = categoryTotal.Amount.MatchPrecision(rate.Amount).Add(rate.Amount)
	taxes.Sum = taxes.Sum.MatchPrecision(rate.Amount).Add(rate.Amount)
}

// declaredRetainedTotal reads the withholding total and adds its subtotals to
// the breakdown as IRPF (BG-ES-4, BT-ES-17).
func declaredRetainedTotal(totals *bill.Totals, taxes *tax.Total, in *goblubl.Invoice, exp uint32) {
	sum := num.MakeAmount(0, exp)
	found := false
	for _, withholding := range in.WithholdingTaxTotal {
		if v, ok := parseAmount(withholding.TaxAmount); ok {
			sum = sum.Add(v.RescaleUp(exp))
			found = true
		}
		for _, subtotal := range withholding.TaxSubtotal {
			appendWithholdingSubtotal(taxes, subtotal, exp)
		}
	}
	switch {
	case found:
		totals.RetainedTax = &sum
	case taxes.Retained != nil:
		retained := *taxes.Retained
		totals.RetainedTax = &retained
	default:
		totals.RetainedTax = nil
	}
}

// appendWithholdingSubtotal adds a declared withholding subtotal to the
// breakdown as a retained IRPF rate (BT-ES-18 to BT-ES-21).
func appendWithholdingSubtotal(taxes *tax.Total, subtotal goblubl.TaxSubtotal, exp uint32) {
	rate, ok := declaredRate(subtotal, exp)
	if !ok {
		return
	}
	if code := taxTypeCode(subtotal.TaxCategory); code != cbc.CodeEmpty {
		rate.Ext = rate.Ext.Set(addon.ExtKeyWithholding, code)
	}

	categoryTotal := taxes.Category(es.TaxCategoryIRPF)
	if categoryTotal == nil {
		categoryTotal = &tax.CategoryTotal{Code: es.TaxCategoryIRPF, Retained: true}
		taxes.Categories = append(taxes.Categories, categoryTotal)
	}
	categoryTotal.Rates = append(categoryTotal.Rates, rate)
	categoryTotal.Amount = categoryTotal.Amount.MatchPrecision(rate.Amount).Add(rate.Amount)
	retained := categoryTotal.Amount
	taxes.Retained = &retained
}

// declaredRate reads the base, amount and percent of a subtotal, or reports
// that the base or the amount is missing (BT-116, BT-117, BT-119).
func declaredRate(subtotal goblubl.TaxSubtotal, exp uint32) (*tax.RateTotal, bool) {
	base, baseOK := parseAmount(subtotal.TaxableAmount)
	amount, amountOK := parseAmount(subtotal.TaxAmount)
	if !baseOK || !amountOK {
		return nil, false
	}
	return &tax.RateTotal{
		Base:    base.RescaleUp(exp),
		Amount:  amount.RescaleUp(exp),
		Percent: parsePercent(subtotal.TaxCategory.Percent),
	}, true
}

// declaredAmountDue sets the payable amount, net of withholding and rounding,
// and reads BT-115 as the amount due with advances, or as payable without.
func declaredAmountDue(totals *bill.Totals, payableAmount *goblubl.Amount, exp uint32) {
	payable := totals.TotalWithTax
	if totals.RetainedTax != nil {
		payable = payable.Subtract(*totals.RetainedTax)
	}
	if totals.Rounding != nil {
		payable = payable.Add(*totals.Rounding)
	}
	totals.Payable = payable
	totals.Due = nil

	declared := parseOptAmount(payableAmount, exp)
	switch {
	case declared != nil && totals.Advances != nil:
		totals.Due = declared
	case declared != nil:
		totals.Payable = *declared
	case totals.Advances != nil:
		due := totals.Payable.Subtract(*totals.Advances)
		totals.Due = &due
	}
}

// planWithholdings decides where the IRPF of each withholding subtotal goes,
// and fails when a base has no target or two subtotals share one (BT-ES-18).
func planWithholdings(subtotals []goblubl.TaxSubtotal, inv *bill.Invoice) ([]withholdingPlacement, bool) {
	var sets []*tax.Set
	for _, line := range inv.Lines {
		sets = append(sets, &line.Taxes)
	}
	lineSets := sets[:len(inv.Lines):len(inv.Lines)] // the lines come first
	for _, discount := range inv.Discounts {
		sets = append(sets, &discount.Taxes)
	}
	for _, charge := range inv.Charges {
		sets = append(sets, &charge.Taxes)
	}

	used := make(map[*tax.Set]bool)
	placements := make([]withholdingPlacement, 0, len(subtotals))
	for _, subtotal := range subtotals {
		base, ok := parseAmount(subtotal.TaxableAmount)
		if !ok {
			return nil, false
		}
		targets, ok := withholdingTargets(inv, base, sets, lineSets)
		if !ok {
			return nil, false
		}
		for _, set := range targets {
			if used[set] {
				return nil, false
			}
			used[set] = true
		}

		combo := &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Percent:  parsePercent(subtotal.TaxCategory.Percent),
		}
		if code := taxTypeCode(subtotal.TaxCategory); code != cbc.CodeEmpty {
			combo.Ext = combo.Ext.Set(addon.ExtKeyWithholding, code)
		}
		placements = append(placements, withholdingPlacement{sets: targets, combo: combo})
	}
	return placements, true
}

// withholdingTargets returns the tax sets of the one line, every line, or every
// line, discount and charge whose total is the base, in that order (BT-ES-18).
func withholdingTargets(inv *bill.Invoice, base num.Amount, sets, lineSets []*tax.Set) ([]*tax.Set, bool) {
	var matches []int
	for i, line := range inv.Lines {
		if line.Total.Equals(base) {
			matches = append(matches, i)
		}
	}
	hasTotals := inv.Totals != nil && len(inv.Lines) > 0
	switch {
	case len(matches) == 1:
		return lineSets[matches[0] : matches[0]+1], true
	case hasTotals && inv.Totals.Sum.Equals(base):
		return lineSets, true
	case hasTotals && inv.Totals.Total.Equals(base):
		// The export does not write the retained tax of a document discount
		// or charge, so the base is the only sign of it.
		return sets, true
	}
	return nil, false
}

// placeWithholdings appends a copy of each placement's IRPF combo to every
// one of its tax sets (BT-ES-21).
func placeWithholdings(placements []withholdingPlacement) {
	for _, placement := range placements {
		for _, set := range placement.sets {
			combo := *placement.combo
			if placement.combo.Percent != nil {
				percent := *placement.combo.Percent
				combo.Percent = &percent
			}
			*set = append(*set, &combo)
		}
	}
}

// totalsAgree reports whether the calculated line totals and document totals
// match the declared ones, the retained total included.
func totalsAgree(inv *bill.Invoice, declared *bill.Totals, declaredLines []*num.Amount) bool {
	for i, lineTotal := range declaredLines {
		if lineTotal != nil && !lineTotal.Equals(*inv.Lines[i].Total) {
			return false
		}
	}
	calculated := inv.Totals
	optEq := func(a, b *num.Amount) bool {
		av, bv := num.AmountZero, num.AmountZero
		if a != nil {
			av = *a
		}
		if b != nil {
			bv = *b
		}
		return av.Equals(bv)
	}
	return calculated.Sum.Equals(declared.Sum) &&
		calculated.Total.Equals(declared.Total) &&
		calculated.TotalWithTax.Equals(declared.TotalWithTax) &&
		calculated.Tax.Equals(declared.Tax) &&
		amountDue(calculated).Equals(amountDue(declared)) &&
		optEq(calculated.Discount, declared.Discount) &&
		optEq(calculated.Charge, declared.Charge) &&
		optEq(calculated.Advances, declared.Advances) &&
		optEq(calculated.RetainedTax, declared.RetainedTax)
}

// amountDue returns what is left to pay after the advances (BT-115).
func amountDue(t *bill.Totals) num.Amount {
	if t.Due != nil {
		return *t.Due
	}
	return t.Payable
}

// recordDeclaredTotals records the declared line totals and document totals,
// with the withholding in them and on no line, under the bypass tag (BG-ES-4).
func recordDeclaredTotals(inv *bill.Invoice, declared *bill.Totals, declaredLines []*num.Amount) {
	for i, lineTotal := range declaredLines {
		if lineTotal != nil {
			inv.Lines[i].Total = lineTotal
		}
	}
	inv.Totals = declared
	if inv.Payment != nil && inv.Payment.Terms != nil {
		inv.Payment.Terms.CalculateDues(inv.Currency.Def().Zero(), amountDue(declared))
	}
	addTag(inv, tax.TagBypass)
}
