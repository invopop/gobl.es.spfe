package addon

import (
	"testing"

	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeTaxComboRegime(t *testing.T) {
	t.Run("VAT standard defaults to regime 01", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeGeneral, inv.Lines[0].Taxes[0].Ext.Get(ExtKeyRegime))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("VAT export defaults to regime 02", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: tax.CategoryVAT,
				Key:      tax.KeyExport,
			},
		}
		inv.Tax = &bill.Tax{
			Notes: []*tax.Note{
				{
					Category: tax.CategoryVAT,
					Key:      tax.KeyExport,
					Text:     "Exenta por artículo 21 de la Ley 37/1992",
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeExport, inv.Lines[0].Taxes[0].Ext.Get(ExtKeyRegime))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("preserves user-supplied VAT regime key", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{
			ExtKeyRegime: RegimeCashBasis,
		})
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeCashBasis, inv.Lines[0].Taxes[0].Ext.Get(ExtKeyRegime))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("preserves user-supplied IGIC and IPSI regime keys across Calculate", func(t *testing.T) {
		invIGIC := testInvoiceStandard(t)
		invIGIC.Lines[0].Taxes = tax.Set{
			{
				Category: es.TaxCategoryIGIC,
				Rate:     tax.RateGeneral,
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyRegime: RegimeCashBasis,
				}),
			},
		}
		require.NoError(t, invIGIC.Calculate())
		assert.Equal(t, RegimeCashBasis, invIGIC.Lines[0].Taxes[0].Ext.Get(ExtKeyRegime))
		assert.NoError(t, rules.Validate(invIGIC))

		invIPSI := testInvoiceStandard(t)
		invIPSI.Lines[0].Taxes = tax.Set{
			{
				Category: es.TaxCategoryIPSI,
				Percent:  num.NewPercentage(4, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyRegime: RegimeSimplified,
				}),
			},
		}
		require.NoError(t, invIPSI.Calculate())
		assert.Equal(t, RegimeSimplified, invIPSI.Lines[0].Taxes[0].Ext.Get(ExtKeyRegime))
		assert.NoError(t, rules.Validate(invIPSI))
	})

	t.Run("IGIC and IPSI combos default to regime 01", func(t *testing.T) {
		igic := &tax.Combo{Category: es.TaxCategoryIGIC, Rate: tax.RateGeneral}
		normalizeTaxCombo(igic)
		assert.Equal(t, RegimeGeneral, igic.Ext.Get(ExtKeyRegime))

		igicExport := &tax.Combo{Category: es.TaxCategoryIGIC, Key: tax.KeyExport}
		normalizeTaxCombo(igicExport)
		assert.Equal(t, RegimeGeneral, igicExport.Ext.Get(ExtKeyRegime))

		ipsi := &tax.Combo{Category: es.TaxCategoryIPSI, Percent: num.NewPercentage(4, 2)}
		normalizeTaxCombo(ipsi)
		assert.Equal(t, RegimeGeneral, ipsi.Ext.Get(ExtKeyRegime))
	})

	t.Run("document discount with VAT defaults to regime 01 and shares one VAT total", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento comercial",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeGeneral, inv.Discounts[0].Taxes[0].Ext.Get(ExtKeyRegime))
		require.NoError(t, rules.Validate(inv))
		require.NotNil(t, inv.Totals.Taxes)
		require.Len(t, inv.Totals.Taxes.Categories, 1)
		require.Len(t, inv.Totals.Taxes.Categories[0].Rates, 1)
		rt := inv.Totals.Taxes.Categories[0].Rates[0]
		assert.Equal(t, num.MakeAmount(19000, 2), rt.Base)
		assert.Equal(t, num.MakeAmount(3990, 2), rt.Amount)
	})

	t.Run("lines and document discount both on regime 11 share one VAT total", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{
			ExtKeyRegime: RegimeBusinessPremisesRental,
		})
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Bonificación alquiler",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
						Ext: tax.ExtensionsOf(cbc.CodeMap{
							ExtKeyRegime: RegimeBusinessPremisesRental,
						}),
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeBusinessPremisesRental, inv.Discounts[0].Taxes[0].Ext.Get(ExtKeyRegime))
		require.NoError(t, rules.Validate(inv))
		require.NotNil(t, inv.Totals.Taxes)
		require.Len(t, inv.Totals.Taxes.Categories, 1)
		require.Len(t, inv.Totals.Taxes.Categories[0].Rates, 1)
		rt := inv.Totals.Taxes.Categories[0].Rates[0]
		assert.Equal(t, RegimeBusinessPremisesRental, rt.Ext.Get(ExtKeyRegime))
		assert.Equal(t, num.MakeAmount(19000, 2), rt.Base)
		assert.Equal(t, num.MakeAmount(3990, 2), rt.Amount)
	})

	t.Run("line on regime 11 and document discount on default 01 produce two VAT totals", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{
			ExtKeyRegime: RegimeBusinessPremisesRental,
		})
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento comercial",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeGeneral, inv.Discounts[0].Taxes[0].Ext.Get(ExtKeyRegime))
		require.NoError(t, rules.Validate(inv))
		require.NotNil(t, inv.Totals.Taxes)
		require.Len(t, inv.Totals.Taxes.Categories, 1)
		require.Len(t, inv.Totals.Taxes.Categories[0].Rates, 2)
	})
}

