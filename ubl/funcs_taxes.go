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

// Tax category codes of list L4 not defined by the en16931 addon.
const (
	taxCategoryNational       cbc.Code = "N"
	taxCategoryTravelAgencies cbc.Code = "D"
	taxCategoryUsedGoods      cbc.Code = "F"
)

// localTaxKeys maps the IGIC and IPSI categories other than L and M back to
// their GOBL keys. D and F are exempt margin schemes.
var localTaxKeys = map[cbc.Code]cbc.Key{
	en16931.TaxCategoryZero:          tax.KeyZero,
	en16931.TaxCategoryExempt:        tax.KeyExempt,
	en16931.TaxCategoryReverseCharge: tax.KeyReverseCharge,
	en16931.TaxCategoryExport:        tax.KeyExport,
	en16931.TaxCategoryOutsideScope:  tax.KeyOutsideScope,
	taxCategoryTravelAgencies:        tax.KeyExempt,
	taxCategoryUsedGoods:             tax.KeyExempt,
}

// exportTaxes moves withholdings out of the VAT breakdown and completes it
// before writing IGIC and IPSI as VAT and merging subtotals, as the first two
// steps find the subtotal of each rate by position.
func exportTaxes(inv *bill.Invoice, out *goblubl.Invoice) {
	exportWithholdings(inv, out)
	exportTaxBreakdown(inv, out)
	exportLineExemptions(inv, out)
	exportChargeExemptions(inv, out)
	exportTaxSchemes(out)
	mergeTaxSubtotals(out)
}

// exportTaxBreakdown writes on each subtotal the exemption reason that matches
// its code (BT-120, BT-121), and adds the equivalence surcharge of a rate as a
// second subtotal in category N on the same base (BR-ES-N-2).
func exportTaxBreakdown(inv *bill.Invoice, out *goblubl.Invoice) {
	if inv.Totals == nil || inv.Totals.Taxes == nil || len(out.TaxTotal) == 0 {
		return
	}
	// The subtotals left after the withholdings are one per rate that is not
	// retained, in the order of the totals.
	subtotals := out.TaxTotal[0].TaxSubtotal
	var result []goblubl.TaxSubtotal
	i := 0
	for _, category := range inv.Totals.Taxes.Categories {
		if category.Retained {
			continue
		}
		for _, rate := range category.Rates {
			if i >= len(subtotals) {
				return
			}
			subtotal := subtotals[i]
			i++
			subtotal.TaxCategory.TaxExemptionReason = nil
			if n := exemptionNote(inv, category.Code, rate.Percent, rate.Ext); n != nil {
				reason := n.Text
				subtotal.TaxCategory.TaxExemptionReason = &reason
			}
			result = append(result, subtotal)
			if rate.Surcharge != nil {
				result = append(result, surchargeSubtotal(subtotal, rate.Surcharge, inv.Currency))
			}
		}
	}
	out.TaxTotal[0].TaxSubtotal = result
}

func surchargeSubtotal(vat goblubl.TaxSubtotal, s *tax.RateTotalSurcharge, cur currency.Code) goblubl.TaxSubtotal {
	percent := s.Percent.StringWithoutSymbol()
	category := goblubl.TaxCategory{
		ID:      &goblubl.IDType{Value: taxCategoryNational.String()},
		Percent: &percent,
	}
	if vat.TaxCategory.TaxScheme != nil {
		scheme := *vat.TaxCategory.TaxScheme
		category.TaxScheme = &scheme
	}
	return goblubl.TaxSubtotal{
		TaxableAmount: vat.TaxableAmount,
		TaxAmount: goblubl.Amount{
			CurrencyID: vat.TaxAmount.CurrencyID,
			Value:      cur.Def().Rescale(s.Amount).String(),
		},
		TaxCategory: category,
	}
}

