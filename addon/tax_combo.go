package addon

import (
	"fmt"
	"strings"

	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// EN 16931:2026 tax category codes of list L4 not yet in the base EN 16931
// addon.
const (
	taxCategoryNational       cbc.Code = "N" // National VAT regimes
	taxCategoryTravelAgencies cbc.Code = "D" // Travel agencies special regime
	taxCategoryUsedGoods      cbc.Code = "F" // Used goods, art, antiques, collectibles
)

// Exemption codes of the categories that have only one.
const (
	vatexReverseCharge cbc.Code = "VATEX-EU-AE"
	vatexUsedGoods     cbc.Code = "VATEX-EU-F" // BR-ES-F-7
)

// taxCategoryListL4 lists the VAT, IGIC and IPSI categories of Annex I list L4,
// which has no intra-community (K).
var taxCategoryListL4 = []cbc.Code{
	en16931.TaxCategoryStandard,      // S
	en16931.TaxCategoryZero,          // Z
	en16931.TaxCategoryExempt,        // E
	en16931.TaxCategoryReverseCharge, // AE
	en16931.TaxCategoryOutsideScope,  // O
	en16931.TaxCategoryExport,        // G
	en16931.TaxCategoryIGIC,          // L
	en16931.TaxCategoryIPSI,          // M
	taxCategoryNational,              // N
	taxCategoryTravelAgencies,        // D
	taxCategoryUsedGoods,             // F
}

// Allowed regime keys per tax category (untdid-tax-category -> es-spfe-regime).
var (
	// VAT (BR-ES-IVA-CR-1 to BR-ES-IVA-CR-9).
	regimeTableVAT = map[cbc.Code][]cbc.Code{
		en16931.TaxCategoryStandard:      {RegimeGeneral, RegimeCashBasis, RegimeTravelAgencyIntermed, RegimeBusinessPremisesRental, RegimePendingPublicWorks, RegimePendingSuccessive},
		en16931.TaxCategoryZero:          {RegimeGeneral, RegimeCashBasis, RegimeTravelAgencyIntermed},
		en16931.TaxCategoryExempt:        {RegimeGeneral, RegimeInvestmentGold, RegimeCashBasis, RegimeTravelAgencyIntermed},
		en16931.TaxCategoryReverseCharge: {RegimeGeneral, RegimeInvestmentGold},
		en16931.TaxCategoryOutsideScope:  {RegimeGeneral, RegimeOtherIndirectTax, RegimeTravelAgencyIntermed},
		en16931.TaxCategoryExport:        {RegimeExport},
		taxCategoryNational:              {RegimeGeneral, RegimeEntityGroup},
		taxCategoryTravelAgencies:        {RegimeTravelAgencies},
		taxCategoryUsedGoods:             {RegimeUsedGoods},
	}

	// IGIC (BR-ES-IGIC-CR-1 to BR-ES-IGIC-CR-9).
	regimeTableIGIC = map[cbc.Code][]cbc.Code{
		en16931.TaxCategoryIGIC:          {RegimeGeneral, RegimeCashBasis, RegimeTravelAgencyIntermed, RegimeBusinessPremisesRental, RegimePendingPublicWorks, RegimePendingSuccessive},
		en16931.TaxCategoryZero:          {RegimeGeneral, RegimeCashBasis, RegimeTravelAgencyIntermed},
		en16931.TaxCategoryExempt:        {RegimeGeneral, RegimeInvestmentGold, RegimeCashBasis, RegimeTravelAgencyIntermed, RegimeRetailTrader, RegimeSmallBusiness, RegimeExemptDomestic},
		en16931.TaxCategoryReverseCharge: {RegimeGeneral, RegimeInvestmentGold},
		en16931.TaxCategoryOutsideScope:  {RegimeGeneral, RegimeOtherIndirectTax, RegimeTravelAgencyIntermed},
		en16931.TaxCategoryExport:        {RegimeExport},
		taxCategoryNational:              {RegimeGeneral, RegimeEntityGroup},
		taxCategoryTravelAgencies:        {RegimeTravelAgencies},
		taxCategoryUsedGoods:             {RegimeUsedGoods},
	}

	// IPSI (BR-ES-IPSI-CR-1 to BR-ES-IPSI-CR-6).
	regimeTableIPSI = map[cbc.Code][]cbc.Code{
		en16931.TaxCategoryIPSI:          {RegimeGeneral, RegimeBusinessPremisesRental, RegimeSimplified},
		en16931.TaxCategoryZero:          {RegimeGeneral},
		en16931.TaxCategoryExempt:        {RegimeExemptDomestic},
		en16931.TaxCategoryReverseCharge: {RegimeGeneral},
		en16931.TaxCategoryOutsideScope:  {RegimeGeneral, RegimeOtherIndirectTax},
		en16931.TaxCategoryExport:        {RegimeGeneral},
	}
)

// igicKeyMap maps the keys of IGIC to their categories, as the en16931 addon
// does for VAT (EN 16931:2026). It has intra-community for list L4 to refuse it,
// as it would otherwise stay in category L.
var igicKeyMap = tax.ExtensionsOf(cbc.CodeMap{
	tax.KeyStandard:       en16931.TaxCategoryIGIC,
	tax.KeyZero:           en16931.TaxCategoryZero,
	tax.KeyExempt:         en16931.TaxCategoryExempt,
	tax.KeyReverseCharge:  en16931.TaxCategoryReverseCharge,
	tax.KeyIntraCommunity: en16931.TaxCategoryIntraCommunity,
	tax.KeyExport:         en16931.TaxCategoryExport,
	tax.KeyOutsideScope:   en16931.TaxCategoryOutsideScope,
})

// ipsiKeyMap does the same for IPSI, which has no keys in the Spanish regime.
var ipsiKeyMap = tax.ExtensionsOf(cbc.CodeMap{
	tax.KeyStandard:      en16931.TaxCategoryIPSI,
	tax.KeyZero:          en16931.TaxCategoryZero,
	tax.KeyExempt:        en16931.TaxCategoryExempt,
	tax.KeyReverseCharge: en16931.TaxCategoryReverseCharge,
	tax.KeyExport:        en16931.TaxCategoryExport,
	tax.KeyOutsideScope:  en16931.TaxCategoryOutsideScope,
})

// normalizeTaxCombo runs after en16931.NormalizeTaxCombo, so it sets the
// categories of list L4 that the en16931 addon does not.
func normalizeTaxCombo(tc *tax.Combo) {
	if tc == nil {
		return
	}
	switch tc.Category {
	case tax.CategoryVAT:
		setDefaultRegime(tc)
		overrideTaxCategory(tc)
	case es.TaxCategoryIGIC:
		normalizeZeroKey(tc)
		if cat := igicKeyMap.Get(tc.Key); cat != cbc.CodeEmpty {
			tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, cat)
		}
		setDefaultRegime(tc)
		overrideTaxCategory(tc)
	case es.TaxCategoryIPSI:
		normalizeZeroKey(tc)
		if cat := ipsiKeyMap.Get(tc.Key); cat != cbc.CodeEmpty {
			tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, cat)
		}
		if tc.Key == tax.KeyExempt {
			tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeExemptDomestic)
		}
		tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeGeneral)
	case es.TaxCategoryIRPF:
		switch tc.Rate {
		case es.TaxRatePro, es.TaxRateProStart:
			tc.Ext = tc.Ext.SetIfEmpty(ExtKeyWithholding, WithholdingPro)
		}
	}
	// These categories have only one exemption code, and the AEAT refuses a text
	// alone (SPFE-LIST-10).
	switch tc.Ext.Get(untdid.ExtKeyTaxCategory) {
	case en16931.TaxCategoryReverseCharge:
		tc.Ext = tc.Ext.SetIfEmpty(cef.ExtKeyVATEX, vatexReverseCharge)
	case taxCategoryUsedGoods:
		tc.Ext = tc.Ext.SetIfEmpty(cef.ExtKeyVATEX, vatexUsedGoods)
	}
}

