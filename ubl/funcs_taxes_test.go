package ubl_test

import (
	"slices"
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/catalogues/untdid"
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

func TestLineExemptions(t *testing.T) {
	exemptLine := func(name, vatex string) *bill.Line {
		return &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: name, Price: num.NewAmount(5000, 2)},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Key:      tax.KeyExempt,
					Ext:      tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: cbc.Code(vatex)}),
				},
			},
		}
	}
	exemptNote := func(vatex, text string) *tax.Note {
		return &tax.Note{
			Category: tax.CategoryVAT,
			Key:      tax.KeyExempt,
			Text:     text,
			Ext:      tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: cbc.Code(vatex)}),
		}
	}

	t.Run("writes the code and the reason of each code on lines and subtotals", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			exemptLine("Formación", "VATEX-EU-132-1I"),
			exemptLine("Asistencia sanitaria", "VATEX-EU-132-1C"),
		}
		inv.Tax = &bill.Tax{Notes: []*tax.Note{
			exemptNote("VATEX-EU-132-1I", "Exenta: enseñanza"),
			exemptNote("VATEX-EU-132-1C", "Exenta: asistencia sanitaria"),
		}}
		doc, got := roundTrip(t, inv)

		for i, want := range []struct{ code, reason string }{
			{"VATEX-EU-132-1I", "Exenta: enseñanza"},
			{"VATEX-EU-132-1C", "Exenta: asistencia sanitaria"},
		} {
			line := doc.InvoiceLines[i].Item.ClassifiedTaxCategory
			assert.Equal(t, want.code, *line.TaxExemptionReasonCode)
			assert.Equal(t, want.reason, *line.TaxExemptionReason)
			subtotal := doc.TaxTotal[0].TaxSubtotal[i].TaxCategory
			assert.Equal(t, want.code, *subtotal.TaxExemptionReasonCode)
			assert.Equal(t, want.reason, *subtotal.TaxExemptionReason)
			assert.Equal(t, cbc.Code(want.code), got.Lines[i].Taxes[0].Ext.Get(cef.ExtKeyVATEX))
			assert.Equal(t, cbc.Code(want.code), got.Tax.Notes[i].Ext.Get(cef.ExtKeyVATEX))
		}
	})

	t.Run("keeps the code and the reason of each document charge and discount", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			exemptLine("Formación", "VATEX-EU-132-1I"),
			exemptLine("Asistencia sanitaria", "VATEX-EU-132-1C"),
		}
		inv.Charges = []*bill.Charge{
			{Reason: "Material", Amount: num.MakeAmount(1000, 2), Taxes: exemptLine("", "VATEX-EU-132-1I").Taxes},
		}
		inv.Discounts = []*bill.Discount{
			{Reason: "Descuento", Amount: num.MakeAmount(500, 2), Taxes: exemptLine("", "VATEX-EU-132-1C").Taxes},
		}
		inv.Tax = &bill.Tax{Notes: []*tax.Note{
			exemptNote("VATEX-EU-132-1I", "Exenta: enseñanza"),
			exemptNote("VATEX-EU-132-1C", "Exenta: asistencia sanitaria"),
		}}
		doc, got := roundTrip(t, inv)

		assert.Equal(t, "Exenta: enseñanza", *doc.AllowanceCharge[0].TaxCategory[0].TaxExemptionReason)
		assert.Equal(t, "Exenta: asistencia sanitaria", *doc.AllowanceCharge[1].TaxCategory[0].TaxExemptionReason)
		assert.Equal(t, cbc.Code("VATEX-EU-132-1I"), got.Charges[0].Taxes[0].Ext.Get(cef.ExtKeyVATEX))
		assert.Equal(t, cbc.Code("VATEX-EU-132-1C"), got.Discounts[0].Taxes[0].Ext.Get(cef.ExtKeyVATEX))
	})

	t.Run("a note with another code is not used", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{exemptLine("Formación", "VATEX-EU-132-1I")}
		inv.Tax = &bill.Tax{Notes: []*tax.Note{
			exemptNote("VATEX-EU-132-1C", "Exenta: asistencia sanitaria"),
			{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: "Exenta"},
		}}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "Exenta", *doc.InvoiceLines[0].Item.ClassifiedTaxCategory.TaxExemptionReason)
		assert.Equal(t, "Exenta", *doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxExemptionReason)
	})

	t.Run("travel agencies do not take the note of an exempt line", func(t *testing.T) {
		travel := exemptLine("Viaje", "VATEX-EU-D")
		travel.Taxes[0].Ext = travel.Taxes[0].Ext.Set(addon.ExtKeyRegime, addon.RegimeTravelAgencies)
		inv := baseInvoice()
		inv.Lines = []*bill.Line{travel, exemptLine("Formación", "VATEX-EU-132-1I")}
		inv.Tax = &bill.Tax{Notes: []*tax.Note{
			{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: "Exenta: enseñanza"},
		}}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Nil(t, doc.InvoiceLines[0].Item.ClassifiedTaxCategory.TaxExemptionReason)
		assert.Nil(t, doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxExemptionReason)
		assert.Equal(t, "Exenta: enseñanza", *doc.InvoiceLines[1].Item.ClassifiedTaxCategory.TaxExemptionReason)

		inv.Tax.Notes = append(inv.Tax.Notes, exemptNote("VATEX-EU-D", "Régimen especial de las agencias de viajes"))
		doc, _ = exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "Régimen especial de las agencias de viajes", *doc.InvoiceLines[0].Item.ClassifiedTaxCategory.TaxExemptionReason)
		assert.Equal(t, "Exenta: enseñanza", *doc.InvoiceLines[1].Item.ClassifiedTaxCategory.TaxExemptionReason)
	})
}