// exemptionNote returns the tax note with the exemption reason of a tax. Travel
// agencies and used goods also take an exempt note, whose key gives category E,
// unless it has no exemption code and can be the note of another exempt tax.
func exemptionNote(inv *bill.Invoice, cat cbc.Code, percent *num.Percentage, ext tax.Extensions) *tax.Note {
	code := ext.Get(untdid.ExtKeyTaxCategory)
	if inv.Tax == nil || code == cbc.CodeEmpty {
		return nil
	}
	if code == taxCategoryNational {
		// The surcharge and the taxes with an amount due have no reason (BR-ES-N-8,
		// BR-ES-N-9).
		if ext.Get(addon.ExtKeyRegime) != addon.RegimeEntityGroup || (percent != nil && !percent.IsZero()) {
			return nil
		}
		return singleTaxNote(inv.Tax.Notes, cat)
	}
	vatex := ext.Get(cef.ExtKeyVATEX)
	n := findTaxNote(inv.Tax.Notes, cat, code, vatex)
	if n != nil || !code.In(taxCategoryTravelAgencies, taxCategoryUsedGoods) {
		return n
	}
	n = findTaxNote(inv.Tax.Notes, cat, en16931.TaxCategoryExempt, vatex)
	if n != nil && n.Ext.Get(cef.ExtKeyVATEX) == cbc.CodeEmpty && hasOtherExemptTax(inv, cat, code) {
		return nil
	}
	return n
}

// singleTaxNote returns the exemption note of a group of entities with no tax due.
// Its taxes have one total whatever their keys, so with several notes none fits.
func singleTaxNote(notes []*tax.Note, cat cbc.Code) *tax.Note {
	var found *tax.Note
	for _, n := range notes {
		if n == nil || n.Category != cat || !n.Ext.Has(untdid.ExtKeyTaxCategory) {
			continue
		}
		if found != nil {
			return nil
		}
		found = n
	}
	return found
}

// hasOtherExemptTax reports whether the invoice has a tax that can take an exempt
// note in a category other than the code.
func hasOtherExemptTax(inv *bill.Invoice, cat, code cbc.Code) bool {
	if inv.Totals == nil {
		return false
	}
	total := inv.Totals.Taxes.Category(cat)
	return total != nil && slices.ContainsFunc(total.Rates, func(rate *tax.RateTotal) bool {
		other := rate.Ext.Get(untdid.ExtKeyTaxCategory)
		return other != code && other.In(en16931.TaxCategoryExempt, taxCategoryTravelAgencies, taxCategoryUsedGoods)
	})
}

// findTaxNote returns the note of a tax and category, preferring one with the
// same exemption code, and never one with another.
func findTaxNote(notes []*tax.Note, cat, code, vatex cbc.Code) *tax.Note {
	var found *tax.Note
	for _, n := range notes {
		if n == nil || n.Category != cat || n.Ext.Get(untdid.ExtKeyTaxCategory) != code {
			continue
		}
		switch n.Ext.Get(cef.ExtKeyVATEX) {
		case vatex:
			return n
		case cbc.CodeEmpty:
			if found == nil {
				found = n
			}
		}
	}
	return found
}

// exportLineExemptions writes the exemption code and reason of the tax of each
// line, as in its subtotal (BT-194, BT-195, EN 16931:2026).
func exportLineExemptions(inv *bill.Invoice, out *goblubl.Invoice) {
	for i := range out.InvoiceLines {
		item := out.InvoiceLines[i].Item
		if item == nil || item.ClassifiedTaxCategory == nil || i >= len(inv.Lines) {
			continue
		}
		combo := lineTaxCombo(inv.Lines[i].Taxes)
		if combo == nil {
			continue
		}
		category := item.ClassifiedTaxCategory
		if code := combo.Ext.Get(cef.ExtKeyVATEX); code != cbc.CodeEmpty {
			c := code.String()
			category.TaxExemptionReasonCode = &c
		}
		if n := exemptionNote(inv, combo.Category, combo.Percent, combo.Ext); n != nil {
			reason := n.Text
			category.TaxExemptionReason = &reason
		}
	}
}

