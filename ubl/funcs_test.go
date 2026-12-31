package ubl_test

import (
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/head"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func baseInvoice() *bill.Invoice {
	return &bill.Invoice{
		Regime:    tax.WithRegime(l10n.ES.Tax()),
		Addons:    tax.WithAddons(addon.V1),
		Currency:  currency.EUR,
		IssueDate: cal.MakeDate(2026, 6, 15),
		Series:    "F2026",
		Code:      "0001",
		Supplier: &org.Party{
			Name:  "Proveedor Ejemplo S.L.",
			TaxID: &tax.Identity{Country: l10n.ES.Tax(), Code: "B98602642"},
			Addresses: []*org.Address{
				{
					Street:   "Calle Gran Vía, 1",
					Locality: "Madrid",
					Code:     "28013",
					Region:   "Madrid",
					Country:  l10n.ES.ISO(),
				},
			},
		},
		Customer: &org.Party{
			Name:  "Cliente Ejemplo S.A.",
			TaxID: &tax.Identity{Country: l10n.ES.Tax(), Code: "A12345674"},
			Addresses: []*org.Address{
				{
					Street:   "Avinguda Diagonal, 100",
					Locality: "Barcelona",
					Code:     "08019",
					Region:   "Barcelona",
					Country:  l10n.ES.ISO(),
				},
			},
		},
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Servicios de consultoría",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: "general"},
				},
			},
		},
		Payment: &bill.PaymentDetails{
			Terms: &pay.Terms{Notes: "Pago a 30 días"},
		},
	}
}

func exportWithFormat(t *testing.T, inv *bill.Invoice, f goblubl.Format, opts ...goblubl.Option) (*goblubl.Invoice, *gobl.Envelope) {
	t.Helper()
	env, err := gobl.Envelop(inv)
	require.NoError(t, err)
	require.NoError(t, env.Validate())

	allOpts := append([]goblubl.Option{goblubl.WithFormat(f)}, opts...)
	doc, err := goblubl.ExportInvoice(env, allOpts...)
	require.NoError(t, err)
	return doc, env
}

func importUBLDoc(t *testing.T, doc *goblubl.Invoice) (*gobl.Envelope, *bill.Invoice) {
	t.Helper()
	data, err := goblubl.Encode(doc)
	require.NoError(t, err)
	decoded, err := goblubl.Decode(data)
	require.NoError(t, err)
	env, err := goblubl.Import(decoded)
	require.NoError(t, err)
	inv, ok := env.Extract().(*bill.Invoice)
	require.True(t, ok)
	return env, inv
}

// roundTrip exports the invoice, imports it back, and checks that the import
// validates without bypass and exports to the same XML.
func roundTrip(t *testing.T, inv *bill.Invoice) (*goblubl.Invoice, *bill.Invoice) {
	t.Helper()
	doc, _ := exportWithFormat(t, inv, spfeubl.Format)
	want, err := goblubl.Encode(doc)
	require.NoError(t, err)
	env, got := importUBLDoc(t, doc)
	assert.False(t, got.HasTags(tax.TagBypass))
	require.NoError(t, env.Validate())
	again, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
	require.NoError(t, err)
	data, err := goblubl.Encode(again)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(data))
	return doc, got
}

func TestExportDates(t *testing.T) {
	t.Run("op_date overrides value_date", func(t *testing.T) {
		inv := baseInvoice()
		valDate := cal.MakeDate(2026, 6, 12)
		opDate := cal.MakeDate(2026, 6, 10)
		inv.ValueDate = &valDate
		inv.OperationDate = &opDate

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "2026-06-10", doc.TaxPointDate)
	})

	t.Run("value_date alone is not written", func(t *testing.T) {
		inv := baseInvoice()
		valDate := cal.MakeDate(2026, 6, 12)
		inv.ValueDate = &valDate

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Empty(t, doc.TaxPointDate)
	})

	t.Run("op_date on the issue date is written", func(t *testing.T) {
		inv := baseInvoice()
		opDate := inv.IssueDate
		inv.OperationDate = &opDate

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Equal(t, "2026-06-15", doc.TaxPointDate)
	})

	t.Run("empty when neither date is set", func(t *testing.T) {
		inv := baseInvoice()
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Empty(t, doc.TaxPointDate)
	})
}