func TestImportChargeCombos(t *testing.T) {
	exempt := func(cat cbc.Code) tax.Set {
		return tax.Set{{Category: cat, Key: tax.KeyExempt, Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-132-1I"})}}
	}
	exemptInvoice := func(lineTaxes ...cbc.Code) *bill.Invoice {
		inv := baseInvoice()
		inv.Lines = nil
		inv.Tax = new(bill.Tax)
		for _, cat := range lineTaxes {
			inv.Lines = append(inv.Lines, &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Formación", Price: num.NewAmount(5000, 2)},
				Taxes:    exempt(cat),
			})
			inv.Tax.Notes = append(inv.Tax.Notes, &tax.Note{Category: cat, Key: tax.KeyExempt, Text: "Exenta"})
		}
		inv.Discounts = []*bill.Discount{
			{Reason: "Descuento", Amount: num.MakeAmount(500, 2), Taxes: exempt(es.TaxCategoryIGIC)},
		}
		return inv
	}

	t.Run("IGIC when all the lines of its category are IGIC", func(t *testing.T) {
		_, got := roundTrip(t, exemptInvoice(es.TaxCategoryIGIC))
		combo := got.Discounts[0].Taxes[0]
		assert.Equal(t, es.TaxCategoryIGIC, combo.Category)
		assert.Equal(t, tax.KeyExempt, combo.Key)
		require.Len(t, got.Tax.Notes, 1)
		assert.Equal(t, es.TaxCategoryIGIC, got.Tax.Notes[0].Category)
	})

	t.Run("the regime key all the lines of its category share", func(t *testing.T) {
		for regime, combo := range map[cbc.Code]tax.Combo{
			addon.RegimeTravelAgencies: {Category: tax.CategoryVAT, Key: tax.KeyExempt, Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-D"})},
			addon.RegimeUsedGoods:      {Category: tax.CategoryVAT, Key: tax.KeyExempt, Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-F"})},
			addon.RegimeEntityGroup:    {Category: tax.CategoryVAT, Rate: tax.RateGeneral},
			addon.RegimeCashBasis:      {Category: tax.CategoryVAT, Rate: tax.RateGeneral},
		} {
			combo.Ext = combo.Ext.Set(addon.ExtKeyRegime, regime)
			line, charge := combo, combo
			inv := baseInvoice()
			inv.Lines[0].Taxes = tax.Set{&line}
			inv.Charges = []*bill.Charge{
				{Reason: "Gastos de gestión", Amount: num.MakeAmount(500, 2), Taxes: tax.Set{&charge}},
			}
			_, got := roundTrip(t, inv)
			assert.Equal(t, line.Ext, got.Charges[0].Taxes[0].Ext, regime)
		}
	})

	t.Run("the default regime key when the lines of its category have several", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Alquiler", Price: num.NewAmount(5000, 2)},
			Taxes: tax.Set{{
				Category: tax.CategoryVAT,
				Rate:     tax.RateGeneral,
				Ext:      tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyRegime: addon.RegimeBusinessPremisesRental}),
			}},
		})
		inv.Discounts = []*bill.Discount{
			{Reason: "Descuento", Amount: num.MakeAmount(500, 2), Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}}},
		}
		_, got := roundTrip(t, inv)
		assert.Equal(t, addon.RegimeGeneral, got.Discounts[0].Taxes[0].Ext.Get(addon.ExtKeyRegime))
	})

	t.Run("VAT when the lines of its category have both taxes", func(t *testing.T) {
		doc, _ := exportWithFormat(t, exemptInvoice(es.TaxCategoryIGIC, tax.CategoryVAT), spfeubl.Format)
		_, got := importUBLDoc(t, doc)
		assert.Equal(t, tax.CategoryVAT, got.Discounts[0].Taxes[0].Category)
	})
}

