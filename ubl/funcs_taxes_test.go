package ubl_test

import (
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportVATTotalIsSumOfBreakdown(t *testing.T) {
	inv := baseInvoice()
	inv.Lines = []*bill.Line{
		{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Servicio general", Price: num.NewAmount(10007, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
		},
		{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Servicio reducido", Price: num.NewAmount(10004, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "reduced"}},
		},
	}
	doc, _ := exportWithFormat(t, inv, spfeubl.Format)
	subtotals := doc.TaxTotal[0].TaxSubtotal
	require.Len(t, subtotals, 2)
	assert.Equal(t, "21.01", subtotals[0].TaxAmount.Value)
	assert.Equal(t, "10.00", subtotals[1].TaxAmount.Value)
	assert.Equal(t, "31.01", doc.TaxTotal[0].TaxAmount.Value)
}

func TestExportMergeTaxSubtotals(t *testing.T) {
	vat := func(regime cbc.Code) *tax.Combo {
		c := &tax.Combo{Category: tax.CategoryVAT, Rate: "general"}
		if regime != cbc.CodeEmpty {
			c.Ext = tax.MakeExtensions().Set(addon.ExtKeyRegime, regime)
		}
		return c
	}
	line := func(price int64, taxes ...*tax.Combo) *bill.Line {
		return &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Servicio", Price: num.NewAmount(price, 2)},
			Taxes:    taxes,
		}
	}
	subtotals := func(doc *goblubl.Invoice) [][2]string {
		var got [][2]string
		for _, st := range doc.TaxTotal[0].TaxSubtotal {
			got = append(got, [2]string{st.TaxableAmount.Value, st.TaxAmount.Value})
		}
		return got
	}

	t.Run("document discount without a key joins lines with key 07", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{line(50000, vat("07"))}
		inv.Discounts = []*bill.Discount{
			{Reason: "Descuento", Percent: num.NewPercentage(10, 2), Taxes: tax.Set{vat(cbc.CodeEmpty)}},
		}
		doc, env := exportWithFormat(t, inv, spfeubl.Format)
		calc := env.Extract().(*bill.Invoice)
		require.Len(t, calc.Totals.Taxes.Categories[0].Rates, 2, "GOBL keeps the keys apart")
		assert.Equal(t, [][2]string{{"450.00", "94.50"}}, subtotals(doc))
		assert.Equal(t, "94.50", doc.TaxTotal[0].TaxAmount.Value)
	})

	t.Run("lines with keys 01 and 07 at the same rate", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{line(10000, vat("01")), line(5000, vat("07"))}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, [][2]string{{"150.00", "31.50"}}, subtotals(doc))
	})

	t.Run("percents written differently merge", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{line(10000, vat("01")), line(5000, vat("07"))}
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env)
		require.NoError(t, err)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 2)
		p := "21.0"
		doc.TaxTotal[0].TaxSubtotal[1].TaxCategory.Percent = &p
		require.NoError(t, spfeubl.Format.ExportFuncs[0](&spfeubl.Format, env, doc))
		assert.Equal(t, [][2]string{{"150.00", "31.50"}}, subtotals(doc))
	})

	t.Run("two rates stay two subtotals", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			line(10000, vat("01")),
			line(5000, &tax.Combo{Category: tax.CategoryVAT, Rate: "reduced"}),
			line(2000, vat("07")),
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, [][2]string{{"120.00", "25.20"}, {"50.00", "5.00"}}, subtotals(doc))
	})

	t.Run("two exemption codes in one category stay two subtotals", func(t *testing.T) {
		exempt := func(code cbc.Code) *tax.Combo {
			return &tax.Combo{
				Category: tax.CategoryVAT,
				Key:      "exempt",
				Ext:      tax.MakeExtensions().Set(cef.ExtKeyVATEX, code),
			}
		}
		inv := baseInvoice()
		inv.Lines = []*bill.Line{line(10000, exempt("VATEX-EU-132")), line(5000, exempt("VATEX-EU-143"))}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		got := doc.TaxTotal[0].TaxSubtotal
		require.Len(t, got, 2)
		assert.Equal(t, "VATEX-EU-132", *got[0].TaxCategory.TaxExemptionReasonCode)
		assert.Equal(t, "VATEX-EU-143", *got[1].TaxCategory.TaxExemptionReasonCode)
	})

	t.Run("credit note is merged, then negated", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines = []*bill.Line{line(10000, vat("01")), line(5000, vat("07"))}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, [][2]string{{"-150.00", "-31.50"}}, subtotals(doc))
		assert.Equal(t, "-31.50", doc.TaxTotal[0].TaxAmount.Value)
	})

	t.Run("IRPF next to two keys: the withholding still finds its subtotal", func(t *testing.T) {
		irpf := &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro}
		inv := baseInvoice()
		inv.Lines = []*bill.Line{line(10000, vat("01"), irpf), line(5000, vat("07"))}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, [][2]string{{"150.00", "31.50"}}, subtotals(doc))
		require.Len(t, doc.WithholdingTaxTotal, 1)
		require.Len(t, doc.WithholdingTaxTotal[0].TaxSubtotal, 1)
		wst := doc.WithholdingTaxTotal[0].TaxSubtotal[0]
		assert.Equal(t, "100.00", wst.TaxableAmount.Value)
		assert.Equal(t, "15.00", wst.TaxAmount.Value)
	})
}