func TestNormalizeTaxComboRegimeAdditional(t *testing.T) {
	for _, keys := range [][2]cbc.Code{{"07", "11"}, {"11", "07"}} {
		t.Run("keeps the lowest key as the main one from "+keys[0].String(), func(t *testing.T) {
			inv := testInvoiceStandard(t)
			inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{ExtKeyRegime: keys[0], ExtKeyRegimeAdditional: keys[1]})
			require.NoError(t, inv.Calculate())
			ext := inv.Lines[0].Taxes[0].Ext
			assert.Equal(t, RegimeCashBasis, ext.Get(ExtKeyRegime))
			assert.Equal(t, RegimeBusinessPremisesRental, ext.Get(ExtKeyRegimeAdditional))
			assert.NoError(t, rules.Validate(inv))
		})
	}

	t.Run("an additional key alone does not go with the default", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{ExtKeyRegimeAdditional: RegimeBusinessPremisesRental})
		require.NoError(t, inv.Calculate())
		assert.Equal(t, RegimeGeneral, inv.Lines[0].Taxes[0].Ext.Get(ExtKeyRegime))
		faults := rules.Validate(inv)
		require.Len(t, faults.List(), 1)
		assert.True(t, faults.HasCode("GOBL-ES-SPFE-TAX-COMBO-08"))
	})
}