func TestEquivalenceSurcharge(t *testing.T) {
	surchargeInvoice := func(inv *bill.Invoice) *bill.Invoice {
		inv.Lines[0].Taxes = tax.Set{{Category: tax.CategoryVAT, Rate: "general+eqs"}}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Transporte",
				Amount: num.MakeAmount(2000, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general+eqs"}},
			},
		}
		return inv
	}

	t.Run("adds the surcharge subtotal in category N and reads it back", func(t *testing.T) {
		doc, got := roundTrip(t, surchargeInvoice(baseInvoice()))
		subtotals := doc.TaxTotal[0].TaxSubtotal
		require.Len(t, subtotals, 2)
		for _, st := range subtotals {
			assert.Equal(t, "N", st.TaxCategory.ID.Value)
			assert.Equal(t, "120.00", st.TaxableAmount.Value)
		}
		assert.Equal(t, "25.20", subtotals[0].TaxAmount.Value)
		assert.Equal(t, "5.2", *subtotals[1].TaxCategory.Percent)
		assert.Equal(t, "6.24", subtotals[1].TaxAmount.Value)
		// BR-CO-14: the VAT total is the sum of the subtotals.
		assert.Equal(t, "31.44", doc.TaxTotal[0].TaxAmount.Value)

		for _, tc := range []*tax.Combo{got.Lines[0].Taxes[0], got.Charges[0].Taxes[0]} {
			require.NotNil(t, tc.Surcharge)
			assert.Equal(t, "5.2%", tc.Surcharge.String())
		}
	})

	t.Run("negates the surcharge on a credit note, keeping its rate", func(t *testing.T) {
		doc, got := roundTrip(t, surchargeInvoice(baseCreditNote()))
		surcharge := doc.TaxTotal[0].TaxSubtotal[1]
		assert.Equal(t, "-120.00", surcharge.TaxableAmount.Value)
		assert.Equal(t, "-6.24", surcharge.TaxAmount.Value)
		assert.Equal(t, "5.2", *surcharge.TaxCategory.Percent)
		assert.Equal(t, "-31.44", doc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, bill.InvoiceTypeCreditNote, got.Type)
		assert.NotNil(t, got.Lines[0].Taxes[0].Surcharge)
	})

	t.Run("pairs surcharges with their rates in any subtotal order", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{{Category: tax.CategoryVAT, Rate: "general+eqs"}}
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Libros", Price: num.NewAmount(10000, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "reduced+eqs"}},
		})
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		st := doc.TaxTotal[0].TaxSubtotal
		require.Len(t, st, 4) // 21%, 5.2%, 10%, 1.4%
		orders := map[string][]goblubl.TaxSubtotal{
			"reversed": {st[1], st[0], st[3], st[2]},
			"grouped":  {st[0], st[2], st[1], st[3]},
			"crossed":  {st[0], st[2], st[3], st[1]},
		}
		for name, order := range orders {
			t.Run(name, func(t *testing.T) {
				doc.TaxTotal[0].TaxSubtotal = order
				_, got := importUBLDoc(t, doc)
				require.NotNil(t, got.Lines[0].Taxes[0].Surcharge)
				assert.Equal(t, "5.2%", got.Lines[0].Taxes[0].Surcharge.String())
				require.NotNil(t, got.Lines[1].Taxes[0].Surcharge)
				assert.Equal(t, "1.4%", got.Lines[1].Taxes[0].Surcharge.String())
			})
		}
	})

	t.Run("reads no surcharge for a group of entities with two rates on one base", func(t *testing.T) {
		inv := baseInvoice()
		group := tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyRegime: addon.RegimeEntityGroup})
		inv.Lines[0].Taxes[0].Ext = group
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Libros", Price: num.NewAmount(10000, 2)},
			Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "reduced", Ext: group}},
		})
		_, got := roundTrip(t, inv)
		assert.Nil(t, got.Lines[0].Taxes[0].Surcharge)
		assert.Nil(t, got.Lines[1].Taxes[0].Surcharge)
	})

	t.Run("reads the surcharge next to a withholding", func(t *testing.T) {
		inv := surchargeInvoice(baseInvoice())
		inv.Charges = nil
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		_, got := roundTrip(t, inv)
		require.Len(t, got.Lines[0].Taxes, 2)
		assert.NotNil(t, got.Lines[0].Taxes[0].Surcharge)
		assert.Equal(t, es.TaxCategoryIRPF, got.Lines[0].Taxes[1].Category)
	})
}