func TestNotesAndBuyerReference(t *testing.T) {
	t.Run("writes annotations and the buyer assigned reference, and reads them back", func(t *testing.T) {
		inv := baseInvoice()
		inv.Ordering = &bill.Ordering{Code: "PO-1"}
		inv.Notes = []*org.Note{
			{Key: org.NoteKeyGeneral, Text: "Nota general"},
			{Text: "Nota libre"},
		}
		doc, got := roundTrip(t, inv)
		assert.Empty(t, doc.Note)
		assert.Empty(t, doc.BuyerReference)
		require.Len(t, doc.BuyerAssignedReference, 1)
		assert.Equal(t, "PO-1", doc.BuyerAssignedReference[0].BuyerReference)
		require.Len(t, doc.Annotation, 2)
		require.NotNil(t, doc.Annotation[0].SubjectCode)
		assert.Equal(t, "AAI", *doc.Annotation[0].SubjectCode)
		assert.Equal(t, "Nota general", doc.Annotation[0].AnnotationContent)
		assert.Nil(t, doc.Annotation[1].SubjectCode)

		assert.Equal(t, cbc.Code("PO-1"), got.Ordering.Code)
		require.Len(t, got.Notes, 2)
		assert.Equal(t, "Nota libre", got.Notes[1].Text)
	})

	t.Run("writes the legal mentions as REG, and does not repeat them after a round trip", func(t *testing.T) {
		inv := baseInvoice()
		inv.SetTags(tax.TagSelfBilled)
		doc, _ := roundTrip(t, inv)
		require.Len(t, doc.Annotation, 1)
		assert.Equal(t, "REG", *doc.Annotation[0].SubjectCode)
		assert.Equal(t, "Facturación por el destinatario.", doc.Annotation[0].AnnotationContent)
	})

	t.Run("reads cbc:Note and cbc:BuyerReference without UBL 2.5 elements", func(t *testing.T) {
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		doc.Note = []string{"#AAI#Nota antigua"}
		doc.BuyerReference = "PO-2"
		_, got := importUBLDoc(t, doc)
		require.Len(t, got.Notes, 1)
		assert.Equal(t, "Nota antigua", got.Notes[0].Text)
		assert.Equal(t, cbc.Code("PO-2"), got.Ordering.Code)
	})
}

func TestTaxExchangeRate(t *testing.T) {
	t.Run("writes the rate to EUR with its date on a non-EUR invoice", func(t *testing.T) {
		inv := baseInvoice()
		inv.Currency = currency.USD
		at := cal.MakeDateTime(2026, 6, 14, 0, 0, 0)
		inv.ExchangeRates = []*currency.ExchangeRate{
			{From: currency.USD, To: currency.EUR, Amount: num.MakeAmount(92, 2), At: &at},
		}
		doc, got := roundTrip(t, inv)
		require.NotNil(t, doc.TaxExchangeRate)
		assert.Equal(t, "USD", *doc.TaxExchangeRate.SourceCurrencyCode)
		assert.Equal(t, "EUR", *doc.TaxExchangeRate.TargetCurrencyCode)
		assert.Equal(t, "0.92", *doc.TaxExchangeRate.CalculationRate)
		assert.Equal(t, "2026-06-14", *doc.TaxExchangeRate.Date)
		require.Len(t, got.ExchangeRates, 1)
		assert.Equal(t, "0.92", got.ExchangeRates[0].Amount.String())
	})

	t.Run("writes no rate on a EUR invoice", func(t *testing.T) {
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		assert.Nil(t, doc.TaxExchangeRate)
	})
}

func TestExportOrderReference(t *testing.T) {
	inv := baseInvoice()
	doc, _ := exportWithFormat(t, inv, spfeubl.Format)
	assert.Nil(t, doc.OrderReference)

	inv.Ordering = &bill.Ordering{Sales: []*org.DocumentRef{{Code: "SO-1"}}}
	doc, _ = exportWithFormat(t, inv, spfeubl.Format)
	require.NotNil(t, doc.OrderReference)
	assert.Equal(t, "NA", doc.OrderReference.ID)
	assert.Equal(t, "SO-1", doc.OrderReference.SalesOrderID)
}

