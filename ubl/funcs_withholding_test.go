package ubl_test

import (
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportWithholdings(t *testing.T) {
	t.Run("no retained tax writes nothing", func(t *testing.T) {
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		assert.Empty(t, doc.WithholdingTaxTotal)
		assert.Empty(t, doc.CollectionInvoiceLines)
		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "VAT", doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxScheme.ID.Value)
	})

	t.Run("one IRPF rate", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "21.00", doc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "VAT", doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxScheme.ID.Value)

		require.Len(t, doc.WithholdingTaxTotal, 1)
		wth := doc.WithholdingTaxTotal[0]
		assert.Equal(t, "15.00", wth.TaxAmount.Value)
		require.Len(t, wth.TaxSubtotal, 1)
		sub := wth.TaxSubtotal[0]
		assert.Equal(t, "100.00", sub.TaxableAmount.Value)
		assert.Equal(t, "15.00", sub.TaxAmount.Value)
		assert.Equal(t, "S", sub.TaxCategory.ID.Value)
		assert.Equal(t, "15.0", *sub.TaxCategory.Percent)
		assert.Nil(t, sub.TaxCategory.TaxExemptionReasonCode)
		assert.Equal(t, "WTH", sub.TaxCategory.TaxScheme.ID.Value)
		assert.Equal(t, "01", sub.TaxCategory.TaxScheme.TaxTypeCode.Value)

		require.Len(t, doc.CollectionInvoiceLines, 1)
		cl := doc.CollectionInvoiceLines[0]
		assert.Equal(t, "urn:aeat:names:specification:schema:add:RETE", cl.ID)
		assert.Equal(t, "-15.00", cl.TaxInclusiveLineExtensionAmount.Value)
		assert.Equal(t, "EUR", *cl.TaxInclusiveLineExtensionAmount.CurrencyID)
		assert.Equal(t, "Retención IRPF", *cl.Item.Description)
		assert.Empty(t, cl.Item.Name)

		assert.Equal(t, "106.00", doc.LegalMonetaryTotal.PayableAmount.Value)
		assert.Equal(t, "121.00", doc.LegalMonetaryTotal.TaxInclusiveAmount.Value)
	})

	t.Run("two IRPF rates give two subtotals and one RETE line", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     &org.Item{Name: "Formación", Price: num.NewAmount(20000, 2)},
			Taxes: tax.Set{
				{Category: tax.CategoryVAT, Rate: "general"},
				{Category: es.TaxCategoryIRPF, Rate: es.TaxRateProStart},
			},
		})

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "300.00", doc.TaxTotal[0].TaxSubtotal[0].TaxableAmount.Value)

		require.Len(t, doc.WithholdingTaxTotal, 1)
		wth := doc.WithholdingTaxTotal[0]
		assert.Equal(t, "29.00", wth.TaxAmount.Value)
		require.Len(t, wth.TaxSubtotal, 2)
		assert.Equal(t, "100.00", wth.TaxSubtotal[0].TaxableAmount.Value)
		assert.Equal(t, "15.00", wth.TaxSubtotal[0].TaxAmount.Value)
		assert.Equal(t, "15.0", *wth.TaxSubtotal[0].TaxCategory.Percent)
		assert.Equal(t, "200.00", wth.TaxSubtotal[1].TaxableAmount.Value)
		assert.Equal(t, "14.00", wth.TaxSubtotal[1].TaxAmount.Value)
		assert.Equal(t, "7.0", *wth.TaxSubtotal[1].TaxCategory.Percent)

		require.Len(t, doc.CollectionInvoiceLines, 1)
		assert.Equal(t, "-29.00", doc.CollectionInvoiceLines[0].TaxInclusiveLineExtensionAmount.Value)
		assert.Equal(t, "334.00", doc.LegalMonetaryTotal.PayableAmount.Value)
	})

	t.Run("IRPF first on a line takes the VAT category", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			{Category: tax.CategoryVAT, Rate: "general"},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ctc := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		assert.Equal(t, "S", ctc.ID.Value)
		assert.Equal(t, "21.0", *ctc.Percent)
		assert.Equal(t, "VAT", ctc.TaxScheme.ID.Value)
	})

	t.Run("IRPF first on an exempt line takes the VAT category at 0", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			{Category: tax.CategoryVAT, Key: "exempt", Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-132-1I"})},
		}
		inv.Tax = &bill.Tax{
			Notes: []*tax.Note{
				{Category: tax.CategoryVAT, Key: "exempt", Text: "Operación exenta de IVA conforme al artículo 20.Uno.9.º de la Ley 37/1992"},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ctc := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		assert.Equal(t, "E", ctc.ID.Value)
		assert.Equal(t, "0", *ctc.Percent)
		assert.Equal(t, "VAT", ctc.TaxScheme.ID.Value)
	})

	t.Run("IRPF first on an IGIC line ends with scheme VAT and category L", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			{Category: es.TaxCategoryIGIC, Rate: "general"},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ctc := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		assert.Equal(t, "L", ctc.ID.Value)
		assert.Equal(t, "7.0", *ctc.Percent)
		assert.Equal(t, "VAT", ctc.TaxScheme.ID.Value)
		props := *doc.InvoiceLines[0].Item.AdditionalItemProperty
		assert.Equal(t, []string{"IGIC"}, props[0].ValueQualifier)
		assert.Equal(t, "VAT", doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxScheme.ID.Value)
	})

	t.Run("retained rate without the extension has no tax type code", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env)
		require.NoError(t, err)

		inv = env.Extract().(*bill.Invoice)
		r := inv.Totals.Taxes.Categories[1].Rates[0]
		r.Ext = r.Ext.Delete(addon.ExtKeyWithholding)
		require.NoError(t, spfeubl.Format.ExportFuncs[0](&spfeubl.Format, env, doc))
		require.Len(t, doc.WithholdingTaxTotal, 1)
		ts := doc.WithholdingTaxTotal[0].TaxSubtotal[0].TaxCategory.TaxScheme
		assert.Equal(t, "WTH", ts.ID.Value)
		assert.Nil(t, ts.TaxTypeCode)
	})

	t.Run("other currency leaves the accounting currency total untouched", func(t *testing.T) {
		inv := baseInvoice()
		inv.Currency = currency.USD
		inv.ExchangeRates = []*currency.ExchangeRate{
			{From: currency.USD, To: currency.EUR, Amount: num.MakeAmount(92, 2)},
		}
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal, 2)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "USD", *doc.TaxTotal[0].TaxAmount.CurrencyID)
		assert.Equal(t, "EUR", *doc.TaxTotal[1].TaxAmount.CurrencyID)
		assert.Empty(t, doc.TaxTotal[1].TaxSubtotal)

		require.Len(t, doc.WithholdingTaxTotal, 1)
		assert.Equal(t, "USD", *doc.WithholdingTaxTotal[0].TaxAmount.CurrencyID)
		assert.Equal(t, "15.00", doc.WithholdingTaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "-15.00", doc.CollectionInvoiceLines[0].TaxInclusiveLineExtensionAmount.Value)
		assert.Equal(t, "USD", *doc.CollectionInvoiceLines[0].TaxInclusiveLineExtensionAmount.CurrencyID)
	})

	t.Run("document discount and charge drop retained tax category", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento comercial",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
					{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
				},
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Gastos de gestión",
				Amount: num.MakeAmount(2000, 2),
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
					{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
				},
			},
		}

		doc, env := exportWithFormat(t, inv, spfeubl.Format)
		calcInv := env.Extract().(*bill.Invoice)

		require.Len(t, doc.AllowanceCharge, 2)
		for _, ac := range doc.AllowanceCharge {
			require.Len(t, ac.TaxCategory, 1)
			assert.Equal(t, "VAT", ac.TaxCategory[0].TaxScheme.ID.Value)
		}

		require.Len(t, doc.WithholdingTaxTotal, 1)
		assert.Equal(t, calcInv.Totals.RetainedTax.String(), doc.WithholdingTaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "16.50", doc.WithholdingTaxTotal[0].TaxAmount.Value)
		require.Len(t, doc.CollectionInvoiceLines, 1)
		assert.Equal(t, "-16.50", doc.CollectionInvoiceLines[0].TaxInclusiveLineExtensionAmount.Value)
	})

	t.Run("IRPF first on a not-subject line has no percent", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			{Category: tax.CategoryVAT, Key: tax.KeyOutsideScope, Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-O"})},
		}
		inv.Tax = &bill.Tax{
			Notes: []*tax.Note{
				{Category: tax.CategoryVAT, Key: tax.KeyOutsideScope, Text: "Operación no sujeta por reglas de localización"},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ctc := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		assert.Equal(t, "O", ctc.ID.Value)
		assert.Nil(t, ctc.Percent)
		assert.Equal(t, "VAT", ctc.TaxScheme.ID.Value)
	})

	t.Run("IRPF as the only tax on a line leaves line category as base wrote it", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
		}
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)

		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)

		ctc := doc.InvoiceLines[0].Item.ClassifiedTaxCategory
		require.NotNil(t, ctc)
		assert.Equal(t, "IRPF", ctc.TaxScheme.ID.Value)
		require.NotNil(t, ctc.Percent)
		assert.Equal(t, "15.0", *ctc.Percent)
	})
}