// normalizeZeroKey matches the zero key of IGIC and IPSI with a rate of 0%, as
// GOBL does for VAT only. Categories L and M do not accept 0% (BR-ES-L-1,
// BR-ES-M-1).
func normalizeZeroKey(tc *tax.Combo) {
	switch tc.Key {
	case cbc.KeyEmpty:
		if tc.Percent != nil && tc.Percent.IsZero() {
			tc.Key = tax.KeyZero
		}
	case tax.KeyZero:
		if tc.Percent == nil {
			zero := num.PercentageZero
			tc.Percent = &zero
		}
	}
}

func setDefaultRegime(tc *tax.Combo) {
	if tc.Key == tax.KeyExport {
		tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeExport)
	}
	tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeGeneral)
}

// overrideTaxCategory sets the categories that the en16931 addon does not have:
// N, D and F (EN 16931:2026).
func overrideTaxCategory(tc *tax.Combo) {
	cat := cbc.CodeEmpty
	switch regime := tc.Ext.Get(ExtKeyRegime); {
	// A surcharge from a rate key is only set after normalizing.
	case tc.Surcharge != nil, tc.Rate.Has(es.TaxRateEquivalence), regime == RegimeEntityGroup:
		cat = taxCategoryNational
	case tc.Key == tax.KeyExempt && regime == RegimeTravelAgencies:
		cat = taxCategoryTravelAgencies
	case tc.Key == tax.KeyExempt && regime == RegimeUsedGoods:
		cat = taxCategoryUsedGoods
	}
	if cat != cbc.CodeEmpty {
		tc.Ext = tc.Ext.Set(untdid.ExtKeyTaxCategory, cat)
	}
}