func TestExportDocumentRefs(t *testing.T) {
	t.Run("drops the invoiced object, the links to attachments and the embedded files", func(t *testing.T) {
		inv := baseInvoice()
		inv.Ordering = &bill.Ordering{
			Identities: []*org.Identity{
				{Code: "OBJ-001"},
			},
		}
		inv.Attachments = []*org.Attachment{
			{
				Code:        "ATT-1",
				Description: "Contract PDF",
				URL:         "https://example.com/contract.pdf",
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format, goblubl.WithAttachments(goblubl.BinaryAttachment{
			ID:       "BIN-1",
			Filename: "invoice.pdf",
			MimeCode: "application/pdf",
			Data:     []byte("%PDF-1.4"),
		}))

		assert.Empty(t, doc.AdditionalDocumentReference)
	})

	t.Run("strips attachments without URL", func(t *testing.T) {
		inv := baseInvoice()
		inv.Attachments = []*org.Attachment{{Code: "ATT-1", Description: "Annex"}}
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		assert.Empty(t, doc.AdditionalDocumentReference)
	})

	t.Run("invoicing authorizations of the supplier", func(t *testing.T) {
		inv := baseInvoice()
		authorizations := []*org.Identity{
			{Key: addon.IdentityKeyInvoicingAuthorization, Code: "RGE-2026-001", Description: "Factura sin NIF del destinatario"},
			{Key: addon.IdentityKeyInvoicingAuthorization, Code: "RGE-2026-002"},
		}
		gln := &org.Identity{Code: "8412345678905", Ext: tax.ExtensionsOf(cbc.CodeMap{iso.ExtKeySchemeID: "0088"})}
		inv.Supplier.Identities = append([]*org.Identity{gln}, authorizations...)
		doc, got := roundTrip(t, inv)
		require.Len(t, doc.AdditionalDocumentReference, 2)
		ref := doc.AdditionalDocumentReference[0]
		assert.Equal(t, "urn:aeat:names:specification:schema:AUT", ref.ID.Value)
		assert.Equal(t, "RGE-2026-001", ref.UUID)
		assert.Equal(t, "Factura sin NIF del destinatario", ref.DocumentDescription)
		ids := doc.AccountingSupplierParty.Party.PartyIdentification
		require.Len(t, ids, 1)
		assert.Equal(t, "8412345678905", ids[0].ID.Value)
		assert.Subset(t, got.Supplier.Identities, authorizations)
	})

	t.Run("QR from verifactu-qr stamp", func(t *testing.T) {
		inv := baseInvoice()
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		qrURL := "https://prewww2.aeat.es/wlpl/TIKE-CONT/ValidarQR?nif=B98602642"
		env.Head.AddStamp(&head.Stamp{Provider: "verifactu-qr", Value: qrURL})

		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)

		require.Len(t, doc.AdditionalDocumentReference, 1)
		ref := doc.AdditionalDocumentReference[0]
		assert.Equal(t, "urn:aeat:names:specification:schema:QR", ref.ID.Value)
		assert.Equal(t, qrURL, ref.UUID)
		assert.Equal(t, "VERIFACTU", ref.DocumentDescription)

		got, _ := importUBLDoc(t, doc)
		require.NoError(t, got.Validate())
		link := got.Head.Link(head.LinkCategoryKeyVerification, "verifactu-qr")
		require.NotNil(t, link)
		assert.Equal(t, qrURL, link.URL)
	})

	t.Run("QR from tbai-qr stamp", func(t *testing.T) {
		inv := baseInvoice()
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		qrURL := "https://batuz.eus/QRTBAI/?id=TBAI-B98602642"
		env.Head.AddStamp(&head.Stamp{Provider: "tbai-qr", Value: qrURL})

		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)

		require.Len(t, doc.AdditionalDocumentReference, 1)
		ref := doc.AdditionalDocumentReference[0]
		assert.Equal(t, "urn:aeat:names:specification:schema:QR", ref.ID.Value)
		assert.Equal(t, qrURL, ref.UUID)
		assert.Equal(t, "TICKETBAI", ref.DocumentDescription)

		got, _ := importUBLDoc(t, doc)
		require.NoError(t, got.Validate())
		link := got.Head.Link(head.LinkCategoryKeyVerification, "tbai-qr")
		require.NotNil(t, link)
		assert.Equal(t, qrURL, link.URL)
	})

	t.Run("no QR when head is nil", func(t *testing.T) {
		inv := baseInvoice()
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)

		env.Head = nil
		require.NoError(t, spfeubl.Format.ExportFuncs[0](&spfeubl.Format, env, doc))
		assert.Empty(t, doc.AdditionalDocumentReference)
	})

	t.Run("corrective mode S with preceding tax writes three RECT:IMPORTES", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeCorrective
		prevDate := cal.MakeDate(2026, 6, 1)
		surchargeRate := num.MakePercentage(52, 3)
		vatRate := num.MakePercentage(21, 2)
		irpfRate := num.MakePercentage(15, 2)
		inv.Preceding = []*org.DocumentRef{
			{
				Series:    "F2026",
				Code:      "0000",
				IssueDate: &prevDate,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(10000, 2),
									Percent: &vatRate,
									Surcharge: &tax.RateTotalSurcharge{
										Percent: surchargeRate,
									},
								},
							},
						},
						{
							Code:     es.TaxCategoryIRPF,
							Retained: true,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(10000, 2),
									Percent: &irpfRate,
								},
							},
						},
					},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.AdditionalDocumentReference, 5)
		assert.Equal(t, goblubl.Reference{
			ID:                  goblubl.IDType{Value: "urn:aeat:names:specification:schema:RECT:TIPO"},
			DocumentTypeCode:    "R1",
			DocumentDescription: "Factura Rectificativa (Error fundado en derecho y artículo 80 Uno Dos y Seis LIVA)",
		}, doc.AdditionalDocumentReference[0])
		assert.Equal(t, goblubl.Reference{
			ID:                  goblubl.IDType{Value: "urn:aeat:names:specification:schema:RECT:MODALIDAD"},
			DocumentTypeCode:    "S",
			DocumentDescription: "Rectificativa por sustitución",
		}, doc.AdditionalDocumentReference[1])
		assert.Equal(t, goblubl.Reference{
			ID:                  goblubl.IDType{Value: "urn:aeat:names:specification:schema:RECT:IMPORTES"},
			DocumentTypeCode:    "Base",
			DocumentDescription: "100.00",
		}, doc.AdditionalDocumentReference[2])
		assert.Equal(t, goblubl.Reference{
			ID:                  goblubl.IDType{Value: "urn:aeat:names:specification:schema:RECT:IMPORTES"},
			DocumentTypeCode:    "Cuota",
			DocumentDescription: "21.00",
		}, doc.AdditionalDocumentReference[3])
		assert.Equal(t, goblubl.Reference{
			ID:                  goblubl.IDType{Value: "urn:aeat:names:specification:schema:RECT:IMPORTES"},
			DocumentTypeCode:    "CuotaRecargo",
			DocumentDescription: "5.20",
		}, doc.AdditionalDocumentReference[4])
	})

	t.Run("corrective mode S adds up the amounts of several corrected invoices", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeCorrective
		prevDate := cal.MakeDate(2026, 6, 1)
		surchargeRate := num.MakePercentage(52, 3)
		vatRate := num.MakePercentage(21, 2)
		inv.Preceding = []*org.DocumentRef{
			{
				Series:    "F2026",
				Code:      "0001",
				IssueDate: &prevDate,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(10000, 2),
									Percent: &vatRate,
									Surcharge: &tax.RateTotalSurcharge{
										Percent: surchargeRate,
									},
								},
							},
						},
					},
				},
			},
			{
				Series:    "F2026",
				Code:      "0002",
				IssueDate: &prevDate,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(20000, 2),
									Percent: &vatRate,
								},
							},
						},
					},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.AdditionalDocumentReference, 5)
		assert.Equal(t, "300.00", doc.AdditionalDocumentReference[2].DocumentDescription)
		assert.Equal(t, "63.00", doc.AdditionalDocumentReference[3].DocumentDescription)
		assert.Equal(t, "5.20", doc.AdditionalDocumentReference[4].DocumentDescription)
	})

	t.Run("corrective mode S without surcharge writes CuotaRecargo 0.00", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeCorrective
		prevDate := cal.MakeDate(2026, 6, 1)
		vatRate := num.MakePercentage(10, 2)
		inv.Preceding = []*org.DocumentRef{
			{
				Series:    "F2026",
				Code:      "0000",
				IssueDate: &prevDate,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(10000, 2),
									Percent: &vatRate,
								},
							},
						},
					},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.AdditionalDocumentReference, 5)
		assert.Equal(t, "100.00", doc.AdditionalDocumentReference[2].DocumentDescription)
		assert.Equal(t, "10.00", doc.AdditionalDocumentReference[3].DocumentDescription)
		assert.Equal(t, "0.00", doc.AdditionalDocumentReference[4].DocumentDescription)
	})

	t.Run("debit note mode I omits RECT:IMPORTES even when preceding tax is present", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeDebitNote
		prevDate := cal.MakeDate(2026, 6, 1)
		vatRate := num.MakePercentage(21, 2)
		inv.Preceding = []*org.DocumentRef{
			{
				Series:    "F2026",
				Code:      "0000",
				IssueDate: &prevDate,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(10000, 2),
									Percent: &vatRate,
								},
							},
						},
					},
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.AdditionalDocumentReference, 2)
		assert.Equal(t, "R1", doc.AdditionalDocumentReference[0].DocumentTypeCode)
		assert.Equal(t, "I", doc.AdditionalDocumentReference[1].DocumentTypeCode)
	})
}