func TestExportTaxSchemes(t *testing.T) {
	t.Run("IGIC document charge and line rewrite TaxScheme to VAT while keeping L and REGI IGIC", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIGIC, Rate: "general"},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Gastos de transporte",
				Amount: num.MakeAmount(2000, 2),
				Taxes: tax.Set{
					{Category: es.TaxCategoryIGIC, Rate: "general"},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)

		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		subCat := doc.TaxTotal[0].TaxSubtotal[0].TaxCategory
		assert.Equal(t, "L", subCat.ID.Value)
		assert.Equal(t, "VAT", subCat.TaxScheme.ID.Value)

		require.Len(t, doc.InvoiceLines, 1)
		lineCat := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		assert.Equal(t, "L", lineCat.ID.Value)
		assert.Equal(t, "VAT", lineCat.TaxScheme.ID.Value)
		require.NotNil(t, doc.InvoiceLines[0].Item.AdditionalItemProperty)
		assert.Equal(t, []string{"IGIC"}, (*doc.InvoiceLines[0].Item.AdditionalItemProperty)[0].ValueQualifier)

		require.Len(t, doc.AllowanceCharge, 1)
		require.Len(t, doc.AllowanceCharge[0].TaxCategory, 1)
		chargeCat := doc.AllowanceCharge[0].TaxCategory[0]
		assert.Equal(t, "L", chargeCat.ID.Value)
		assert.Equal(t, "VAT", chargeCat.TaxScheme.ID.Value)
	})

	t.Run("IPSI document allowance and line rewrite TaxScheme to VAT while keeping M and REGI IPSI", func(t *testing.T) {
		inv := baseInvoice()
		pct := num.MakePercentage(4, 2)
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIPSI, Percent: &pct},
		}
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento comercial",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{Category: es.TaxCategoryIPSI, Percent: &pct},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)

		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		subCat := doc.TaxTotal[0].TaxSubtotal[0].TaxCategory
		assert.Equal(t, "M", subCat.ID.Value)
		assert.Equal(t, "VAT", subCat.TaxScheme.ID.Value)

		require.Len(t, doc.InvoiceLines, 1)
		lineCat := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		assert.Equal(t, "M", lineCat.ID.Value)
		assert.Equal(t, "VAT", lineCat.TaxScheme.ID.Value)
		require.NotNil(t, doc.InvoiceLines[0].Item.AdditionalItemProperty)
		assert.Equal(t, []string{"IPSI"}, (*doc.InvoiceLines[0].Item.AdditionalItemProperty)[0].ValueQualifier)

		require.Len(t, doc.AllowanceCharge, 1)
		require.Len(t, doc.AllowanceCharge[0].TaxCategory, 1)
		discCat := doc.AllowanceCharge[0].TaxCategory[0]
		assert.Equal(t, "M", discCat.ID.Value)
		assert.Equal(t, "VAT", discCat.TaxScheme.ID.Value)
	})
}