// normalizeTaxNote maps the key of an IGIC or IPSI note to its category and
// back, as the en16931 addon does for VAT (EN 16931:2026).
func normalizeTaxNote(n *tax.Note) {
	if n == nil {
		return
	}
	var keyMap tax.Extensions
	switch n.Category {
	case es.TaxCategoryIGIC:
		keyMap = igicKeyMap
	case es.TaxCategoryIPSI:
		keyMap = ipsiKeyMap
	default:
		return
	}
	if n.Key.IsEmpty() {
		n.Key = keyMap.Lookup(n.Ext.Get(untdid.ExtKeyTaxCategory))
	}
	if cat := keyMap.Get(n.Key); cat != cbc.CodeEmpty {
		n.Ext = n.Ext.SetIfEmpty(untdid.ExtKeyTaxCategory, cat)
	}
}

func taxComboRules() *rules.Set {
	return rules.For(new(tax.Combo),
		// List L4 and the regime tables replace the 2017 checks, which refuse N, D,
		// F, and IGIC and IPSI categories other than L and M (EN 16931:2026).
		rules.Ignore(
			"GOBL-EU-EN16931-TAX-COMBO-02",
			"GOBL-EU-EN16931-TAX-COMBO-03",
			"GOBL-EU-EN16931-TAX-COMBO-04",
		),
		rules.When(
			taxComboCategoryIn(tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI),
			rules.Field("ext",
				rules.Assert("01", fmt.Sprintf("tax combo ext '%s' must be a code of list L4, which has no intra-community supplies", untdid.ExtKeyTaxCategory),
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, taxCategoryListL4...),
				),
				// The Order has the code as optional (BT-121), but the AEAT refuses a
				// text alone.
				rules.When(
					is.AllOf(
						tax.ExtensionsRequire(untdid.ExtKeyTaxCategory),
						tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory,
							en16931.TaxCategoryExempt,
							en16931.TaxCategoryOutsideScope,
							taxCategoryTravelAgencies,
						),
					),
					rules.Assert("02", fmt.Sprintf("tax combo ext '%s' is required for exempt and not subject taxes, a note alone is not enough (SPFE-LIST-10)", cef.ExtKeyVATEX),
						tax.ExtensionsRequire(cef.ExtKeyVATEX),
					),
				),
				rules.Assert("03", fmt.Sprintf("tax combo ext '%s' is required (BT-161)", ExtKeyRegime),
					tax.ExtensionsRequire(ExtKeyRegime),
				),
			),
		),
		rules.When(
			taxComboCategoryIn(tax.CategoryVAT),
			rules.Field("ext",
				rules.Assert("04", fmt.Sprintf("tax combo ext '%s' must be a code of list L3A allowed for its tax category; used goods (%s) and travel agencies (%s) need the key exempt (BR-ES-IVA-CR-1 to BR-ES-IVA-CR-9)", ExtKeyRegime, RegimeUsedGoods, RegimeTravelAgencies),
					regimeAllowedIn(regimeTableVAT),
				),
			),
		),
		rules.When(
			taxComboCategoryIn(es.TaxCategoryIGIC),
			rules.Field("ext",
				rules.Assert("05", fmt.Sprintf("tax combo ext '%s' must be a code of list L3B allowed for its tax category; used goods (%s) and travel agencies (%s) need the key exempt (BR-ES-IGIC-CR-1 to BR-ES-IGIC-CR-9)", ExtKeyRegime, RegimeUsedGoods, RegimeTravelAgencies),
					regimeAllowedIn(regimeTableIGIC),
				),
			),
		),
		rules.When(
			taxComboCategoryIn(es.TaxCategoryIPSI),
			// The Spanish regime defines no keys for IPSI, so GOBL refuses them all.
			// Accept the ones that have a category in ipsiKeyMap.
			rules.Field("key",
				rules.When(
					is.In(ipsiKeys()...),
					rules.Ignore("GOBL-TAX-COMBO-02"),
				),
			),
			rules.Field("ext",
				rules.Assert("06", fmt.Sprintf("tax combo ext '%s' must be a code of list L3C allowed for its tax category (BR-ES-IPSI-CR-1 to BR-ES-IPSI-CR-6)", ExtKeyRegime),
					regimeAllowedIn(regimeTableIPSI),
				),
			),
		),
		rules.When(
			taxComboCategoryIn(es.TaxCategoryIRPF, es.TaxCategoryIRNR),
			rules.Field("ext",
				rules.Assert("07", fmt.Sprintf("tax combo ext '%s' is required and must be a valid L5 withholding code (BR-ES-22)", ExtKeyWithholding),
					tax.ExtensionsRequire(ExtKeyWithholding),
					tax.ExtensionHasValidCode(ExtKeyWithholding),
				),
			),
		),
	)
}

func ipsiKeys() []any {
	var keys []any
	for _, k := range ipsiKeyMap.Keys() {
		keys = append(keys, k)
	}
	return keys
}

func regimeAllowedIn(table map[cbc.Code][]cbc.Code) rules.Test {
	return is.Func("regime key allowed for tax category", func(val any) bool {
		ext, ok := tax.ExtensionsFromValue(val)
		cat := ext.Get(untdid.ExtKeyTaxCategory)
		key := ext.Get(ExtKeyRegime)
		if !ok || cat == cbc.CodeEmpty || key == cbc.CodeEmpty {
			return true
		}
		allowed, ok := table[cat]
		if !ok {
			return true
		}
		return key.In(allowed...)
	})
}

func taxComboCategoryIn(cats ...cbc.Code) rules.Test {
	return is.Func(
		fmt.Sprintf("tax category in [%s]", strings.Join(cbc.CodeStrings(cats), ", ")),
		func(val any) bool {
			tc, ok := val.(*tax.Combo)
			return ok && tc != nil && tc.Category.In(cats...)
		},
	)
}