func TestNonGeneralTaxCategories(t *testing.T) {
	cases := []struct {
		name  string
		combo *tax.Combo
		note  *tax.Note
		cat   string
	}{
		{
			name:  "IGIC exempt",
			combo: &tax.Combo{Category: es.TaxCategoryIGIC, Key: tax.KeyExempt, Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-132-1I"})},
			note:  &tax.Note{Category: es.TaxCategoryIGIC, Key: tax.KeyExempt, Text: "Exenta de IGIC"},
			cat:   "E",
		},
		{
			name:  "IGIC export",
			combo: &tax.Combo{Category: es.TaxCategoryIGIC, Key: tax.KeyExport},
			cat:   "G",
		},
		{
			name:  "IPSI exempt",
			combo: &tax.Combo{Category: es.TaxCategoryIPSI, Key: tax.KeyExempt, Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-132-1I"})},
			note:  &tax.Note{Category: es.TaxCategoryIPSI, Key: tax.KeyExempt, Text: "Exenta de IPSI"},
			cat:   "E",
		},
		{
			name: "VAT travel agencies",
			combo: &tax.Combo{
				Category: tax.CategoryVAT,
				Key:      tax.KeyExempt,
				Ext:      tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyRegime: addon.RegimeTravelAgencies, cef.ExtKeyVATEX: "VATEX-EU-D"}),
			},
			note: &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: "Régimen especial de las agencias de viajes"},
			cat:  "D",
		},
		{
			name: "IGIC used goods",
			combo: &tax.Combo{
				Category: es.TaxCategoryIGIC,
				Key:      tax.KeyExempt,
				Ext:      tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyRegime: addon.RegimeUsedGoods}),
			},
			cat: "F",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := baseInvoice()
			inv.Lines[0].Taxes = tax.Set{tc.combo}
			if tc.note != nil {
				inv.Tax = &bill.Tax{Notes: []*tax.Note{tc.note}}
			}
			doc, got := roundTrip(t, inv)
			line := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
			assert.Equal(t, tc.cat, line.ID.Value)
			assert.Equal(t, "VAT", line.TaxScheme.ID.Value)
			assert.Equal(t, "0", *line.Percent)
			assert.Equal(t, "0.00", doc.TaxTotal[0].TaxAmount.Value)

			combo := got.Lines[0].Taxes[0]
			assert.Equal(t, tc.combo.Category, combo.Category)
			assert.Equal(t, tc.combo.Key, combo.Key)
			assert.Equal(t, cbc.Code(tc.cat), combo.Ext.Get("untdid-tax-category"))
			if tc.note != nil {
				require.Len(t, got.Tax.Notes, 1)
				assert.Equal(t, tc.note.Category, got.Tax.Notes[0].Category)
				assert.Equal(t, tc.note.Text, *line.TaxExemptionReason)
			}
		})
	}
}

