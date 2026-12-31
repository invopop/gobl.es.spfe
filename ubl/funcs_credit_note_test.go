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

func baseCreditNote() *bill.Invoice {
	inv := baseInvoice()
	inv.Type = bill.InvoiceTypeCreditNote
	inv.Series = "R2026"
	inv.Code = "0001"
	prevDate := cal.MakeDate(2026, 6, 1)
	inv.Preceding = []*org.DocumentRef{
		{
			Series:    "F2026",
			Code:      "0001",
			IssueDate: &prevDate,
		},
	}
	return inv
}

func TestExportCreditNote(t *testing.T) {
	t.Run("negates the tax detail of a document charge and reads it back", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Charges = []*bill.Charge{
			{
				Reason:  "Impuesto especial sobre hidrocarburos",
				Percent: num.NewPercentage(100, 3),
				Ext:     tax.MakeExtensions().Set(addon.ExtKeyChargeTax, addon.ChargeTaxHydrocarbons),
				Taxes:   tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		detail := doc.AllowanceCharge[0].TaxTotal
		require.NotNil(t, detail)
		assert.Equal(t, "-10.00", detail.TaxAmount.Value)
		sub := detail.TaxSubtotal[0]
		assert.Equal(t, "-100.00", sub.TaxableAmount.Value)
		assert.Equal(t, "-10.00", sub.TaxAmount.Value)
		assert.Equal(t, "10.0", *sub.TaxCategory.Percent, "the rate is not negated")

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCreditNote, got.Type)
		require.Len(t, got.Charges, 1)
		ch := got.Charges[0]
		assert.Equal(t, addon.ChargeTaxHydrocarbons, ch.Ext.Get(addon.ExtKeyChargeTax))
		assert.Equal(t, "10.00", ch.Amount.String())
		require.NotNil(t, ch.Base)
		assert.Equal(t, "100.00", ch.Base.String())
	})

	t.Run("line and document allowances and charges", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines[0].Quantity = num.MakeAmount(2, 0)
		inv.Lines[0].Discounts = []*bill.LineDiscount{
			{
				Reason:  "Descuento de línea",
				Percent: num.NewPercentage(10, 2),
			},
		}
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason: "Cargo de línea",
				Amount: num.MakeAmount(1000, 2),
			},
		}
		inv.Discounts = []*bill.Discount{
			{
				Reason:  "Descuento global",
				Percent: num.NewPercentage(5, 2),
				Taxes:   tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason: "Portes",
				Amount: num.MakeAmount(2000, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)

		assert.Equal(t, "Invoice", doc.XMLName.Local)
		assert.Equal(t, goblubl.NamespaceUBLInvoice, doc.UBLNamespace)
		assert.Empty(t, doc.SchemaLocation)
		require.NotNil(t, doc.InvoiceTypeCode)
		assert.Equal(t, "384", doc.InvoiceTypeCode.Value)
		assert.Nil(t, doc.CreditNoteTypeCode)
		assert.Empty(t, doc.CreditNoteLines)

		// Line: qty 2 * 100 - 20 + 10 = 190.00 -> negated.
		require.Len(t, doc.InvoiceLines, 1)
		line := doc.InvoiceLines[0]
		assert.Nil(t, line.CreditedQuantity)
		require.NotNil(t, line.InvoicedQuantity)
		assert.Equal(t, "-2", line.InvoicedQuantity.Value)
		assert.Equal(t, "-190.00", line.LineExtensionAmount.Value)
		// Price stays positive.
		assert.Equal(t, "100.00", line.Price.PriceAmount.Value)
		// Line charge and discount amounts negated, percent positive, TaxTypeCode kept.
		require.Len(t, line.AllowanceCharge, 2)
		assert.Equal(t, "-10.00", line.AllowanceCharge[0].Amount.Value)
		require.Len(t, line.AllowanceCharge[0].TaxCategory, 1)
		assert.Equal(t, "RESTO", line.AllowanceCharge[0].TaxCategory[0].TaxScheme.TaxTypeCode.Value)
		assert.Equal(t, "-20.00", line.AllowanceCharge[1].Amount.Value)
		require.NotNil(t, line.AllowanceCharge[1].BaseAmount)
		assert.Equal(t, "-200.00", line.AllowanceCharge[1].BaseAmount.Value)
		require.NotNil(t, line.AllowanceCharge[1].MultiplierFactorNumeric)
		assert.Equal(t, "10", *line.AllowanceCharge[1].MultiplierFactorNumeric)

		// Document charge (20.00) and discount (5% of 190.00 = 9.50).
		require.Len(t, doc.AllowanceCharge, 2)
		assert.Equal(t, "-20.00", doc.AllowanceCharge[0].Amount.Value)
		assert.Equal(t, "-9.50", doc.AllowanceCharge[1].Amount.Value)
		require.NotNil(t, doc.AllowanceCharge[1].BaseAmount)
		assert.Equal(t, "-190.00", doc.AllowanceCharge[1].BaseAmount.Value)
		require.NotNil(t, doc.AllowanceCharge[1].MultiplierFactorNumeric)
		assert.Equal(t, "5", *doc.AllowanceCharge[1].MultiplierFactorNumeric)

		// Totals: base = 190 - 9.50 + 20 = 200.50; VAT 21% = 42.11; total = 242.61.
		require.Len(t, doc.TaxTotal, 1)
		assert.Equal(t, "-42.11", doc.TaxTotal[0].TaxAmount.Value)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "-200.50", doc.TaxTotal[0].TaxSubtotal[0].TaxableAmount.Value)
		assert.Equal(t, "-42.11", doc.TaxTotal[0].TaxSubtotal[0].TaxAmount.Value)
		assert.Equal(t, "21.0", *doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.Percent)

		m := doc.LegalMonetaryTotal
		assert.Equal(t, "-190.00", m.LineExtensionAmount.Value)
		assert.Equal(t, "-200.50", m.TaxExclusiveAmount.Value)
		assert.Equal(t, "-242.61", m.TaxInclusiveAmount.Value)
		require.NotNil(t, m.AllowanceTotalAmount)
		assert.Equal(t, "-9.50", m.AllowanceTotalAmount.Value)
		require.NotNil(t, m.ChargeTotalAmount)
		assert.Equal(t, "-20.00", m.ChargeTotalAmount.Value)
		require.NotNil(t, m.PayableAmount)
		assert.Equal(t, "-242.61", m.PayableAmount.Value)
	})

	t.Run("percentage line charge and discount both keep negative shared base", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines[0].Quantity = num.MakeAmount(2, 0)
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason:  "Cargo porcentual",
				Percent: num.NewPercentage(5, 2),
			},
		}
		inv.Lines[0].Discounts = []*bill.LineDiscount{
			{
				Reason:  "Descuento porcentual",
				Percent: num.NewPercentage(10, 2),
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.InvoiceLines, 1)
		acs := doc.InvoiceLines[0].AllowanceCharge
		require.Len(t, acs, 2)

		assert.Equal(t, "-10.00", acs[0].Amount.Value)
		require.NotNil(t, acs[0].BaseAmount)
		assert.Equal(t, "-200.00", acs[0].BaseAmount.Value)

		assert.Equal(t, "-20.00", acs[1].Amount.Value)
		require.NotNil(t, acs[1].BaseAmount)
		assert.Equal(t, "-200.00", acs[1].BaseAmount.Value)
	})

	t.Run("zero amount stays unsigned without minus sign", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines[0].Taxes = tax.Set{
			{Category: tax.CategoryVAT, Key: "exempt", Ext: tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: "VATEX-EU-132-1I"})},
		}
		inv.Tax = &bill.Tax{
			Notes: []*tax.Note{
				{Category: tax.CategoryVAT, Key: "exempt", Text: "Operación exenta de IVA conforme al artículo 20 de la Ley 37/1992"},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal, 1)
		assert.Equal(t, "0.00", doc.TaxTotal[0].TaxAmount.Value)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "-100.00", doc.TaxTotal[0].TaxSubtotal[0].TaxableAmount.Value)
		assert.Equal(t, "0.00", doc.TaxTotal[0].TaxSubtotal[0].TaxAmount.Value)
	})

	t.Run("with IRPF withholding total is negative and RETE line is positive", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)

		require.Len(t, doc.TaxTotal, 1)
		assert.Equal(t, "-21.00", doc.TaxTotal[0].TaxAmount.Value)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		assert.Equal(t, "-100.00", doc.TaxTotal[0].TaxSubtotal[0].TaxableAmount.Value)
		assert.Equal(t, "-21.00", doc.TaxTotal[0].TaxSubtotal[0].TaxAmount.Value)

		require.Len(t, doc.WithholdingTaxTotal, 1)
		assert.Equal(t, "-15.00", doc.WithholdingTaxTotal[0].TaxAmount.Value)
		require.Len(t, doc.WithholdingTaxTotal[0].TaxSubtotal, 1)
		sub := doc.WithholdingTaxTotal[0].TaxSubtotal[0]
		assert.Equal(t, "-100.00", sub.TaxableAmount.Value)
		assert.Equal(t, "-15.00", sub.TaxAmount.Value)
		assert.Equal(t, "15.0", *sub.TaxCategory.Percent)

		require.Len(t, doc.CollectionInvoiceLines, 1)
		assert.Equal(t, "15.00", doc.CollectionInvoiceLines[0].TaxInclusiveLineExtensionAmount.Value)

		assert.Equal(t, "-121.00", doc.LegalMonetaryTotal.TaxInclusiveAmount.Value)
		assert.Equal(t, "-106.00", doc.LegalMonetaryTotal.PayableAmount.Value)
	})

	t.Run("due date moves from PaymentMeans to invoice root", func(t *testing.T) {
		inv := baseCreditNote()
		due := cal.MakeDate(2026, 7, 15)
		inv.Payment = &bill.PaymentDetails{
			Instructions: &pay.Instructions{
				Key: pay.MeansKeyCreditTransfer,
				CreditTransfer: []*pay.CreditTransfer{
					{IBAN: "ES9121000418450200051332"},
				},
			},
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{
					{Date: &due, Percent: num.NewPercentage(100, 2)},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "2026-07-15", doc.DueDate)
		require.Len(t, doc.PaymentMeans, 1)
		assert.Nil(t, doc.PaymentMeans[0].PaymentDueDate)
	})

	t.Run("due date without payment instructions is still written on invoice root", func(t *testing.T) {
		inv := baseCreditNote()
		due := cal.MakeDate(2026, 7, 15)
		inv.Payment = &bill.PaymentDetails{
			Terms: &pay.Terms{
				DueDates: []*pay.DueDate{
					{Date: &due, Percent: num.NewPercentage(100, 2)},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "2026-07-15", doc.DueDate)
		assert.Empty(t, doc.PaymentMeans)
	})

	t.Run("due date entry nil or without date does not panic", func(t *testing.T) {
		for name, dueDates := range map[string][]*pay.DueDate{
			"nil entry":    {nil},
			"missing date": {{Percent: num.NewPercentage(100, 2)}},
		} {
			t.Run(name, func(t *testing.T) {
				inv := baseCreditNote()
				inv.Payment = &bill.PaymentDetails{
					Terms: &pay.Terms{DueDates: dueDates},
				}
				env, err := gobl.Envelop(inv)
				require.NoError(t, err)

				doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
				require.NoError(t, err)
				assert.Empty(t, doc.DueDate)
			})
		}
	})

	t.Run("fully paid with advances negates PrepaidAmount and keeps PayableAmount 0.00", func(t *testing.T) {
		inv := baseCreditNote()
		paid := cal.MakeDate(2026, 6, 15)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Date:        &paid,
					Description: "Reembolso por transferencia",
					Amount:      num.MakeAmount(12100, 2),
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.PrepaidPayment, 1)
		require.NotNil(t, doc.PrepaidPayment[0].PaidDate)
		assert.Equal(t, "2026-06-15", *doc.PrepaidPayment[0].PaidDate)
		require.NotNil(t, doc.LegalMonetaryTotal.PrepaidAmount)
		assert.Equal(t, "-121.00", doc.LegalMonetaryTotal.PrepaidAmount.Value)
		require.NotNil(t, doc.LegalMonetaryTotal.PayableAmount)
		assert.Equal(t, "0.00", doc.LegalMonetaryTotal.PayableAmount.Value)
	})

	t.Run("other currency negates both document and EUR tax totals", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Currency = currency.USD
		inv.ExchangeRates = []*currency.ExchangeRate{
			{From: currency.USD, To: currency.EUR, Amount: num.MakeAmount(92, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal, 2)
		assert.Equal(t, "USD", *doc.TaxTotal[0].TaxAmount.CurrencyID)
		assert.Equal(t, "-21.00", doc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "-100.00", doc.TaxTotal[0].TaxSubtotal[0].TaxableAmount.Value)
		assert.Equal(t, "-21.00", doc.TaxTotal[0].TaxSubtotal[0].TaxAmount.Value)
		assert.Equal(t, "EUR", *doc.TaxTotal[1].TaxAmount.CurrencyID)
		assert.Equal(t, "-19.32", doc.TaxTotal[1].TaxAmount.Value)
	})

	t.Run("self-billed credit note gets type code 471 and negated amounts", func(t *testing.T) {
		inv := baseCreditNote()
		inv.SetTags(tax.TagSelfBilled)

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "Invoice", doc.XMLName.Local)
		require.NotNil(t, doc.InvoiceTypeCode)
		assert.Equal(t, "471", doc.InvoiceTypeCode.Value)
		assert.Nil(t, doc.CreditNoteTypeCode)
		assert.Equal(t, "-1", doc.InvoiceLines[0].InvoicedQuantity.Value)
		assert.Equal(t, "-121.00", doc.LegalMonetaryTotal.PayableAmount.Value)
	})

	t.Run("plain invoice and debit note stay positive", func(t *testing.T) {
		stdDoc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		assert.Equal(t, "380", stdDoc.InvoiceTypeCode.Value)
		assert.Equal(t, "1", stdDoc.InvoiceLines[0].InvoicedQuantity.Value)
		assert.Equal(t, "100.00", stdDoc.InvoiceLines[0].LineExtensionAmount.Value)
		assert.Equal(t, "21.00", stdDoc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "121.00", stdDoc.LegalMonetaryTotal.PayableAmount.Value)

		dn := baseCreditNote()
		dn.Type = bill.InvoiceTypeDebitNote
		dnDoc, _ := exportWithFormat(t, dn, spfeubl.Format)
		assert.Equal(t, "384", dnDoc.InvoiceTypeCode.Value)
		assert.Equal(t, "1", dnDoc.InvoiceLines[0].InvoicedQuantity.Value)
		assert.Equal(t, "100.00", dnDoc.InvoiceLines[0].LineExtensionAmount.Value)
		assert.Equal(t, "21.00", dnDoc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "121.00", dnDoc.LegalMonetaryTotal.PayableAmount.Value)
	})
}

func TestImportType(t *testing.T) {
	t.Run("384 mode I negative with discounts, charges, advances and IRPF becomes positive credit-note", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
			Category: es.TaxCategoryIRPF,
			Rate:     es.TaxRatePro,
		})
		inv.Lines[0].Discounts = []*bill.LineDiscount{
			{
				Reason:  "Descuento de línea",
				Base:    num.NewAmount(10000, 2),
				Percent: num.NewPercentage(10, 2),
				Amount:  num.MakeAmount(1000, 2),
			},
		}
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason:  "Portes de línea",
				Base:    num.NewAmount(10000, 2),
				Percent: num.NewPercentage(5, 2),
				Amount:  num.MakeAmount(500, 2),
			},
		}
		inv.Discounts = []*bill.Discount{
			{
				Reason:  "Descuento global",
				Base:    num.NewAmount(9500, 2),
				Percent: num.NewPercentage(10, 2),
				Amount:  num.MakeAmount(950, 2),
				Taxes:   tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		inv.Charges = []*bill.Charge{
			{
				Reason:  "Recargo global",
				Base:    num.NewAmount(9500, 2),
				Percent: num.NewPercentage(10, 2),
				Amount:  num.MakeAmount(950, 2),
				Taxes:   tax.Set{{Category: tax.CategoryVAT, Rate: "general"}},
			},
		}
		paid := cal.MakeDate(2026, 6, 15)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Date:        &paid,
					Description: "Reembolso",
					Amount:      num.MakeAmount(10070, 2),
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		// Fully paid credit note has PayableAmount 0.00 and negative TaxInclusiveAmount -114.95.
		assert.Equal(t, "0.00", doc.LegalMonetaryTotal.PayableAmount.Value)
		assert.Equal(t, "-114.95", doc.LegalMonetaryTotal.TaxInclusiveAmount.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCreditNote, got.Type)
		assert.False(t, got.HasTags(tax.TagBypass))
		assert.Equal(t, "1", got.Lines[0].Quantity.String())
		assert.Equal(t, "10.00", got.Lines[0].Discounts[0].Amount.String())
		assert.Equal(t, "100.00", got.Lines[0].Discounts[0].Base.String())
		assert.Equal(t, "5.00", got.Lines[0].Charges[0].Amount.String())
		assert.Equal(t, "100.00", got.Lines[0].Charges[0].Base.String())
		assert.Equal(t, "9.50", got.Discounts[0].Amount.String())
		assert.Equal(t, "95.00", got.Discounts[0].Base.String())
		assert.Equal(t, "9.50", got.Charges[0].Amount.String())
		assert.Equal(t, "95.00", got.Charges[0].Base.String())
		require.Len(t, got.Lines[0].Taxes, 2)
		assert.Equal(t, es.TaxCategoryIRPF, got.Lines[0].Taxes[1].Category)
		assert.Equal(t, "15.0%", got.Lines[0].Taxes[1].Percent.String())
		assert.Equal(t, cbc.Code("01"), got.Lines[0].Taxes[1].Ext.Get(addon.ExtKeyWithholding))
		require.NotNil(t, got.Totals.RetainedTax)
		assert.Equal(t, "14.25", got.Totals.RetainedTax.String())
		require.Len(t, got.Payment.Advances, 1)
		assert.Equal(t, "100.70", got.Payment.Advances[0].Amount.String())
		require.NotNil(t, got.Payment.Advances[0].Date)
		assert.Equal(t, "2026-06-15", got.Payment.Advances[0].Date.String())
		assert.Equal(t, "100.70", got.Totals.Payable.String())
		assert.Equal(t, "0.00", got.Totals.Due.String())
	})

	t.Run("384 mode I negative credit note in USD with EUR tax total imports positive with positive exchange rate", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Currency = currency.USD
		inv.ExchangeRates = []*currency.ExchangeRate{
			{From: currency.USD, To: currency.EUR, Amount: num.MakeAmount(92, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.TaxTotal, 2)
		assert.Equal(t, "-21.00", doc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "-19.32", doc.TaxTotal[1].TaxAmount.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCreditNote, got.Type)
		assert.False(t, got.HasTags(tax.TagBypass))
		assert.Equal(t, currency.USD, got.Currency)
		assert.Equal(t, "1", got.Lines[0].Quantity.String())
		assert.Equal(t, "100.00", got.Totals.Total.String())
		assert.Equal(t, "21.00", got.Totals.Tax.String())
		assert.Equal(t, "121.00", got.Totals.Payable.String())
		require.Len(t, got.ExchangeRates, 1)
		assert.Equal(t, currency.USD, got.ExchangeRates[0].From)
		assert.Equal(t, currency.EUR, got.ExchangeRates[0].To)
		assert.True(t, got.ExchangeRates[0].Amount.IsPositive())
		assert.True(t, got.ExchangeRates[0].Amount.Equals(num.MakeAmount(92, 2)))
	})

	for _, typ := range []cbc.Key{bill.InvoiceTypeCreditNote, bill.InvoiceTypeDebitNote} {
		t.Run("384 mode I with IRPF and an advance above the net total keeps "+typ.String(), func(t *testing.T) {
			inv := baseCreditNote()
			inv.Type = typ
			inv.Lines[0].Taxes = append(inv.Lines[0].Taxes, &tax.Combo{
				Category: es.TaxCategoryIRPF,
				Rate:     es.TaxRatePro,
			})
			inv.Payment = &bill.PaymentDetails{
				Advances: []*pay.Record{
					{
						Description: "Anticipo",
						Amount:      num.MakeAmount(11000, 2),
					},
				},
			}
			doc, _ := exportWithFormat(t, inv, spfeubl.Format)

			_, got := importUBLDoc(t, doc)
			assert.Equal(t, typ, got.Type)
			assert.Equal(t, "121.00", got.Totals.TotalWithTax.String())
			assert.Equal(t, "106.00", got.Totals.Payable.String())
			assert.Equal(t, "-4.00", got.Totals.Due.String())
		})
	}

	t.Run("384 mode I that only adds the IRPF maps to credit-note", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(-1, 0),
			Item:     inv.Lines[0].Item,
			Taxes: tax.Set{
				{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			},
		})
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "0.00", doc.LegalMonetaryTotal.TaxInclusiveAmount.Value)
		assert.Equal(t, "-15.00", doc.LegalMonetaryTotal.PayableAmount.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCreditNote, got.Type)
		assert.Equal(t, "15.00", got.Totals.Payable.String())
	})

	t.Run("384 mode I that only adds the IRPF, already refunded, maps to credit-note", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(-1, 0),
			Item:     inv.Lines[0].Item,
			Taxes: tax.Set{
				{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			},
		})
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Description: "Reembolso",
					Amount:      num.MakeAmount(1500, 2),
				},
			},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "0.00", doc.LegalMonetaryTotal.PayableAmount.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCreditNote, got.Type)
		assert.Equal(t, "15.00", got.Totals.Payable.String())
		assert.Equal(t, "0.00", got.Totals.Due.String())
	})

	t.Run("384 with missing correction mode maps to corrective", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Type = bill.InvoiceTypeCorrective
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)

		var kept []goblubl.Reference
		for _, r := range doc.AdditionalDocumentReference {
			if r.ID.Value != "urn:aeat:names:specification:schema:RECT:MODALIDAD" {
				kept = append(kept, r)
			}
		}
		doc.AdditionalDocumentReference = kept

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCorrective, got.Type)
		assert.False(t, got.HasTags(tax.TagBypass))
	})

	t.Run("471 mode I positive maps to self-billed debit-note", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Type = bill.InvoiceTypeDebitNote
		inv.SetTags(tax.TagSelfBilled)
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "471", doc.InvoiceTypeCode.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeDebitNote, got.Type)
		assert.True(t, got.HasTags(tax.TagSelfBilled))
		assert.False(t, got.HasTags(tax.TagBypass))
	})

	t.Run("471 mode S maps to self-billed corrective", func(t *testing.T) {
		inv := baseCreditNote()
		inv.Type = bill.InvoiceTypeCorrective
		inv.SetTags(tax.TagSelfBilled)
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "471", doc.InvoiceTypeCode.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCorrective, got.Type)
		assert.True(t, got.HasTags(tax.TagSelfBilled))
		assert.False(t, got.HasTags(tax.TagBypass))
	})
}