func TestImportDocumentRefs(t *testing.T) {
	t.Run("full import preserves non-default correction type R2 from RECT:TIPO", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeCorrective
		d := cal.MakeDate(2026, 6, 1)
		inv.Preceding = []*org.DocumentRef{{Series: "F2026", Code: "0001", IssueDate: &d}}
		inv.Tax = &bill.Tax{
			Ext: tax.MakeExtensions().Set(addon.ExtKeyCorrectionType, "R2"),
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		_, got := importUBLDoc(t, doc)
		assert.Equal(t, bill.InvoiceTypeCorrective, got.Type)
		assert.Equal(t, cbc.Code("R2"), got.Tax.Ext.Get(addon.ExtKeyCorrectionType))
		assert.Equal(t, cbc.Code("S"), got.Tax.Ext.Get(addon.ExtKeyCorrectionMode))
	})

	t.Run("mode S RECT:IMPORTES without surcharge round-trips preceding[0].tax", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeCorrective
		d := cal.MakeDate(2026, 6, 1)
		inv.Preceding = []*org.DocumentRef{
			{
				Series:    "F2026",
				Code:      "0001",
				IssueDate: &d,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(50000, 2),
									Percent: num.NewPercentage(210, 3),
									Amount:  num.MakeAmount(10500, 2),
								},
							},
							Amount: num.MakeAmount(10500, 2),
						},
					},
					Sum: num.MakeAmount(10500, 2),
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		env, got := importUBLDoc(t, doc)
		require.Len(t, got.Preceding, 1)
		require.NotNil(t, got.Preceding[0].Tax)
		assert.Equal(t, "500.00", got.Preceding[0].Tax.Categories[0].Rates[0].Base.String())
		assert.Equal(t, "105.00", got.Preceding[0].Tax.Categories[0].Amount.String())

		// Re-export must reproduce the exact three RECT:IMPORTES values.
		reDoc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		gotXML, err := goblubl.Encode(reDoc)
		require.NoError(t, err)
		expXML, err := goblubl.Encode(doc)
		require.NoError(t, err)
		assert.Equal(t, string(expXML), string(gotXML))
	})

	t.Run("mode S RECT:IMPORTES with surcharge round-trips CuotaRecargo", func(t *testing.T) {
		inv := baseInvoice()
		inv.Type = bill.InvoiceTypeCorrective
		d := cal.MakeDate(2026, 6, 1)
		inv.Preceding = []*org.DocumentRef{
			{
				Series:    "F2026",
				Code:      "0001",
				IssueDate: &d,
				Tax: &tax.Total{
					Categories: []*tax.CategoryTotal{
						{
							Code: tax.CategoryVAT,
							Rates: []*tax.RateTotal{
								{
									Base:    num.MakeAmount(50000, 2),
									Percent: num.NewPercentage(210, 3),
									Amount:  num.MakeAmount(10500, 2),
									Surcharge: &tax.RateTotalSurcharge{
										Percent: num.MakePercentage(52, 3),
										Amount:  num.MakeAmount(2600, 2),
									},
								},
							},
							Amount:    num.MakeAmount(10500, 2),
							Surcharge: num.NewAmount(2600, 2),
						},
					},
					Sum: num.MakeAmount(13100, 2),
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		env, got := importUBLDoc(t, doc)
		require.Len(t, got.Preceding, 1)
		require.NotNil(t, got.Preceding[0].Tax)
		require.NotNil(t, got.Preceding[0].Tax.Categories[0].Surcharge)
		assert.Equal(t, "26.00", got.Preceding[0].Tax.Categories[0].Surcharge.String())

		reDoc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		gotXML, err := goblubl.Encode(reDoc)
		require.NoError(t, err)
		expXML, err := goblubl.Encode(doc)
		require.NoError(t, err)
		assert.Equal(t, string(expXML), string(gotXML))
	})

	t.Run("mode S keeps the tax amount of several rates", func(t *testing.T) {
		for _, tc := range []struct{ base, amount string }{
			{"72345.67", "13093.83"},
			{"3000000.00", "410000.00"},
		} {
			inv := baseInvoice()
			inv.Type = bill.InvoiceTypeCorrective
			d := cal.MakeDate(2026, 6, 1)
			inv.Preceding = []*org.DocumentRef{{Series: "F2026", Code: "0001", IssueDate: &d}}
			doc, _ := exportWithFormat(t, inv, spfeubl.Format)
			for code, amount := range map[string]string{"Base": tc.base, "Cuota": tc.amount, "CuotaRecargo": "0.00"} {
				doc.AdditionalDocumentReference = append(doc.AdditionalDocumentReference, goblubl.Reference{
					ID:                  goblubl.IDType{Value: "urn:aeat:names:specification:schema:RECT:IMPORTES"},
					DocumentTypeCode:    code,
					DocumentDescription: amount,
				})
			}
			_, got := importUBLDoc(t, doc)
			require.NotNil(t, got.Preceding[0].Tax)
			assert.Equal(t, tc.base, got.Preceding[0].Tax.Categories[0].Rates[0].Base.String())
			assert.Equal(t, tc.amount, got.Preceding[0].Tax.Categories[0].Amount.String())
		}
	})
}

func TestExportPaidDate(t *testing.T) {
	t.Run("multiple advances covering total picks the latest date", func(t *testing.T) {
		inv := baseInvoice()
		d1 := cal.MakeDate(2026, 6, 14)
		d2 := cal.MakeDate(2026, 6, 10)
		inv.Payment.Advances = []*pay.Record{
			{Date: &d1, Description: "Second payment", Amount: num.MakeAmount(6100, 2)},
			{Date: &d2, Description: "First payment", Amount: num.MakeAmount(6000, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.PrepaidPayment, 1)
		assert.Empty(t, doc.PrepaidPayment[0].ID)
		require.NotNil(t, doc.PrepaidPayment[0].PaidDate)
		assert.Equal(t, "2026-06-14", *doc.PrepaidPayment[0].PaidDate)
	})

	t.Run("partial advance writes nothing", func(t *testing.T) {
		inv := baseInvoice()
		d := cal.MakeDate(2026, 6, 10)
		inv.Payment.Advances = []*pay.Record{
			{Date: &d, Description: "Partial", Amount: num.MakeAmount(5000, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Empty(t, doc.PrepaidPayment)
	})

	t.Run("advance dated after issue date is written", func(t *testing.T) {
		inv := baseInvoice()
		d1 := cal.MakeDate(2026, 6, 10)
		d2 := cal.MakeDate(2026, 6, 16)
		inv.Payment.Advances = []*pay.Record{
			{Date: &d1, Description: "First", Amount: num.MakeAmount(6000, 2)},
			{Date: &d2, Description: "After issue", Amount: num.MakeAmount(6100, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.PrepaidPayment, 1)
		require.NotNil(t, doc.PrepaidPayment[0].PaidDate)
		assert.Equal(t, "2026-06-16", *doc.PrepaidPayment[0].PaidDate)
	})

	t.Run("advance without date writes nothing", func(t *testing.T) {
		inv := baseInvoice()
		d1 := cal.MakeDate(2026, 6, 10)
		inv.Payment.Advances = []*pay.Record{
			{Date: &d1, Description: "First", Amount: num.MakeAmount(6000, 2)},
			{Description: "Undated", Amount: num.MakeAmount(6100, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Empty(t, doc.PrepaidPayment)
	})

	t.Run("negative payable total with positive advance writes nothing", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Quantity = num.MakeAmount(-1, 0)
		d := cal.MakeDate(2026, 6, 10)
		inv.Payment.Advances = []*pay.Record{
			{Date: &d, Description: "Small advance", Amount: num.MakeAmount(1000, 2)},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		assert.Empty(t, doc.PrepaidPayment)
	})
}

func TestImportPaidDate(t *testing.T) {
	t.Run("skips PrepaidPayment without PaidDate and reads the next one", func(t *testing.T) {
		inv := baseInvoice()
		paid := cal.MakeDate(2026, 6, 15)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{
					Date:        &paid,
					Description: "Pago completo",
					Amount:      num.MakeAmount(12100, 2),
				},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		blank := "   "
		padded := " 2026-06-15 "
		doc.PrepaidPayment = []goblubl.PrepaidPayment{
			{PaidDate: nil},
			{PaidDate: &blank},
			{PaidDate: &padded},
		}

		_, got := importUBLDoc(t, doc)
		require.Len(t, got.Payment.Advances, 1)
		require.NotNil(t, got.Payment.Advances[0].Date)
		assert.Equal(t, "2026-06-15", got.Payment.Advances[0].Date.String())
	})
}

func TestExportParties(t *testing.T) {
	t.Run("foreign buyer keeps VAT scheme", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer = &org.Party{
			Name:  "Client France SAS",
			TaxID: &tax.Identity{Country: l10n.FR.Tax(), Code: "44732829320"},
			Addresses: []*org.Address{
				{
					Street:   "10 Rue de Rivoli",
					Locality: "Paris",
					Code:     "75001",
					Country:  l10n.FR.ISO(),
				},
			},
		}

		// The addon refuses a foreign buyer tax ID (BT-47, BT-48), but the
		// format itself does not validate.
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		require.Len(t, doc.AccountingCustomerParty.Party.PartyTaxScheme, 1)
		pts := doc.AccountingCustomerParty.Party.PartyTaxScheme[0]
		assert.Equal(t, "FR44732829320", pts.CompanyID.Value)
		assert.Nil(t, pts.CompanyID.SchemeID)
		assert.Equal(t, "VAT", pts.TaxScheme.ID.Value)
	})

	t.Run("Spanish tax ID with scheme VAT", func(t *testing.T) {
		inv := baseInvoice()
		inv.Supplier.TaxID.Scheme = tax.CategoryVAT
		inv.Supplier.Identities = []*org.Identity{
			{Scope: org.IdentityScopeLegal, Code: inv.Supplier.TaxID.Code},
		}
		inv.Customer.TaxID.Scheme = tax.CategoryVAT

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		sup := doc.AccountingSupplierParty.Party
		require.Len(t, sup.PartyTaxScheme, 1)
		assert.Equal(t, inv.Supplier.TaxID.String(), sup.PartyTaxScheme[0].CompanyID.Value)
		assert.Nil(t, sup.PartyTaxScheme[0].CompanyID.SchemeID)
		assert.Equal(t, "VAT", sup.PartyTaxScheme[0].TaxScheme.ID.Value)
		assert.Equal(t, inv.Supplier.TaxID.String(), sup.PartyLegalEntity.CompanyID.Value)
		assert.Equal(t, inv.Customer.TaxID.String(), doc.AccountingCustomerParty.Party.PartyTaxScheme[0].CompanyID.Value)

		_, got := importUBLDoc(t, doc)
		assert.Equal(t, inv.Supplier.TaxID, got.Supplier.TaxID)
		require.Len(t, got.Supplier.Identities, 1)
		assert.Equal(t, inv.Supplier.TaxID.Code, got.Supplier.Identities[0].Code)
		assert.Equal(t, inv.Customer.TaxID, got.Customer.TaxID)
	})

	t.Run("third-party issuer with Spanish NIF", func(t *testing.T) {
		inv := baseInvoice()
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{
				Name:  "Gestoría Tercero S.L.",
				TaxID: &tax.Identity{Country: l10n.ES.Tax(), Code: "B11223344"},
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		spp := doc.AccountingSupplierParty.Party.ServiceProviderParty
		require.NotNil(t, spp)
		require.NotNil(t, spp.ServiceTypeCode)
		assert.Equal(t, "FacturaciónPorTercero", *spp.ServiceTypeCode)
		require.Len(t, spp.Party.PartyTaxScheme, 1)
		pts := spp.Party.PartyTaxScheme[0]
		assert.Equal(t, "B11223344", pts.CompanyID.Value)
		require.NotNil(t, pts.CompanyID.SchemeID)
		assert.Equal(t, "FC", *pts.CompanyID.SchemeID)
		assert.Equal(t, "LOC", pts.TaxScheme.ID.Value)
	})

	t.Run("customer without tax scheme entry is safe", func(t *testing.T) {
		inv := baseInvoice()
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		doc.AccountingCustomerParty.Party.PartyTaxScheme = nil
		require.NoError(t, spfeubl.Format.ExportFuncs[0](&spfeubl.Format, env, doc))
		assert.Empty(t, doc.AccountingCustomerParty.Party.PartyTaxScheme)
	})
}

func TestImportParties(t *testing.T) {
	t.Run("foreign buyer keeps VAT tax_id and no LOC conversion runs", func(t *testing.T) {
		inv := baseInvoice()
		inv.Customer = &org.Party{
			Name:  "Client France SAS",
			TaxID: &tax.Identity{Country: l10n.FR.Tax(), Code: "44732829320"},
			Addresses: []*org.Address{
				{
					Street:   "10 Rue de Rivoli",
					Locality: "Paris",
					Code:     "75001",
					Country:  l10n.FR.ISO(),
				},
			},
		}

		// A received invoice: the import does not validate, so a foreign buyer
		// the addon refuses (BT-47, BT-48) still comes in.
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		_, got := importUBLDoc(t, doc)
		require.NotNil(t, got.Customer.TaxID)
		assert.Equal(t, l10n.FR.Tax(), got.Customer.TaxID.Country)
		assert.Equal(t, cbc.Code("44732829320"), got.Customer.TaxID.Code)
	})

	t.Run("local tax number that is not a Spanish NIF", func(t *testing.T) {
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		scheme := "0204"
		doc.AccountingCustomerParty.Party.PartyTaxScheme[0].CompanyID = &goblubl.IDType{SchemeID: &scheme, Value: "991-12345-67"}
		_, got := importUBLDoc(t, doc)
		assert.Nil(t, got.Customer.TaxID)
		assert.Contains(t, got.Customer.Identities, &org.Identity{Scope: org.IdentityScopeTax, Country: l10n.ES.ISO(), Code: "991-12345-67"})
	})
}

func TestExportLines(t *testing.T) {
	t.Run("REGI, RCAT and INFO attributes in order", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Label: "Colour",
				Text:  "blue",
			},
			{
				Label:  "Weight",
				Amount: num.NewAmount(5, 0),
				Unit:   org.UnitKilogram,
			},
			{
				Key:  "material",
				Text: "Recycled paper",
			},
			{
				Key:   "cadastral-reference",
				Label: "Referencia catastral",
				Ext:   tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyPropertySituation: addon.PropertyNoReference}),
			},
		}
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason: "Impuesto hidrocarburos",
				Amount: num.MakeAmount(1000, 2),
				Ext:    tax.ExtensionsOf(cbc.CodeMap{addon.ExtKeyChargeTax: addon.ChargeTaxHydrocarbons}),
			},
		}
		inv.Lines[0].Discounts = []*bill.LineDiscount{
			{
				Reason: "Descuento comercial",
				Amount: num.MakeAmount(500, 2),
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.Len(t, doc.InvoiceLines, 1)
		line := doc.InvoiceLines[0]

		require.NotNil(t, line.Item.AdditionalItemProperty)
		props := *line.Item.AdditionalItemProperty
		require.Len(t, props, 5)

		assert.Equal(t, goblubl.AdditionalItemProperty{
			Name:           "urn:aeat:names:specification:schema:lin:REGI",
			Value:          "01",
			ValueQualifier: []string{"IVA"},
		}, props[0])
		assert.Equal(t, goblubl.AdditionalItemProperty{
			Name:  "urn:aeat:names:specification:schema:lin:INFO",
			Value: "blue",
		}, props[1])
		assert.Equal(t, goblubl.AdditionalItemProperty{
			Name:  "urn:aeat:names:specification:schema:lin:INFO",
			Value: "5 kg",
		}, props[2])
		assert.Equal(t, goblubl.AdditionalItemProperty{
			Name:  "urn:aeat:names:specification:schema:lin:INFO",
			Value: "Recycled paper",
		}, props[3])
		assert.Equal(t, goblubl.AdditionalItemProperty{
			Name:           "urn:aeat:names:specification:schema:lin:RCAT",
			Value:          "-",
			ValueQualifier: []string{"03"},
		}, props[4])

		require.Len(t, line.AllowanceCharge, 2)
		require.Len(t, line.AllowanceCharge[0].TaxCategory, 1)
		assert.Equal(t, "IEH", line.AllowanceCharge[0].TaxCategory[0].TaxScheme.TaxTypeCode.Value)
		assert.Nil(t, line.AllowanceCharge[1].TaxCategory)
	})

	t.Run("REGI skips a retained tax", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Taxes = tax.Set{
			{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro},
			{Category: tax.CategoryVAT, Rate: "general"},
		}
		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		require.NotNil(t, doc.InvoiceLines[0].Item.AdditionalItemProperty)
		props := *doc.InvoiceLines[0].Item.AdditionalItemProperty
		require.Len(t, props, 1)
		assert.Equal(t, []string{"IVA"}, props[0].ValueQualifier)
	})

	t.Run("line without regime key writes no properties", func(t *testing.T) {
		inv := baseInvoice()
		env, err := gobl.Envelop(inv)
		require.NoError(t, err)
		doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)

		inv = env.Extract().(*bill.Invoice)
		inv.Lines[0].Taxes[0].Ext = inv.Lines[0].Taxes[0].Ext.Delete(addon.ExtKeyRegime)
		require.NoError(t, spfeubl.Format.ExportFuncs[0](&spfeubl.Format, env, doc))
		assert.Nil(t, doc.InvoiceLines[0].Item.AdditionalItemProperty)
	})
}

func TestImportLines(t *testing.T) {
	t.Run("reads non-default line charge tax type IEH, INFO, RCAT, non-SPFE property, and a second REGI", func(t *testing.T) {
		inv := baseInvoice()
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason: "Impuesto sobre hidrocarburos",
				Amount: num.MakeAmount(1500, 2),
				Ext:    tax.MakeExtensions().Set(addon.ExtKeyChargeTax, "IEH"),
			},
		}
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Label: "Local",
				Text:  "9872023VH5797S0001WX",
				Ext:   tax.MakeExtensions().Set(addon.ExtKeyPropertySituation, "01"),
			},
			{
				Label: "Color",
				Text:  "Azul",
			},
		}

		doc, _ := exportWithFormat(t, inv, spfeubl.Format)
		// Append a second REGI and a non-SPFE property.
		props := append(*doc.InvoiceLines[0].Item.AdditionalItemProperty,
			goblubl.AdditionalItemProperty{
				Name:           "urn:aeat:names:specification:schema:lin:REGI",
				Value:          "07",
				ValueQualifier: []string{"IVA"},
			},
			goblubl.AdditionalItemProperty{
				Name:  "Extra",
				Value: "Valor",
			},
		)
		doc.InvoiceLines[0].Item.AdditionalItemProperty = &props

		_, got := importUBLDoc(t, doc)
		require.Len(t, got.Lines, 1)
		assert.Equal(t, cbc.Code("01"), got.Lines[0].Taxes[0].Ext.Get(addon.ExtKeyRegime))
		assert.Equal(t, cbc.Code("07"), got.Lines[0].Taxes[0].Ext.Get(addon.ExtKeyRegimeAdditional))
		require.Len(t, got.Lines[0].Charges, 1)
		assert.Equal(t, cbc.Code("IEH"), got.Lines[0].Charges[0].Ext.Get(addon.ExtKeyChargeTax))

		require.Len(t, got.Lines[0].Item.Attributes, 3)
		assert.Equal(t, "RCAT", got.Lines[0].Item.Attributes[0].Label)
		assert.Equal(t, "9872023VH5797S0001WX", got.Lines[0].Item.Attributes[0].Text)
		assert.Equal(t, cbc.Code("01"), got.Lines[0].Item.Attributes[0].Ext.Get(addon.ExtKeyPropertySituation))
		assert.Equal(t, "INFO", got.Lines[0].Item.Attributes[1].Label)
		assert.Equal(t, "Azul", got.Lines[0].Item.Attributes[1].Text)
		assert.Equal(t, "Extra", got.Lines[0].Item.Attributes[2].Label)
		assert.Equal(t, "Valor", got.Lines[0].Item.Attributes[2].Text)
	})

	t.Run("preserves foreign item properties with ValueQuantity as built by base parser, in order", func(t *testing.T) {
		doc, _ := exportWithFormat(t, baseInvoice(), spfeubl.Format)
		props := []goblubl.AdditionalItemProperty{
			{
				Name:           " urn:aeat:names:specification:schema:lin:REGI ",
				Value:          " 07 ",
				ValueQualifier: []string{" IVA "},
			},
			{
				Name:          "Weight",
				Value:         "ignored-when-quantity-set",
				ValueQuantity: &goblubl.Quantity{UnitCode: "KGM", Value: "12.5"},
			},
			{
				Name:          "Length",
				ValueQuantity: &goblubl.Quantity{UnitCode: "MTR", Value: "3"},
			},
			{
				Name:  " urn:aeat:names:specification:schema:lin:INFO ",
				Value: " Nota libre ",
			},
			{
				Name:          "urn:aeat:names:specification:schema:lin:INFO",
				ValueQuantity: &goblubl.Quantity{UnitCode: "KGM", Value: "2"},
			},
		}
		doc.InvoiceLines[0].Item.AdditionalItemProperty = &props

		_, got := importUBLDoc(t, doc)
		require.Len(t, got.Lines, 1)
		assert.Equal(t, cbc.Code("07"), got.Lines[0].Taxes[0].Ext.Get(addon.ExtKeyRegime))

		attrs := got.Lines[0].Item.Attributes
		require.Len(t, attrs, 4)
		assert.Equal(t, "Weight", attrs[0].Label)
		require.NotNil(t, attrs[0].Amount)
		assert.Equal(t, "12.5", attrs[0].Amount.String())
		assert.Equal(t, org.UnitKilogram, attrs[0].Unit)
		assert.Empty(t, attrs[0].Text)

		assert.Equal(t, "Length", attrs[1].Label)
		require.NotNil(t, attrs[1].Amount)
		assert.Equal(t, "3", attrs[1].Amount.String())
		assert.Equal(t, org.UnitMetre, attrs[1].Unit)
		assert.Empty(t, attrs[1].Text)

		assert.Equal(t, "INFO", attrs[2].Label)
		assert.Equal(t, "Nota libre", attrs[2].Text)

		assert.Equal(t, "INFO", attrs[3].Label)
		require.NotNil(t, attrs[3].Amount)
		assert.Equal(t, "2", attrs[3].Amount.String())
		assert.Equal(t, org.UnitKilogram, attrs[3].Unit)
	})
}

func TestImportPlainDocumentWithoutSpanishElements(t *testing.T) {
	raw := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:CustomizationID>urn:cen.eu:en16931:2026#conformant#urn:aeat.es:spfe:1.0.0:extended</cbc:CustomizationID>
  <cbc:ProfileID>urn:aeat:names:specification:schema:profile:B2B</cbc:ProfileID>
  <cbc:ID>PLAIN-001</cbc:ID>
  <cbc:IssueDate>2026-06-15</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName><cbc:Name>Plain Seller</cbc:Name></cac:PartyName>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName><cbc:Name>Plain Buyer</cbc:Name></cac:PartyName>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">0.00</cbc:TaxAmount>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">100.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">100.00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">100.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="C62">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item><cbc:Name>Service</cbc:Name></cac:Item>
    <cac:Price><cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount></cac:Price>
  </cac:InvoiceLine>
</Invoice>`)

	doc, err := goblubl.Decode(raw)
	require.NoError(t, err)
	env, err := goblubl.Import(doc)
	require.NoError(t, err)
	inv, ok := env.Extract().(*bill.Invoice)
	require.True(t, ok)
	assert.Equal(t, bill.InvoiceTypeStandard, inv.Type)
	assert.Equal(t, cbc.Code("PLAIN-001"), inv.Code)
	assert.Nil(t, inv.Supplier.TaxID)
	assert.Nil(t, inv.Customer.TaxID)
	assert.False(t, inv.HasTags(tax.TagBypass))
}
