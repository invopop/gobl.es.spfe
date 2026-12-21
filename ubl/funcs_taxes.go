package ubl

import (
	"strings"

	"github.com/invopop/gobl.es.spfe/addon"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/tax"
)

// exportTaxes moves withholdings out of the VAT breakdown and writes IGIC and
// IPSI as VAT before merging subtotals, as the first step finds the subtotal of
// each rate by position.
func exportTaxes(inv *bill.Invoice, out *goblubl.Invoice) {
	exportWithholdings(inv, out)
	exportTaxSchemes(out)
	mergeTaxSubtotals(out)
}

// exportTaxSchemes writes VAT as the tax scheme of IGIC and IPSI, in place of
// their own codes, keeping categories L and M (BT-118, SPFE-LIST-09).
func exportTaxSchemes(out *goblubl.Invoice) {
	for i := range out.TaxTotal {
		for j := range out.TaxTotal[i].TaxSubtotal {
			setVATScheme(out.TaxTotal[i].TaxSubtotal[j].TaxCategory.TaxScheme)
		}
	}
	for i := range out.InvoiceLines {
		if it := out.InvoiceLines[i].Item; it != nil && it.ClassifiedTaxCategory != nil {
			setVATScheme(it.ClassifiedTaxCategory.TaxScheme)
		}
	}
	for i := range out.AllowanceCharge {
		for _, tc := range out.AllowanceCharge[i].TaxCategory {
			setVATScheme(tc.TaxScheme)
		}
	}
}

func setVATScheme(ts *goblubl.TaxScheme) {
	if ts != nil && (ts.ID.Value == string(es.TaxCategoryIGIC) || ts.ID.Value == string(es.TaxCategoryIPSI)) {
		ts.ID.Value = goblubl.TaxSchemeVAT
	}
}

// mergeTaxSubtotals merges the VAT subtotals that differ only in the regime
// key, summing their amounts (BG-23, BR-CO-18).
func mergeTaxSubtotals(out *goblubl.Invoice) {
	type categoryKey struct {
		id, percent, reasonCode, reason, scheme string
	}
	for i := range out.TaxTotal {
		var merged []goblubl.TaxSubtotal
		index := make(map[categoryKey]int)
		for _, subtotal := range out.TaxTotal[i].TaxSubtotal {
			category := subtotal.TaxCategory
			var key categoryKey
			if category.ID != nil {
				key.id = category.ID.Value
			}
			if p := parsePercent(category.Percent); p != nil {
				key.percent = p.Amount().MinimalString()
			} else if category.Percent != nil {
				key.percent = *category.Percent
			}
			if category.TaxExemptionReasonCode != nil {
				key.reasonCode = *category.TaxExemptionReasonCode
			}
			if category.TaxExemptionReason != nil {
				key.reason = *category.TaxExemptionReason
			}
			if category.TaxScheme != nil {
				key.scheme = category.TaxScheme.ID.Value
			}
			j, ok := index[key]
			if !ok {
				index[key] = len(merged)
				merged = append(merged, subtotal)
				continue
			}
			first := &merged[j]
			first.TaxableAmount.Value = sumAmounts(first.TaxableAmount.Value, subtotal.TaxableAmount.Value)
			first.TaxAmount.Value = sumAmounts(first.TaxAmount.Value, subtotal.TaxAmount.Value)
		}
		out.TaxTotal[i].TaxSubtotal = merged
	}
}

func sumAmounts(a, b string) string {
	x, _ := num.AmountFromString(a)
	y, _ := num.AmountFromString(b)
	return x.MatchPrecision(y).Add(y).String()
}

// exportChargeTaxes adds the tax detail of each document charge with a tax type
// (BG-ES-2).
func exportChargeTaxes(inv *bill.Invoice, out *goblubl.Invoice) {
	// The base export writes the document charges first, in order.
	for i, charge := range inv.Charges {
		code := charge.Ext.Get(addon.ExtKeyChargeTax)
		if code == cbc.CodeEmpty {
			continue
		}
		ac := &out.AllowanceCharge[i]
		subtotal := goblubl.ChargeTaxSubtotal{
			TaxAmount: ac.Amount,
			TaxCategory: goblubl.TaxCategory{
				TaxScheme: &goblubl.TaxScheme{TaxTypeCode: &goblubl.IDType{Value: code.String()}},
			},
		}
		if charge.Percent != nil && ac.BaseAmount != nil {
			base := *ac.BaseAmount
			percent := charge.Percent.StringWithoutSymbol()
			subtotal.TaxableAmount = &base
			subtotal.TaxCategory.Percent = &percent
		}
		ac.TaxTotal = &goblubl.ChargeTaxTotal{
			TaxAmount:   ac.Amount,
			TaxSubtotal: []goblubl.ChargeTaxSubtotal{subtotal},
		}
	}
}