func TestImportTaxSchemes(t *testing.T) {
	t.Run("restores IGIC and IPSI on lines, document discounts, and document charges", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			combo *tax.Combo
		}{
			{"IGIC", &tax.Combo{Category: es.TaxCategoryIGIC, Rate: "general"}},
			{"IPSI", &tax.Combo{Category: es.TaxCategoryIPSI, Percent: num.NewPercentage(4, 2)}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				inv := baseInvoice()
				c1, c2, c3 := *tc.combo, *tc.combo, *tc.combo
				inv.Lines[0].Taxes = tax.Set{&c1}
				inv.Discounts = []*bill.Discount{
					{
						Reason: "Descuento",
						Amount: num.MakeAmount(1000, 2),
						Taxes:  tax.Set{&c2},
					},
				}
				inv.Charges = []*bill.Charge{
					{
						Reason: "Transporte",
						Amount: num.MakeAmount(2000, 2),
						Taxes:  tax.Set{&c3},
					},
				}

				doc, _ := exportWithFormat(t, inv, spfeubl.Format)
				_, got := importUBLDoc(t, doc)
				assert.Equal(t, tc.combo.Category, got.Lines[0].Taxes[0].Category)
				require.Len(t, got.Discounts, 1)
				assert.Equal(t, tc.combo.Category, got.Discounts[0].Taxes[0].Category)
				require.Len(t, got.Charges, 1)
				assert.Equal(t, tc.combo.Category, got.Charges[0].Taxes[0].Category)
			})
		}
	})

	t.Run("bypassed IGIC invoice keeps IGIC in the tax breakdown", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{{Category: es.TaxCategoryIGIC, Rate: "general"}}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		doc.LegalMonetaryTotal.PayableAmount.Value = "107.01"

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		require.Len(t, got.Totals.Taxes.Categories, 1)
		assert.Equal(t, es.TaxCategoryIGIC, got.Totals.Taxes.Categories[0].Code)
	})
}