func TestEntityGroupWithNoTaxDue(t *testing.T) {
	group := func(cat cbc.Code, key cbc.Key) tax.Set {
		return tax.Set{{Category: cat, Key: key, Ext: tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyRegime: addon.RegimeEntityGroup})}}
	}
	line := func(taxes tax.Set) *bill.Line {
		return &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Formación", Price: num.NewAmount(5000, 2)},
			Taxes:    taxes,
		}
	}

	for _, cat := range []cbc.Code{tax.CategoryVAT, es.TaxCategoryIGIC} {
		t.Run(cat.String()+" with its exemption text", func(t *testing.T) {
			inv := baseInvoice()
			inv.Lines = []*bill.Line{line(group(cat, tax.KeyExempt)), line(group(cat, tax.KeyStandard))}
			inv.Lines[1].Taxes[0].Rate = tax.RateGeneral
			inv.Discounts = []*bill.Discount{
				{Reason: "Descuento", Amount: num.MakeAmount(500, 2), Taxes: group(cat, tax.KeyExempt)},
			}
			inv.Tax = &bill.Tax{Notes: []*tax.Note{{Category: cat, Key: tax.KeyExempt, Text: "Exenta: enseñanza"}}}
			doc, got := roundTrip(t, inv)

			for _, category := range []*goblubl.TaxCategory{
				doc.AllowanceCharge[0].TaxCategory[0],
				&doc.TaxTotal[0].TaxSubtotal[0].TaxCategory,
			} {
				assert.Equal(t, "N", category.ID.Value)
				assert.Equal(t, "Exenta: enseñanza", *category.TaxExemptionReason)
			}
			assert.Equal(t, "Exenta: enseñanza", *doc.InvoiceLines[0].Item.ClassifiedTaxCategory.TaxExemptionReason)
			assert.Nil(t, doc.InvoiceLines[1].Item.ClassifiedTaxCategory.TaxExemptionReason)
			assert.Nil(t, doc.TaxTotal[0].TaxSubtotal[1].TaxCategory.TaxExemptionReason)

			for _, combo := range []*tax.Combo{got.Lines[0].Taxes[0], got.Discounts[0].Taxes[0]} {
				assert.Equal(t, cat, combo.Category)
				assert.Equal(t, tax.KeyZero, combo.Key)
			}
		})
	}

	t.Run("no text when there are several", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			line(group(tax.CategoryVAT, tax.KeyExempt)),
			line(group(tax.CategoryVAT, tax.KeyReverseCharge)),
		}
		inv.Tax = &bill.Tax{Notes: []*tax.Note{
			{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: "Exenta: enseñanza"},
			{Category: tax.CategoryVAT, Key: tax.KeyReverseCharge, Text: "Inversión del sujeto pasivo"},
		}}
		doc, _ := roundTrip(t, inv)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Nil(t, doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxExemptionReason)
		assert.Nil(t, doc.InvoiceLines[1].Item.ClassifiedTaxCategory.TaxExemptionReason)
	})
}