// importTaxSchemes restores IGIC and IPSI from categories L and M on lines,
// discounts and charges, in place of VAT. It also writes them in the subtotals,
// which the withholdings read later.
func importTaxSchemes(in *goblubl.Invoice, inv *bill.Invoice) {
	for i := range in.TaxTotal {
		for j := range in.TaxTotal[i].TaxSubtotal {
			category := &in.TaxTotal[i].TaxSubtotal[j].TaxCategory
			if category.ID == nil || category.TaxScheme == nil {
				continue
			}
			switch cbc.Code(strings.TrimSpace(category.ID.Value)) {
			case en16931.TaxCategoryIGIC:
				category.TaxScheme.ID.Value = es.TaxCategoryIGIC.String()
			case en16931.TaxCategoryIPSI:
				category.TaxScheme.ID.Value = es.TaxCategoryIPSI.String()
			}
		}
	}
	for _, set := range taxSets(inv) {
		for _, tc := range set {
			switch tc.Ext.Get(untdid.ExtKeyTaxCategory) {
			case en16931.TaxCategoryIGIC:
				tc.Category = es.TaxCategoryIGIC
			case en16931.TaxCategoryIPSI:
				tc.Category = es.TaxCategoryIPSI
			}
		}
	}
}

// importChargeTaxes reads the tax type, base and percent of each document charge
// (BG-ES-2). When the last two do not give its amount, the invoice is kept as sent
// under the bypass tag.
func importChargeTaxes(in *goblubl.Invoice, inv *bill.Invoice) {
	// The base import makes one charge of each cac:AllowanceCharge that is a
	// charge, in order.
	i := 0
	for _, ac := range in.AllowanceCharge {
		if !ac.ChargeIndicator {
			continue
		}
		if i >= len(inv.Charges) {
			break
		}
		charge := inv.Charges[i]
		i++
		if ac.TaxTotal == nil || len(ac.TaxTotal.TaxSubtotal) == 0 {
			continue
		}
		subtotal := ac.TaxTotal.TaxSubtotal[0]
		if code := taxTypeCode(subtotal.TaxCategory); code != cbc.CodeEmpty {
			charge.Ext = charge.Ext.Set(addon.ExtKeyChargeTax, code)
		}
		if charge.Percent != nil || subtotal.TaxableAmount == nil {
			continue
		}
		base, ok := parseAmount(*subtotal.TaxableAmount)
		percent := parsePercent(subtotal.TaxCategory.Percent)
		def := inv.Currency.Def()
		if !ok || percent == nil || def == nil {
			continue
		}
		// Calculate rounds the amount to the decimals of the base, so give it those
		// of the currency.
		base = base.RescaleUp(def.Subunits)
		amount := charge.Amount.RescaleUp(def.Subunits)
		if !percent.Of(base).Rescale(amount.Exp()).Equals(amount) {
			// Calculate would change the amount, so get the totals before.
			if err := calculateImported(in, inv); err != nil {
				continue
			}
			addTag(inv, tax.TagBypass)
		}
		charge.Base = &base
		charge.Percent = percent
	}
}

// lineTaxCombo returns the first VAT, IGIC or IPSI tax of a line, or of a
// document charge or discount.
func lineTaxCombo(taxes tax.Set) *tax.Combo {
	for _, tc := range taxes {
		switch tc.Category {
		case tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI:
			return tc
		}
	}
	return nil
}

func taxSets(inv *bill.Invoice) []tax.Set {
	var sets []tax.Set
	for _, line := range inv.Lines {
		sets = append(sets, line.Taxes)
	}
	for _, d := range inv.Discounts {
		sets = append(sets, d.Taxes)
	}
	for _, c := range inv.Charges {
		sets = append(sets, c.Taxes)
	}
	return sets
}

func taxTypeCode(category goblubl.TaxCategory) cbc.Code {
	scheme := category.TaxScheme
	if scheme == nil || scheme.TaxTypeCode == nil {
		return cbc.CodeEmpty
	}
	return cbc.Code(strings.TrimSpace(scheme.TaxTypeCode.Value))
}