func TestTaxComboRegimeRules(t *testing.T) {
	validate := func(tc *tax.Combo) rules.Faults {
		return rules.Validate(tc, func(rc *rules.Context) {
			rc.Set(rules.ContextKey(V1), tax.AddonForKey(V1))
		})
	}
	combo := func(cat, l4, regime cbc.Code) *tax.Combo {
		return &tax.Combo{
			Category: cat,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				untdid.ExtKeyTaxCategory: l4,
				ExtKeyRegime:             regime,
			}),
		}
	}
	hasRule := func(faults rules.Faults, code rules.Code) bool {
		return faults != nil && faults.HasCode(code)
	}

	all := []cbc.Code{"01", "02", "03", "04", "05", "06", "07", "08", "09", "11", "14", "15", "17", "18", "19", "20", "99"}

	t.Run("each category accepts only its regimes", func(t *testing.T) {
		// As written in the AEAT rules, and not read from the tables under test.
		for _, tc := range []struct {
			cat     cbc.Code
			rule    rules.Code
			allowed map[cbc.Code][]cbc.Code
		}{
			{
				cat:  tax.CategoryVAT, // BR-ES-IVA-CR-1 to BR-ES-IVA-CR-9
				rule: "GOBL-ES-SPFE-TAX-COMBO-04",
				allowed: map[cbc.Code][]cbc.Code{
					"S":  {"01", "07", "09", "11", "14", "15"},
					"Z":  {"01", "07", "09"},
					"E":  {"01", "04", "07", "09"},
					"AE": {"01", "04"},
					"O":  {"01", "08", "09"},
					"G":  {"02"},
					"N":  {"01", "06"},
					"D":  {"05"},
					"F":  {"03"},
				},
			},
			{
				cat:  es.TaxCategoryIGIC, // BR-ES-IGIC-CR-1 to BR-ES-IGIC-CR-9
				rule: "GOBL-ES-SPFE-TAX-COMBO-05",
				allowed: map[cbc.Code][]cbc.Code{
					"L":  {"01", "07", "09", "11", "14", "15"},
					"Z":  {"01", "07", "09"},
					"E":  {"01", "04", "07", "09", "17", "18", "19"},
					"AE": {"01", "04"},
					"O":  {"01", "08", "09"},
					"G":  {"02"},
					"N":  {"01", "06"},
					"D":  {"05"},
					"F":  {"03"},
				},
			},
			{
				cat:  es.TaxCategoryIPSI, // BR-ES-IPSI-CR-1 to BR-ES-IPSI-CR-6
				rule: "GOBL-ES-SPFE-TAX-COMBO-06",
				allowed: map[cbc.Code][]cbc.Code{
					"M":  {"01", "11", "20"},
					"Z":  {"01"},
					"E":  {"19"},
					"AE": {"01"},
					"O":  {"01", "08"},
					"G":  {"01"},
				},
			},
		} {
			for l4, allowed := range tc.allowed {
				for _, regime := range all {
					faults := validate(combo(tc.cat, l4, regime))
					assert.Equal(t, !regime.In(allowed...), hasRule(faults, tc.rule), "%s %s with regime %s", tc.cat, l4, regime)
				}
			}
		}
	})

	t.Run("each regime accepts only its additional regimes", func(t *testing.T) {
		// As written in the AEAT rules, with the lowest key first.
		vatAndIGIC := map[cbc.Code][]cbc.Code{ // BR-ES-IVA-CR-10 to 14 and 23, and the same for IGIC
			"03": {"07"},
			"05": {"07", "09"},
			"06": {"11", "14", "15"},
			"07": {"11"},
			"08": {"11"},
			"11": {"15"},
		}
		for _, tc := range []struct {
			cat     cbc.Code
			rule    rules.Code
			allowed map[cbc.Code][]cbc.Code
		}{
			{tax.CategoryVAT, "GOBL-ES-SPFE-TAX-COMBO-08", vatAndIGIC},
			{es.TaxCategoryIGIC, "GOBL-ES-SPFE-TAX-COMBO-08", vatAndIGIC},
			{es.TaxCategoryIPSI, "GOBL-ES-SPFE-TAX-COMBO-09", map[cbc.Code][]cbc.Code{"08": {"11"}, "11": {"20"}}}, // BR-ES-IPSI-CR-7 and 8
		} {
			for _, regime := range all {
				for _, additional := range all {
					c := combo(tc.cat, "", regime)
					c.Ext = c.Ext.Set(ExtKeyRegimeAdditional, additional)
					assert.Equal(t, !additional.In(tc.allowed[regime]...), hasRule(validate(c), tc.rule), "%s with regimes %s and %s", tc.cat, regime, additional)
				}
			}
		}
	})

	t.Run("a missing regime gives one error", func(t *testing.T) {
		for _, cat := range []cbc.Code{tax.CategoryVAT, es.TaxCategoryIGIC, es.TaxCategoryIPSI} {
			inv := testInvoiceStandard(t)
			inv.Lines[0].Taxes = tax.Set{{Category: cat, Percent: num.NewPercentage(4, 2)}}
			require.NoError(t, inv.Calculate())
			inv.Lines[0].Taxes[0].Ext = inv.Lines[0].Taxes[0].Ext.Delete(ExtKeyRegime)
			faults := rules.Validate(inv)
			require.Len(t, faults.List(), 1, cat)
			assert.True(t, faults.HasCode("GOBL-ES-SPFE-TAX-COMBO-03"), cat)
		}
	})

	t.Run("an unknown regime gives one error", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{ExtKeyRegime: "99"})
		require.NoError(t, inv.Calculate())
		faults := rules.Validate(inv)
		require.Len(t, faults.List(), 1)
		assert.True(t, faults.HasCode("GOBL-ES-SPFE-TAX-COMBO-04"))
	})
}