func TestExportChargeTaxes(t *testing.T) {
	t.Run("writes the tax detail of a document charge with a tax type only", func(t *testing.T) {
		inv := baseInvoice()
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento",
				Amount: num.MakeAmount(200, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Portes",
				Amount: num.MakeAmount(500, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
			{
				Reason:  "Impuesto especial sobre hidrocarburos",
				Base:    num.NewAmount(5000, 2),
				Percent: num.NewPercentage(100, 3),
				Ext:     tax.MakeExtensions().Set(addon.ExtKeyChargeTax, addon.ChargeTaxHydrocarbons),
				Taxes:   tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
			{
				Reason: "Tasa municipal",
				Amount: num.MakeAmount(300, 2),
				Ext:    tax.MakeExtensions().Set(addon.ExtKeyChargeTax, addon.ChargeTaxOtherTaxesFees),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.AllowanceCharge, 4)
		assert.Nil(t, doc.AllowanceCharge[0].TaxTotal, "a charge without a tax type is a plain charge")
		assert.Nil(t, doc.AllowanceCharge[3].TaxTotal, "discounts are not touched")

		withRate := doc.AllowanceCharge[1]
		require.NotNil(t, withRate.TaxTotal)
		assert.Equal(t, "5.00", withRate.TaxTotal.TaxAmount.Value)
		require.Len(t, withRate.TaxTotal.TaxSubtotal, 1)
		sub := withRate.TaxTotal.TaxSubtotal[0]
		require.NotNil(t, sub.TaxableAmount)
		assert.Equal(t, "50.00", sub.TaxableAmount.Value)
		assert.Equal(t, "5.00", sub.TaxAmount.Value)
		assert.Nil(t, sub.TaxCategory.ID)
		require.NotNil(t, sub.TaxCategory.Percent)
		assert.Equal(t, "10.0", *sub.TaxCategory.Percent)
		require.NotNil(t, sub.TaxCategory.TaxScheme.TaxTypeCode)
		assert.Equal(t, "IEH", sub.TaxCategory.TaxScheme.TaxTypeCode.Value)
		require.Len(t, withRate.TaxCategory, 1)
		assert.Equal(t, "VAT", withRate.TaxCategory[0].TaxScheme.ID.Value, "the charge keeps its own VAT category")

		amountOnly := doc.AllowanceCharge[2]
		require.NotNil(t, amountOnly.TaxTotal)
		assert.Equal(t, "3.00", amountOnly.TaxTotal.TaxAmount.Value)
		sub = amountOnly.TaxTotal.TaxSubtotal[0]
		assert.Nil(t, sub.TaxableAmount)
		assert.Nil(t, sub.TaxCategory.Percent)
		assert.Equal(t, "3.00", sub.TaxAmount.Value)
		assert.Equal(t, "IMPTAS", sub.TaxCategory.TaxScheme.TaxTypeCode.Value)
	})
}

func TestImportChargeTaxes(t *testing.T) {
	amountOnly := func(t *testing.T) *goblubl.Invoice {
		t.Helper()
		inv := baseInvoice()
		inv.Charges = []*bill.Charge{
			{
				Reason: "Impuesto especial sobre hidrocarburos",
				Amount: num.MakeAmount(1000, 2),
				Ext:    tax.MakeExtensions().Set(addon.ExtKeyChargeTax, addon.ChargeTaxOtherTaxesFees),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		// A received IEH charge with an amount alone: the addon refuses it
		// (BR-ES-13), but the import does not validate.
		doc.AllowanceCharge[0].TaxTotal.TaxSubtotal[0].TaxCategory.TaxScheme.TaxTypeCode.Value = "IEH"
		return doc
	}
	withBase := func(doc *goblubl.Invoice, base, percent string) {
		sub := &doc.AllowanceCharge[0].TaxTotal.TaxSubtotal[0]
		sub.TaxableAmount = &goblubl.Amount{CurrencyID: doc.AllowanceCharge[0].Amount.CurrencyID, Value: base}
		sub.TaxCategory.Percent = &percent
	}

	t.Run("takes the base and rate of the detail when they give the amount", func(t *testing.T) {
		doc := amountOnly(t)
		withBase(doc, "100.00", "10.0")
		_, inv := importUBLDoc(t, doc)
		require.Len(t, inv.Charges, 1)
		ch := inv.Charges[0]
		assert.Equal(t, addon.ChargeTaxHydrocarbons, ch.Ext.Get(addon.ExtKeyChargeTax))
		require.NotNil(t, ch.Base)
		assert.Equal(t, "100.00", ch.Base.String())
		require.NotNil(t, ch.Percent)
		assert.Equal(t, "10.0%", ch.Percent.String())
		assert.Equal(t, "10.00", ch.Amount.String())
	})

	t.Run("reads a base without decimals", func(t *testing.T) {
		doc := amountOnly(t)
		withBase(doc, "185", "5.4")
		doc.AllowanceCharge[0].Amount.Value = "9.99"
		_, inv := importUBLDoc(t, doc)
		ch := inv.Charges[0]
		require.NotNil(t, ch.Base)
		assert.Equal(t, "185.00", ch.Base.String())
		require.NotNil(t, ch.Percent)
		assert.Equal(t, "5.4%", ch.Percent.String())
		assert.Equal(t, "9.99", ch.Amount.String())
	})

	t.Run("keeps the invoice as sent when base and rate do not give the amount", func(t *testing.T) {
		doc := amountOnly(t)
		withBase(doc, "100.00", "12")
		doc.LegalMonetaryTotal.PayableRoundingAmount = &goblubl.Amount{CurrencyID: doc.AllowanceCharge[0].Amount.CurrencyID, Value: "0.02"}
		doc.LegalMonetaryTotal.PayableAmount.Value = "133.12"
		env, inv := importUBLDoc(t, doc)
		require.NoError(t, env.Validate())
		assert.Equal(t, []cbc.Key{tax.TagBypass}, inv.GetTags())
		ch := inv.Charges[0]
		require.NotNil(t, ch.Base)
		assert.Equal(t, "100.00", ch.Base.String())
		require.NotNil(t, ch.Percent)
		assert.Equal(t, "12%", ch.Percent.String())
		assert.Equal(t, "10.00", ch.Amount.String())
		assert.Equal(t, "133.12", inv.Totals.Payable.String())

		out, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, doc.AllowanceCharge[0].TaxTotal, out.AllowanceCharge[0].TaxTotal)
		assert.Equal(t, "133.12", out.LegalMonetaryTotal.PayableAmount.Value)
	})

	t.Run("does not read a total without subtotals or one on a discount", func(t *testing.T) {
		inv := baseInvoice()
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento",
				Amount: num.MakeAmount(200, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Tasa municipal",
				Amount: num.MakeAmount(1000, 2),
				Ext:    tax.MakeExtensions().Set(addon.ExtKeyChargeTax, addon.ChargeTaxOtherTaxesFees),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		detail := *doc.AllowanceCharge[0].TaxTotal
		doc.AllowanceCharge[1].TaxTotal = &detail
		doc.AllowanceCharge[0].TaxTotal = &goblubl.ChargeTaxTotal{TaxAmount: detail.TaxAmount}

		_, got := importUBLDoc(t, doc)
		require.Len(t, got.Charges, 1)
		require.Len(t, got.Discounts, 1)
		assert.Empty(t, got.Charges[0].Ext.Get(addon.ExtKeyChargeTax))
		assert.Empty(t, got.Discounts[0].Ext.Get(addon.ExtKeyChargeTax))
	})
}