func TestImportWithholdings(t *testing.T) {
	t.Run("document discounts and charges", func(t *testing.T) {
		irpf := func() *tax.Combo { return &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro} }
		vat := func() *tax.Combo { return &tax.Combo{Category: tax.CategoryVAT, Rate: "general"} }
		line := func(price int64) *bill.Line {
			return &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Servicio", Price: num.NewAmount(price, 2)},
				Taxes:    tax.Set{vat(), irpf()},
			}
		}
		cases := []struct {
			name      string
			lines     []*bill.Line
			discounts []*bill.Discount
			charges   []*bill.Charge
		}{
			{
				name:      "two lines with a VAT-only discount (base 800, the sum)",
				lines:     []*bill.Line{line(60000), line(20000)},
				discounts: []*bill.Discount{{Reason: "Descuento", Amount: num.MakeAmount(5000, 2), Taxes: tax.Set{vat()}}},
			},
			{
				name:      "one line with a discount that carries IRPF (base 550)",
				lines:     []*bill.Line{line(60000)},
				discounts: []*bill.Discount{{Reason: "Descuento", Amount: num.MakeAmount(5000, 2), Taxes: tax.Set{vat(), irpf()}}},
			},
			{
				name:    "one line with a charge that carries IRPF (base 620)",
				lines:   []*bill.Line{line(60000)},
				charges: []*bill.Charge{{Reason: "Desplazamiento", Amount: num.MakeAmount(2000, 2), Taxes: tax.Set{vat(), irpf()}}},
			},
			{
				name:      "two lines with a discount that carries IRPF (base 750)",
				lines:     []*bill.Line{line(60000), line(20000)},
				discounts: []*bill.Discount{{Reason: "Descuento", Amount: num.MakeAmount(5000, 2), Taxes: tax.Set{vat(), irpf()}}},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				inv := baseInvoice()
				inv.Lines, inv.Discounts, inv.Charges = tc.lines, tc.discounts, tc.charges
				doc, env := exportWithFormat(t, inv, spfeubl.Format)
				want := env.Extract().(*bill.Invoice)

				_, got := importUBLDoc(t, doc)
				assert.False(t, got.HasTags(tax.TagBypass))
				for i := range want.Lines {
					assert.Equal(t, len(want.Lines[i].Taxes), len(got.Lines[i].Taxes))
				}
				for i := range want.Discounts {
					assert.Equal(t, len(want.Discounts[i].Taxes), len(got.Discounts[i].Taxes))
				}
				for i := range want.Charges {
					assert.Equal(t, len(want.Charges[i].Taxes), len(got.Charges[i].Taxes))
				}
				w, g := want.Totals, got.Totals
				assert.Equal(t, w.Sum.String(), g.Sum.String())
				assert.Equal(t, w.Discount, g.Discount)
				assert.Equal(t, w.Charge, g.Charge)
				assert.Equal(t, w.Total.String(), g.Total.String())
				assert.Equal(t, w.Tax.String(), g.Tax.String())
				assert.Equal(t, w.TotalWithTax.String(), g.TotalWithTax.String())
				assert.Equal(t, w.RetainedTax.String(), g.RetainedTax.String())
				assert.Equal(t, w.Payable.String(), g.Payable.String())
			})
		}
	})

	t.Run("IRPF put on a discount is taken off again when the totals disagree", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
					{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
				},
			},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		doc.LegalMonetaryTotal.PayableAmount.Value = "95.41"

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		assert.Len(t, got.Discounts[0].Taxes, 1)
		assert.Equal(t, "13.50", got.Totals.RetainedTax.String())
		assert.Equal(t, "95.41", got.Totals.Payable.String())
	})

	t.Run("bypass reads the breakdown of the tax total in the invoice currency only", func(t *testing.T) {
		inv := baseInvoice()
		inv.Currency = currency.USD
		inv.ExchangeRates = []*currency.ExchangeRate{
			{From: currency.USD, To: currency.EUR, Amount: num.MakeAmount(92, 2)},
		}
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal, 2)
		doc.TaxTotal[1].TaxSubtotal = doc.TaxTotal[0].TaxSubtotal
		doc.LegalMonetaryTotal.PayableAmount.Value = "106.01"

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		vat := got.Totals.Taxes.Category(tax.CategoryVAT)
		require.NotNil(t, vat)
		assert.Len(t, vat.Rates, 1)
		assert.Equal(t, "21.00", vat.Amount.String())
	})

	t.Run("withholding total without subtotal falls back to the declared totals", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		doc.WithholdingTaxTotal[0].TaxSubtotal = nil

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		require.Len(t, got.Lines[0].Taxes, 1)
		assert.Nil(t, got.Totals.Taxes.Category(es.TaxCategoryIRPF))
		assert.Equal(t, "15.00", got.Totals.RetainedTax.String())
		assert.Equal(t, "106.00", got.Totals.Payable.String())
	})

	t.Run("placement 1: matches the single line with equal total", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Material", Price: num.NewAmount(10000, 2)},
				Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Consultoría", Price: num.NewAmount(20000, 2)},
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
					{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		_, got := importUBLDoc(t, doc)
		assert.False(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		require.Len(t, got.Lines[1].Taxes, 2)
		assert.Equal(t, es.TaxCategoryIRPF, got.Lines[1].Taxes[1].Category)
		assert.Equal(t, "15.0%", got.Lines[1].Taxes[1].Percent.String())
		assert.Equal(t, cbc.Code("01"), got.Lines[1].Taxes[1].Ext.Get(addon.ExtKeyWithholding))
		assert.Equal(t, "30.00", got.Totals.RetainedTax.String())
		assert.Equal(t, "333.00", got.Totals.Payable.String())
	})

	t.Run("placement 2: equal-total lines fall back to invoice taxable total on every line", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Servicio A", Price: num.NewAmount(10000, 2)},
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
					{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
				},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Servicio B", Price: num.NewAmount(10000, 2)},
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
					{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		_, got := importUBLDoc(t, doc)
		assert.False(t, got.HasTags(tax.TagBypass))
		for i := range got.Lines {
			require.Len(t, got.Lines[i].Taxes, 2)
			assert.Equal(t, es.TaxCategoryIRPF, got.Lines[i].Taxes[1].Category)
			assert.Equal(t, cbc.Code("01"), got.Lines[i].Taxes[1].Ext.Get(addon.ExtKeyWithholding))
		}
		assert.Equal(t, "30.00", got.Totals.RetainedTax.String())
		assert.Equal(t, "212.00", got.Totals.Payable.String())
	})

	t.Run("placement 1 with full advance and rounding reconciles without bypass", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: tax.CategoryVAT, Rate: "general"},
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
		}
		paid := cal.MakeDate(2026, 6, 15)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Date:        &paid,
					Description: "Pago completo",
					Amount:      num.MakeAmount(10601, 2),
				},
			},
		}
		inv.Totals = &bill.Totals{Rounding: num.NewAmount(1, 2)}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		_, got := importUBLDoc(t, doc)
		assert.False(t, got.HasTags(tax.TagBypass))
		assert.Equal(t, "15.00", got.Totals.RetainedTax.String())
		assert.Equal(t, "106.01", got.Totals.Payable.String())
		assert.Equal(t, "0.00", got.Totals.Due.String())
	})

	t.Run("placement 3 bypass: unmatchable base records declared withholding without adding line combos", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "A", Price: num.NewAmount(10000, 2)},
				Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "B", Price: num.NewAmount(20000, 2)},
				Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ccy := "EUR"
		pct := "15"
		doc.WithholdingTaxTotal = []goblubl.TaxTotal{
			{
				TaxAmount: goblubl.Amount{CurrencyID: &ccy, Value: "22.50"},
				TaxSubtotal: []goblubl.TaxSubtotal{
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "150.00"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "22.50"},
						TaxCategory: goblubl.TaxCategory{
							ID:      &goblubl.IDType{Value: "S"},
							Percent: &pct,
							TaxScheme: &goblubl.TaxScheme{
								ID:          goblubl.IDType{Value: "WTH"},
								TaxTypeCode: &goblubl.IDType{Value: "01"},
							},
						},
					},
				},
			},
		}
		doc.LegalMonetaryTotal.PayableAmount = &goblubl.Amount{CurrencyID: &ccy, Value: "340.50"}

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		assert.Len(t, got.Lines[1].Taxes, 1)
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "22.50", got.Totals.RetainedTax.String())
		assert.Equal(t, "340.50", got.Totals.Payable.String())
		irpfCat := got.Totals.Taxes.Category(es.TaxCategoryIRPF)
		require.NotNil(t, irpfCat)
		assert.True(t, irpfCat.Retained)
		assert.Equal(t, "22.50", irpfCat.Amount.String())
		require.Len(t, irpfCat.Rates, 1)
		assert.Equal(t, "150.00", irpfCat.Rates[0].Base.String())
		assert.Equal(t, cbc.Code("01"), irpfCat.Rates[0].Ext.Get(addon.ExtKeyWithholding))
	})

	t.Run("placement 3 bypass: two subtotals landing on the same line", func(t *testing.T) {
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		ccy := "EUR"
		p1 := "15"
		p2 := "7"
		doc.WithholdingTaxTotal = []goblubl.TaxTotal{
			{
				TaxAmount: goblubl.Amount{CurrencyID: &ccy, Value: "22.00"},
				TaxSubtotal: []goblubl.TaxSubtotal{
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "100.00"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "15.00"},
						TaxCategory: goblubl.TaxCategory{
							ID:      &goblubl.IDType{Value: "S"},
							Percent: &p1,
							TaxScheme: &goblubl.TaxScheme{
								ID:          goblubl.IDType{Value: "WTH"},
								TaxTypeCode: &goblubl.IDType{Value: "01"},
							},
						},
					},
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "100.00"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "7.00"},
						TaxCategory: goblubl.TaxCategory{
							ID:      &goblubl.IDType{Value: "S"},
							Percent: &p2,
							TaxScheme: &goblubl.TaxScheme{
								ID:          goblubl.IDType{Value: "WTH"},
								TaxTypeCode: &goblubl.IDType{Value: "02"},
							},
						},
					},
				},
			},
		}
		doc.LegalMonetaryTotal.PayableAmount = &goblubl.Amount{CurrencyID: &ccy, Value: "99.00"}

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		assert.Equal(t, "22.00", got.Totals.RetainedTax.String())
		assert.Equal(t, "99.00", got.Totals.Payable.String())
		irpfCat := got.Totals.Taxes.Category(es.TaxCategoryIRPF)
		require.NotNil(t, irpfCat)
		assert.Len(t, irpfCat.Rates, 2)
	})

	t.Run("bypass covers discounts, charges, advances, rounding, IGIC, IPSI, exempt code, and missing TaxAmount", func(t *testing.T) {
		inv := baseInvoice()
		inv.Discounts = []*bill.Discount{
			{Reason: "D", Amount: num.MakeAmount(1000, 2), Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: "general"}}},
		}
		inv.Charges = []*bill.Charge{
			{Reason: "C", Amount: num.MakeAmount(2000, 2), Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: "general"}}},
		}
		paid := cal.MakeDate(2026, 6, 15)
		inv.Payment = &bill.PaymentDetails{
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{{Date: &paid, Percent: num.NewPercentage(100, 2)}},
			},
			Advances: []*pay.Record{
				{Date: &paid, Description: "Anticipo", Amount: num.MakeAmount(5000, 2)},
			},
		}
		inv.Totals = &bill.Totals{Rounding: num.NewAmount(1, 2)}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ccy := "EUR"
		pct := "15%"
		vatex := "VATEX-EU-O"
		zero := "0"
		igicPct := "7"
		ipsiPct := "4"
		doc.TaxTotal[0].TaxSubtotal = append(doc.TaxTotal[0].TaxSubtotal,
			goblubl.TaxSubtotal{
				TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "10.00"},
				TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "0.70"},
				TaxCategory: goblubl.TaxCategory{
					ID:        &goblubl.IDType{Value: "L"},
					Percent:   &igicPct,
					TaxScheme: &goblubl.TaxScheme{ID: goblubl.IDType{Value: "VAT"}},
				},
			},
			goblubl.TaxSubtotal{
				TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "10.00"},
				TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "0.40"},
				TaxCategory: goblubl.TaxCategory{
					ID:        &goblubl.IDType{Value: "M"},
					Percent:   &ipsiPct,
					TaxScheme: &goblubl.TaxScheme{ID: goblubl.IDType{Value: "VAT"}},
				},
			},
			goblubl.TaxSubtotal{
				TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "10.00"},
				TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "0.00"},
				TaxCategory: goblubl.TaxCategory{
					ID:                     &goblubl.IDType{Value: "E"},
					Percent:                &zero,
					TaxExemptionReasonCode: &vatex,
					TaxScheme:              &goblubl.TaxScheme{ID: goblubl.IDType{Value: "VAT"}},
				},
			},
			// Skipped subtotals: nil TaxScheme and unparseable amounts.
			goblubl.TaxSubtotal{TaxCategory: goblubl.TaxCategory{TaxScheme: nil}},
			goblubl.TaxSubtotal{
				TaxableAmount: goblubl.Amount{Value: "bad"},
				TaxAmount:     goblubl.Amount{Value: "bad"},
				TaxCategory:   goblubl.TaxCategory{TaxScheme: &goblubl.TaxScheme{ID: goblubl.IDType{Value: "VAT"}}},
			},
		)
		// Empty WithholdingTaxTotal.TaxAmount forces fallback to taxes.Retained;
		// unmatchable base forces bypass; second subtotal with invalid amount is skipped.
		doc.WithholdingTaxTotal = []goblubl.TaxTotal{
			{
				TaxAmount: goblubl.Amount{CurrencyID: &ccy, Value: ""},
				TaxSubtotal: []goblubl.TaxSubtotal{
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "55.00"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "8.25"},
						TaxCategory: goblubl.TaxCategory{
							ID:      &goblubl.IDType{Value: "S"},
							Percent: &pct,
							TaxScheme: &goblubl.TaxScheme{
								ID:          goblubl.IDType{Value: "WTH"},
								TaxTypeCode: &goblubl.IDType{Value: "01"},
							},
						},
					},
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "bad"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "bad"},
						TaxCategory:   goblubl.TaxCategory{ID: &goblubl.IDType{Value: "S"}},
					},
				},
			},
		}
		doc.LegalMonetaryTotal.PayableAmount = &goblubl.Amount{CurrencyID: &ccy, Value: "74.86"}

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "8.25", got.Totals.RetainedTax.String())
		assert.NotNil(t, got.Totals.Taxes.Category(es.TaxCategoryIGIC))
		assert.NotNil(t, got.Totals.Taxes.Category(es.TaxCategoryIPSI))
		assert.Equal(t, "74.86", got.Totals.Due.String())
		assert.Equal(t, "124.86", got.Totals.Payable.String())
	})

	t.Run("placement fits and amount due agrees but VAT and IRPF are one cent off -> bypass with no line IRPF", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		// VAT 21.01 and IRPF 15.01 keep PayableAmount at 106.00 (121.01 - 15.01).
		doc.TaxTotal[0].TaxAmount.Value = "21.01"
		doc.TaxTotal[0].TaxSubtotal[0].TaxAmount.Value = "21.01"
		doc.LegalMonetaryTotal.TaxInclusiveAmount.Value = "121.01"
		doc.WithholdingTaxTotal[0].TaxAmount.Value = "15.01"
		doc.WithholdingTaxTotal[0].TaxSubtotal[0].TaxAmount.Value = "15.01"
		doc.CollectionInvoiceLines[0].TaxInclusiveLineExtensionAmount.Value = "-15.01"

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		assert.Equal(t, tax.CategoryVAT, got.Lines[0].Taxes[0].Category)
		assert.Equal(t, "21.01", got.Totals.Tax.String())
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "15.01", got.Totals.RetainedTax.String())
		assert.Equal(t, "106.00", got.Totals.Payable.String())
		irpf := got.Totals.Taxes.Category(es.TaxCategoryIRPF)
		require.NotNil(t, irpf)
		assert.True(t, irpf.Retained)
		assert.Equal(t, "15.01", irpf.Amount.String())
		require.Len(t, irpf.Rates, 1)
		assert.Equal(t, "100.00", irpf.Rates[0].Base.String())
		assert.Equal(t, "15.01", irpf.Rates[0].Amount.String())
	})

	t.Run("two lines with document discount and IRPF on discounted taxable total place IRPF on lines and discount", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines = []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "A", Price: num.NewAmount(10000, 2)},
				Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "B", Price: num.NewAmount(20000, 2)},
				Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Descuento global",
				Amount: num.MakeAmount(5000, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		ccy := "EUR"
		pct := "15"
		doc.WithholdingTaxTotal = []goblubl.TaxTotal{
			{
				TaxAmount: goblubl.Amount{CurrencyID: &ccy, Value: "37.50"},
				TaxSubtotal: []goblubl.TaxSubtotal{
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "250.00"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "37.50"},
						TaxCategory: goblubl.TaxCategory{
							ID:      &goblubl.IDType{Value: "S"},
							Percent: &pct,
							TaxScheme: &goblubl.TaxScheme{
								ID:          goblubl.IDType{Value: "WTH"},
								TaxTypeCode: &goblubl.IDType{Value: "01"},
							},
						},
					},
				},
			},
		}
		doc.LegalMonetaryTotal.PayableAmount = &goblubl.Amount{CurrencyID: &ccy, Value: "265.00"}

		_, got := importUBLDoc(t, doc)
		assert.False(t, got.HasTags(tax.TagBypass))
		for _, set := range []tax.Set{got.Lines[0].Taxes, got.Lines[1].Taxes, got.Discounts[0].Taxes} {
			require.Len(t, set, 2)
			assert.Equal(t, es.TaxCategoryIRPF, set[1].Category)
		}
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "37.50", got.Totals.RetainedTax.String())
		assert.Equal(t, "265.00", got.Totals.Payable.String())
	})

	t.Run("fallback without TaxInclusiveAmount or PayableAmount and with leading-dot amount .50", func(t *testing.T) {
		// 1. Missing TaxInclusiveAmount, missing PayableAmount (no advances), and .50 rounding.
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		ccy := "EUR"
		pct := "15"
		doc.WithholdingTaxTotal = []goblubl.TaxTotal{
			{
				TaxAmount: goblubl.Amount{CurrencyID: &ccy, Value: "7.50"},
				TaxSubtotal: []goblubl.TaxSubtotal{
					{
						TaxableAmount: goblubl.Amount{CurrencyID: &ccy, Value: "50.00"},
						TaxAmount:     goblubl.Amount{CurrencyID: &ccy, Value: "7.50"},
						TaxCategory: goblubl.TaxCategory{
							ID:      &goblubl.IDType{Value: "S"},
							Percent: &pct,
							TaxScheme: &goblubl.TaxScheme{
								ID:          goblubl.IDType{Value: "WTH"},
								TaxTypeCode: &goblubl.IDType{Value: "01"},
							},
						},
					},
				},
			},
		}
		doc.LegalMonetaryTotal.TaxInclusiveAmount = goblubl.Amount{}
		doc.LegalMonetaryTotal.PayableAmount = nil
		doc.LegalMonetaryTotal.PayableRoundingAmount = &goblubl.Amount{CurrencyID: &ccy, Value: ".50"}

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		assert.Equal(t, "121.00", got.Totals.TotalWithTax.String())
		require.NotNil(t, got.Totals.Rounding)
		assert.Equal(t, "0.50", got.Totals.Rounding.String())
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "7.50", got.Totals.RetainedTax.String())
		assert.Equal(t, "114.00", got.Totals.Payable.String())
		assert.Nil(t, got.Totals.Due)

		// 2. Missing PayableAmount with PrepaidAmount -> Due derived as Payable - Advances.
		doc.LegalMonetaryTotal.PrepaidAmount = &goblubl.Amount{CurrencyID: &ccy, Value: "40.00"}
		_, gotAdv := importUBLDoc(t, doc)
		assert.True(t, gotAdv.HasTags(tax.TagBypass))
		assert.Equal(t, "114.00", gotAdv.Totals.Payable.String())
		require.NotNil(t, gotAdv.Totals.Due)
		assert.Equal(t, "74.00", gotAdv.Totals.Due.String())
	})

	t.Run("line total mismatch with matching withholding base -> bypass with no line IRPF", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		// LineExtensionAmount disagrees with qty*price (100.00).
		doc.InvoiceLines[0].LineExtensionAmount.Value = "99.99"

		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Len(t, got.Lines[0].Taxes, 1)
		assert.Equal(t, "99.99", got.Lines[0].Total.String())
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "15.00", got.Totals.RetainedTax.String())
	})

	t.Run("bypass takes the advances off the due date amount", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro})
		line := func(price int64, taxes tax.Set) *bill.Line {
			return &bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Servicio", Price: num.NewAmount(price, 2)},
				Taxes:    taxes,
			}
		}
		inv.Lines = append(inv.Lines,
			line(5000, tax.Set{{Category: tax.CategoryVAT, Rate: "general"}, {Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro}}),
			line(3000, tax.Set{{Category: tax.CategoryVAT, Rate: "general"}}),
		)
		due := cal.MakeDate(2026, 7, 15)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{{Description: "Anticipo", Amount: num.MakeAmount(5000, 2)}},
			Terms:    &pay.Terms{DueDates: []*pay.DueDate{{Date: &due, Percent: num.NewPercentage(100, 2)}}},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		_, got := importUBLDoc(t, doc)
		assert.True(t, got.HasTags(tax.TagBypass))
		assert.Equal(t, "145.30", got.Totals.Due.String())
		assert.Equal(t, "145.30", got.Payment.Terms.DueDates[0].Amount.String())
	})
}