func TestTaxComboCategoryL4Rule(t *testing.T) {
	t.Run("intra-community category K is refused by list L4", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: tax.CategoryVAT,
				Key:      tax.KeyIntraCommunity,
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					cef.ExtKeyVATEX: "VATEX-EU-IC",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, en16931.TaxCategoryIntraCommunity, inv.Lines[0].Taxes[0].Ext.Get(untdid.ExtKeyTaxCategory))
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-01")
		assert.Contains(t, err.Error(), "list L4")
	})

	t.Run("IGIC with category K fails list L4", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: es.TaxCategoryIGIC,
				Rate:     tax.RateGeneral,
			},
		}
		require.NoError(t, inv.Calculate())
		inv.Lines[0].Taxes[0].Ext = inv.Lines[0].Taxes[0].Ext.Set(untdid.ExtKeyTaxCategory, en16931.TaxCategoryIntraCommunity)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-01")
		assert.Contains(t, err.Error(), "list L4")
	})

	t.Run("IPSI with category K fails list L4", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: es.TaxCategoryIPSI,
				Percent:  num.NewPercentage(4, 2),
			},
		}
		require.NoError(t, inv.Calculate())
		inv.Lines[0].Taxes[0].Ext = inv.Lines[0].Taxes[0].Ext.Set(untdid.ExtKeyTaxCategory, en16931.TaxCategoryIntraCommunity)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-01")
		assert.Contains(t, err.Error(), "list L4")
	})

	t.Run("IRPF combo is outside L4 rule scope", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})
		require.NoError(t, inv.Calculate())
		inv.Lines[0].Taxes[1].Ext = inv.Lines[0].Taxes[1].Ext.Set(untdid.ExtKeyTaxCategory, en16931.TaxCategoryIntraCommunity)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-01")
	})

	t.Run("accepted L4 categories supported by 2017 EN addon pass", func(t *testing.T) {
		cases := []struct {
			name  string
			combo *tax.Combo
			note  *tax.Note
		}{
			{
				name:  "S standard",
				combo: &tax.Combo{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
			},
			{
				name:  "Z zero",
				combo: &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyZero},
			},
			{
				name:  "E exempt",
				combo: &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt},
				note:  &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: "Operación exenta de IVA"},
			},
			{
				name:  "AE reverse-charge",
				combo: &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyReverseCharge},
				note:  &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyReverseCharge, Text: "Inversión del sujeto pasivo"},
			},
			{
				name:  "O outside-scope",
				combo: &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyOutsideScope},
				note:  &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyOutsideScope, Text: "Operación no sujeta a IVA"},
			},
			{
				name:  "G export",
				combo: &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExport},
				note:  &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyExport, Text: "Exportación exenta de IVA"},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				inv := testInvoiceStandard(t)
				inv.Lines[0].Taxes = tax.Set{tc.combo}
				if tc.note != nil {
					inv.Tax = &bill.Tax{Notes: []*tax.Note{tc.note}}
				}
				require.NoError(t, inv.Calculate())
				assert.NoError(t, rules.Validate(inv))
			})
		}
	})
}

func TestTaxComboWithholding(t *testing.T) {
	t.Run("pro rate defaults to 01", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})
		require.NoError(t, inv.Calculate())
		assert.Equal(t, WithholdingPro, inv.Lines[0].Taxes[1].Ext.Get(ExtKeyWithholding))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("pro-start rate defaults to 01", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRateProStart,
		})
		require.NoError(t, inv.Calculate())
		assert.Equal(t, WithholdingPro, inv.Lines[0].Taxes[1].Ext.Get(ExtKeyWithholding))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("modules rate has no default and fails BR-ES-22 until set to 04", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRateModules,
		})
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Lines[0].Taxes[1].Ext.Get(ExtKeyWithholding))
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-07")
		assert.Contains(t, err.Error(), "BR-ES-22")

		inv.Lines[0].Taxes[1].Ext = tax.ExtensionsOf(cbc.CodeMap{
			ExtKeyWithholding: WithholdingBusiness95,
		})
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("capital rate has no default and fails BR-ES-22 until set", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRateCapital,
		})
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Lines[0].Taxes[1].Ext.Get(ExtKeyWithholding))
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-07")
		assert.Contains(t, err.Error(), "BR-ES-22")

		inv.Lines[0].Taxes[1].Ext = tax.ExtensionsOf(cbc.CodeMap{
			ExtKeyWithholding: WithholdingUrbanLeaseIRPF,
		})
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("preserves user-supplied withholding code on pro rate", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				ExtKeyWithholding: WithholdingOther,
			}),
		})
		require.NoError(t, inv.Calculate())
		assert.Equal(t, WithholdingOther, inv.Lines[0].Taxes[1].Ext.Get(ExtKeyWithholding))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("IRNR has no default and fails BR-ES-22 until set", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRNR,
			Percent:  num.NewPercentage(24, 2),
		})
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-TAX-COMBO-07")

		inv.Lines[0].Taxes[1].Ext = tax.ExtensionsOf(cbc.CodeMap{ExtKeyWithholding: WithholdingOther})
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("invalid withholding code fails BR-ES-22", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				ExtKeyWithholding: "99",
			}),
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-TAX-COMBO-07")
		assert.Contains(t, err.Error(), "BR-ES-22")
	})
}