// exportChargeExemptions writes the exemption reason of each document charge and
// discount, as in its subtotal (BT-173, BT-175, EN 16931:2026).
func exportChargeExemptions(inv *bill.Invoice, out *goblubl.Invoice) {
	// The base export writes the document charges first, then the discounts.
	var sets []tax.Set
	for _, c := range inv.Charges {
		sets = append(sets, c.Taxes)
	}
	for _, d := range inv.Discounts {
		sets = append(sets, d.Taxes)
	}
	for i, set := range sets {
		combo := lineTaxCombo(set)
		if combo == nil || len(out.AllowanceCharge[i].TaxCategory) == 0 {
			continue
		}
		category := out.AllowanceCharge[i].TaxCategory[0]
		category.TaxExemptionReason = nil
		if n := exemptionNote(inv, combo.Category, combo.Percent, combo.Ext); n != nil {
			reason := n.Text
			category.TaxExemptionReason = &reason
		}
	}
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
// discounts and charges, in place of VAT.
func importTaxSchemes(inv *bill.Invoice) {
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

// importLineTax restores IGIC or IPSI from the REGI qualifier, for the
// categories other than L and M, and the exemption code of the line (BT-195),
// in place of the one of its subtotal.
func importLineTax(line *bill.Line, item *goblubl.Item) {
	combo := lineTaxCombo(line.Taxes)
	if combo == nil {
		return
	}
	if item.AdditionalItemProperty != nil {
		for _, prop := range *item.AdditionalItemProperty {
			if strings.TrimSpace(prop.Name) != propRegime {
				continue
			}
			if len(prop.ValueQualifier) > 0 {
				switch strings.TrimSpace(prop.ValueQualifier[0]) {
				case taxQualifierIGIC:
					combo.Category = es.TaxCategoryIGIC
				case taxQualifierIPSI:
					combo.Category = es.TaxCategoryIPSI
				}
			}
			break
		}
	}
	if category := item.ClassifiedTaxCategory; category != nil && category.TaxExemptionReasonCode != nil {
		if code := strings.TrimSpace(*category.TaxExemptionReasonCode); code != "" {
			combo.Ext = combo.Ext.Set(cef.ExtKeyVATEX, cbc.Code(code))
		}
	}
}

// importChargeCombos gives each document charge and discount its own exemption
// code (BT-174, BT-176), and the tax and regime keys of the lines in its category,
// as Annex I has the regime keys on lines only (BT-161).
func importChargeCombos(in *goblubl.Invoice, inv *bill.Invoice) {
	// The base import makes one charge or discount of each cac:AllowanceCharge,
	// in order.
	charges, discounts := 0, 0
	for _, ac := range in.AllowanceCharge {
		var taxes tax.Set
		switch {
		case ac.ChargeIndicator && charges < len(inv.Charges):
			taxes = inv.Charges[charges].Taxes
			charges++
		case !ac.ChargeIndicator && discounts < len(inv.Discounts):
			taxes = inv.Discounts[discounts].Taxes
			discounts++
		}
		combo := lineTaxCombo(taxes)
		if combo == nil || len(ac.TaxCategory) == 0 {
			continue
		}
		if reason := ac.TaxCategory[0].TaxExemptionReasonCode; reason != nil {
			if code := strings.TrimSpace(*reason); code != "" {
				combo.Ext = combo.Ext.Set(cef.ExtKeyVATEX, cbc.Code(code))
			}
		}
		category, regime, additional := categoryLinesTax(inv, combo.Ext.Get(untdid.ExtKeyTaxCategory))
		if combo.Category == tax.CategoryVAT {
			combo.Category = category
		}
		if regime != cbc.CodeEmpty {
			combo.Ext = combo.Ext.Set(addon.ExtKeyRegime, regime).Set(addon.ExtKeyRegimeAdditional, additional)
		}
	}
}

// categoryLinesTax returns the tax and regime keys that the lines in a category
// share, or VAT and no key when they differ. GOBL rounds the tax of each set of
// keys apart, so with other keys the totals could be a cent off.
func categoryLinesTax(inv *bill.Invoice, code cbc.Code) (category, regime, additional cbc.Code) {
	for _, line := range inv.Lines {
		combo := lineTaxCombo(line.Taxes)
		if combo == nil || combo.Ext.Get(untdid.ExtKeyTaxCategory) != code {
			continue
		}
		key, second := combo.Ext.Get(addon.ExtKeyRegime), combo.Ext.Get(addon.ExtKeyRegimeAdditional)
		switch {
		case category == cbc.CodeEmpty:
			category, regime, additional = combo.Category, key, second
		case category != combo.Category:
			return tax.CategoryVAT, cbc.CodeEmpty, cbc.CodeEmpty
		case regime != key:
			regime = cbc.CodeEmpty
		case additional != second:
			additional = cbc.CodeEmpty
		}
	}
	if category == cbc.CodeEmpty {
		return tax.CategoryVAT, cbc.CodeEmpty, cbc.CodeEmpty
	}
	return category, regime, additional
}

// importTaxBreakdown restores the keys, surcharges and notes that the categories
// of list L4 stand for, once the lines have their taxes.
func importTaxBreakdown(in *goblubl.Invoice, inv *bill.Invoice) {
	importChargeCombos(in, inv)
	sets := taxSets(inv)
	for _, set := range sets {
		for _, tc := range set {
			importTaxKey(tc)
		}
	}
	importSurcharges(in, sets)
	importTaxNotes(in, inv, sets)
}

// importTaxKey sets the key of an IGIC or IPSI category other than L and M, of the
// margin schemes D and F, which are exempt, and of a group of entities with no tax
// due, whose UBL does not say why.
func importTaxKey(tc *tax.Combo) {
	if tc.Key != cbc.KeyEmpty {
		return
	}
	// The base import drops the rate of 0% of category N.
	if tc.Percent == nil && tc.Ext.Get(addon.ExtKeyRegime) == addon.RegimeEntityGroup {
		zero := num.PercentageZero
		tc.Key, tc.Percent = tax.KeyZero, &zero
		return
	}
	cat := tc.Ext.Get(untdid.ExtKeyTaxCategory)
	switch tc.Category {
	case tax.CategoryVAT:
		if cat.In(taxCategoryTravelAgencies, taxCategoryUsedGoods) {
			tc.Key = tax.KeyExempt
		}
	case es.TaxCategoryIGIC, es.TaxCategoryIPSI:
		if key, ok := localTaxKeys[cat]; ok {
			tc.Key = key
		}
	}
}

// importSurcharges restores the equivalence surcharge of the taxes in category
// N from the other N subtotal on the same base (BR-ES-N-2). The group of entities
// is in category N too, but has no surcharge.
func importSurcharges(in *goblubl.Invoice, sets []tax.Set) {
	// The N rates on the lines, and whether they have a surcharge.
	rates := make(map[string]bool)
	for _, tc := range nationalCombos(sets) {
		key := percentKey(*tc.Percent)
		rates[key] = rates[key] || tc.Ext.Get(addon.ExtKeyRegime) != addon.RegimeEntityGroup
	}
	surcharges := make(map[string]num.Percentage)
	for _, tt := range in.TaxTotal {
		for vat, s := range surchargePairs(tt.TaxSubtotal, rates) {
			surcharges[vat] = s
		}
	}
	for _, tc := range nationalCombos(sets) {
		if tc.Surcharge != nil || tc.Ext.Get(addon.ExtKeyRegime) == addon.RegimeEntityGroup {
			continue
		}
		if s, ok := surcharges[percentKey(*tc.Percent)]; ok {
			tc.Surcharge = &s
		}
	}
}

// nationalCombos returns the taxes in category N that have a percent.
func nationalCombos(sets []tax.Set) []*tax.Combo {
	var combos []*tax.Combo
	for _, set := range sets {
		for _, tc := range set {
			if tc.Percent != nil && tc.Ext.Get(untdid.ExtKeyTaxCategory) == taxCategoryNational {
				combos = append(combos, tc)
			}
		}
	}
	return combos
}

// surchargePairs returns the surcharge of each VAT rate, from the N subtotals. A
// subtotal whose rate is not on the lines is a surcharge, on the same base as its
// VAT rate. When several rates have the same base, the highest rate has the
// highest surcharge, as in BR-ES-N-5: 21 with 5.2, and 10 with 1.4.
func surchargePairs(subtotals []goblubl.TaxSubtotal, rates map[string]bool) map[string]num.Percentage {
	vats := make(map[string][]num.Percentage)
	surcharges := make(map[string][]num.Percentage)
	for _, st := range subtotals {
		category := st.TaxCategory
		if category.ID == nil || cbc.Code(strings.TrimSpace(category.ID.Value)) != taxCategoryNational {
			continue
		}
		base, ok := parseAmount(st.TaxableAmount)
		percent := parsePercent(category.Percent)
		if !ok || percent == nil {
			continue
		}
		key := base.MinimalString()
		if hasSurcharge, isRate := rates[percentKey(*percent)]; !isRate {
			surcharges[key] = append(surcharges[key], *percent)
		} else if hasSurcharge {
			vats[key] = append(vats[key], *percent)
		}
	}
	highestFirst := func(a, b num.Percentage) int { return b.Compare(a) }
	pairs := make(map[string]num.Percentage)
	for base, list := range vats {
		slices.SortFunc(list, highestFirst)
		slices.SortFunc(surcharges[base], highestFirst)
		for i, s := range surcharges[base] {
			if i < len(list) {
				pairs[percentKey(list[i])] = s
			}
		}
	}
	return pairs
}

// importTaxNotes sets the exemption code and the tax of the notes the base import
// reads from the breakdown (BT-120, BT-121, EN 16931:2026). It also writes IGIC
// and IPSI in the subtotals, which the withholdings read later.
func importTaxNotes(in *goblubl.Invoice, inv *bill.Invoice, sets []tax.Set) {
	var notes []*tax.Note
	if inv.Tax != nil {
		notes = inv.Tax.Notes
	}
	// The base import reads one note per subtotal with a reason, in order.
	n := 0
	for i := range in.TaxTotal {
		for j := range in.TaxTotal[i].TaxSubtotal {
			category := &in.TaxTotal[i].TaxSubtotal[j].TaxCategory
			if category.ID == nil || category.TaxScheme == nil {
				continue
			}
			code := subtotalTax(*category, sets)
			if strings.TrimSpace(category.TaxScheme.ID.Value) == goblubl.TaxSchemeVAT {
				category.TaxScheme.ID.Value = code.String()
			}
			if category.TaxExemptionReason == nil || *category.TaxExemptionReason == "" || n >= len(notes) {
				continue
			}
			note := notes[n]
			n++
			note.Category = code
			if category.TaxExemptionReasonCode != nil {
				if vatex := strings.TrimSpace(*category.TaxExemptionReasonCode); vatex != "" {
					note.Ext = note.Ext.Set(cef.ExtKeyVATEX, cbc.Code(vatex))
				}
			}
		}
	}
}

// subtotalTax returns the tax of a breakdown row written as VAT: IGIC or
// IPSI for L and M, or for another category that only their taxes use.
func subtotalTax(category goblubl.TaxCategory, sets []tax.Set) cbc.Code {
	code := cbc.Code(strings.TrimSpace(category.ID.Value))
	switch code {
	case en16931.TaxCategoryIGIC:
		return es.TaxCategoryIGIC
	case en16931.TaxCategoryIPSI:
		return es.TaxCategoryIPSI
	}
	scheme := cbc.Code(strings.TrimSpace(category.TaxScheme.ID.Value))
	if scheme != cbc.Code(goblubl.TaxSchemeVAT) {
		return scheme
	}
	var vatex cbc.Code
	if category.TaxExemptionReasonCode != nil {
		vatex = cbc.Code(strings.TrimSpace(*category.TaxExemptionReasonCode))
	}
	found := scheme
	for _, set := range sets {
		for _, tc := range set {
			if tc.Ext.Get(untdid.ExtKeyTaxCategory) != code ||
				(vatex != cbc.CodeEmpty && tc.Ext.Get(cef.ExtKeyVATEX) != vatex) {
				continue
			}
			switch tc.Category {
			case tax.CategoryVAT:
				return tax.CategoryVAT
			case es.TaxCategoryIGIC, es.TaxCategoryIPSI:
				found = tc.Category
			}
		}
	}
	return found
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

func percentKey(p num.Percentage) string {
	return p.Amount().MinimalString()
}
