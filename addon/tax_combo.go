package addon

import (
	"fmt"
	"strings"

	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

// Tax category codes of list L4 not yet defined by the en16931 addon; local
// until eu-en16931-v2026 defines them.
const (
	taxCategoryNational       cbc.Code = "N" // National VAT regimes
	taxCategoryTravelAgencies cbc.Code = "D" // Travel agencies special regime
	taxCategoryUsedGoods      cbc.Code = "F" // Used goods, art, antiques, collectibles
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

// Additional regime keys allowed with each regime key (es-spfe-regime ->
// es-spfe-regime-additional).
var (
	// VAT and IGIC (BR-ES-IVA-CR-10 to 14 and 23, BR-ES-IGIC-CR-10 to 14 and 23).
	additionalRegimeTable = map[cbc.Code][]cbc.Code{
		RegimeUsedGoods:              {RegimeCashBasis},
		RegimeTravelAgencies:         {RegimeCashBasis, RegimeTravelAgencyIntermed},
		RegimeEntityGroup:            {RegimeBusinessPremisesRental, RegimePendingPublicWorks, RegimePendingSuccessive},
		RegimeCashBasis:              {RegimeBusinessPremisesRental},
		RegimeOtherIndirectTax:       {RegimeBusinessPremisesRental},
		RegimeBusinessPremisesRental: {RegimePendingSuccessive},
	}

	// IPSI (BR-ES-IPSI-CR-7 and BR-ES-IPSI-CR-8).
	additionalRegimeTableIPSI = map[cbc.Code][]cbc.Code{
		RegimeOtherIndirectTax:       {RegimeBusinessPremisesRental},
		RegimeBusinessPremisesRental: {RegimeSimplified},
	}
)

func normalizeTaxCombo(tc *tax.Combo) {
	if tc == nil {
		return
	}
	sortRegimes(tc)
	switch tc.Category {
	case tax.CategoryVAT:
		if tc.Key == tax.KeyExport {
			tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeExport)
		}
		tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeGeneral)
	case es.TaxCategoryIGIC, es.TaxCategoryIPSI:
		tc.Ext = tc.Ext.SetIfEmpty(ExtKeyRegime, RegimeGeneral)
	case es.TaxCategoryIRPF:
		switch tc.Rate {
		case es.TaxRatePro, es.TaxRateProStart:
			tc.Ext = tc.Ext.SetIfEmpty(ExtKeyWithholding, WithholdingPro)
		}
	}
}

// sortRegimes keeps the lowest of two regime keys as the main one, as the tax
// category comes from it.
func sortRegimes(tc *tax.Combo) {
	regime, additional := tc.Ext.Get(ExtKeyRegime), tc.Ext.Get(ExtKeyRegimeAdditional)
	if additional != cbc.CodeEmpty && additional < regime {
		tc.Ext = tc.Ext.Set(ExtKeyRegime, additional).Set(ExtKeyRegimeAdditional, regime)
	}
}

func taxComboRules() *rules.Set {
	return rules.For(new(tax.Combo),
		rules.When(
			taxComboCategoryIn(tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI),
			rules.Field("ext",
				rules.Assert("01", fmt.Sprintf("tax combo ext '%s' must be one of %s (list L4)", untdid.ExtKeyTaxCategory, strings.Join(cbc.CodeStrings(taxCategoryListL4), ", ")),
					tax.ExtensionsHasCodes(untdid.ExtKeyTaxCategory, taxCategoryListL4...),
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
		rules.When(
			taxComboCategoryIn(tax.CategoryVAT, es.TaxCategoryIGIC),
			rules.Field("ext",
				rules.Assert("08", fmt.Sprintf("tax combo ext '%s' must be a key allowed with the one in '%s' (BR-ES-IVA-CR-10 to 14 and 23, BR-ES-IGIC-CR-10 to 14 and 23)", ExtKeyRegimeAdditional, ExtKeyRegime),
					additionalRegimeAllowedIn(additionalRegimeTable),
				),
			),
		),
		rules.When(
			taxComboCategoryIn(es.TaxCategoryIPSI),
			rules.Field("ext",
				rules.Assert("09", fmt.Sprintf("tax combo ext '%s' must be a key allowed with the one in '%s' (BR-ES-IPSI-CR-7 and BR-ES-IPSI-CR-8)", ExtKeyRegimeAdditional, ExtKeyRegime),
					additionalRegimeAllowedIn(additionalRegimeTableIPSI),
				),
			),
		),
	)
}

func regimeAllowedIn(table map[cbc.Code][]cbc.Code) rules.Test {
	return is.Func("regime key allowed for tax category", func(val any) bool {
		ext, ok := tax.ExtensionsFromValue(val)
		if !ok {
			return false
		}
		cat := ext.Get(untdid.ExtKeyTaxCategory)
		key := ext.Get(ExtKeyRegime)
		if cat == cbc.CodeEmpty || key == cbc.CodeEmpty {
			return true
		}
		allowed, ok := table[cat]
		if !ok {
			return true
		}
		return key.In(allowed...)
	})
}

func additionalRegimeAllowedIn(table map[cbc.Code][]cbc.Code) rules.Test {
	return is.Func("additional regime key allowed with the main one", func(val any) bool {
		ext, ok := tax.ExtensionsFromValue(val)
		key := ext.Get(ExtKeyRegimeAdditional)
		return ok && (key == cbc.CodeEmpty || key.In(table[ext.Get(ExtKeyRegime)]...))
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