func TestTwoRegimeKeys(t *testing.T) {
	regimes := func(regime, additional, code cbc.Code) tax.Extensions {
		return tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyRegime: regime, addon.ExtKeyRegimeAdditional: additional, cef.ExtKeyVATEX: code})
	}
	invoice := func(taxes ...tax.Combo) *bill.Invoice {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{&taxes[0]}
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Otro servicio", Price: num.NewAmount(5000, 2)},
			Taxes:    tax.Set{&taxes[1]},
		})
		inv.Charges = []*bill.Charge{{Reason: "Gastos de gestión", Amount: num.MakeAmount(500, 2), Taxes: tax.Set{&taxes[2]}}}
		return inv
	}
	for _, tc := range []struct {
		name  string
		combo tax.Combo
	}{
		{"cash basis and rental", tax.Combo{Category: tax.CategoryVAT, Rate: tax.RateGeneral, Ext: regimes("07", "11", "")}},
		{"group of entities", tax.Combo{Category: tax.CategoryVAT, Rate: tax.RateGeneral, Ext: regimes("06", "11", "")}},
		{"travel agencies", tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt, Ext: regimes("05", "09", "VATEX-EU-D")}},
		{"travel agencies with cash basis", tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt, Ext: regimes("05", "07", "VATEX-EU-D")}},
		{"used goods with cash basis", tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt, Ext: regimes("03", "07", "VATEX-EU-F")}},
		{"other indirect tax", tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyOutsideScope, Ext: regimes("08", "11", "VATEX-EU-O")}},
		{"IPSI", tax.Combo{Category: es.TaxCategoryIPSI, Percent: num.NewPercentage(4, 2), Ext: regimes("11", "20", "")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, second := tc.combo.Ext.Get(addon.ExtKeyRegime), tc.combo.Ext.Get(addon.ExtKeyRegimeAdditional)
			plain := tc.combo
			plain.Ext = plain.Ext.Delete(addon.ExtKeyRegimeAdditional)

			doc, got := roundTrip(t, invoice(tc.combo, plain, plain))
			var keys []string
			for _, prop := range *doc.InvoiceLines[0].Item.AdditionalItemProperty {
				assert.Equal(t, "urn:aeat:names:specification:schema:lin:REGI", prop.Name)
				keys = append(keys, prop.Value)
			}
			assert.Equal(t, []string{first.String(), second.String()}, keys)
			ext := got.Lines[0].Taxes[0].Ext
			assert.Equal(t, first, ext.Get(addon.ExtKeyRegime))
			assert.Equal(t, second, ext.Get(addon.ExtKeyRegimeAdditional))

			// A document charge has no regime key in the UBL, and takes the ones that all
			// the lines share.
			ext = got.Charges[0].Taxes[0].Ext
			assert.Equal(t, first, ext.Get(addon.ExtKeyRegime))
			assert.False(t, ext.Has(addon.ExtKeyRegimeAdditional))

			_, got = roundTrip(t, invoice(tc.combo, tc.combo, tc.combo))
			ext = got.Charges[0].Taxes[0].Ext
			assert.Equal(t, first, ext.Get(addon.ExtKeyRegime))
			assert.Equal(t, second, ext.Get(addon.ExtKeyRegimeAdditional))
		})
	}

	t.Run("reads the highest key first", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{{Category: tax.CategoryVAT, Key: tax.KeyZero, Ext: regimes("06", "11", "")}}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		slices.Reverse(*doc.InvoiceLines[0].Item.AdditionalItemProperty)

		env, got := importUBLDoc(t, doc)
		require.NoError(t, env.Validate())
		ext := got.Lines[0].Taxes[0].Ext
		assert.Equal(t, addon.RegimeEntityGroup, ext.Get(addon.ExtKeyRegime))
		assert.Equal(t, addon.RegimeBusinessPremisesRental, ext.Get(addon.ExtKeyRegimeAdditional))
		assert.Equal(t, cbc.Code("N"), ext.Get(untdid.ExtKeyTaxCategory))
		// The key of a group of entities with no tax due.
		assert.Equal(t, tax.KeyZero, got.Lines[0].Taxes[0].Key)
	})
}
