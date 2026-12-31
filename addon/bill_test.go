package addon

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/iso"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeRounding(t *testing.T) {
	t.Run("invoice without tax gets currency rounding", func(t *testing.T) {
		inv := new(bill.Invoice)
		normalizeInvoice(inv)
		require.NotNil(t, inv.Tax)
		assert.Equal(t, tax.RoundingRuleCurrency, inv.Tax.Rounding)
	})

	t.Run("calculated invoice without tax gets currency rounding", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Tax = nil
		require.NoError(t, inv.Calculate())
		require.NotNil(t, inv.Tax)
		assert.Equal(t, tax.RoundingRuleCurrency, inv.Tax.Rounding)
	})

	t.Run("precise is replaced", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Tax = &bill.Tax{Rounding: tax.RoundingRulePrecise}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, tax.RoundingRuleCurrency, inv.Tax.Rounding)
	})

	t.Run("other tax fields stay", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax = &bill.Tax{
			Rounding: tax.RoundingRulePrecise,
			Point:    tax.PointIssue,
			Ext:      tax.ExtensionsOf(cbc.CodeMap{ExtKeyCorrectionType: CorrectionTypeR2}),
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, tax.RoundingRuleCurrency, inv.Tax.Rounding)
		assert.Equal(t, tax.PointIssue, inv.Tax.Point)
		assert.Equal(t, CorrectionTypeR2, inv.Tax.Ext.Get(ExtKeyCorrectionType))
	})
}

func TestNormalizeCorrectionExt(t *testing.T) {
	t.Run("standard invoice gets no correction extensions", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Tax.Ext.Get(ExtKeyCorrectionType))
		assert.Empty(t, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
	})

	t.Run("credit note defaults to R1 and I", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCreditNote
		require.NoError(t, inv.Calculate())
		assert.Equal(t, CorrectionTypeR1, inv.Tax.Ext.Get(ExtKeyCorrectionType))
		assert.Equal(t, CorrectionModeDifferences, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("debit note defaults to R1 and I", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeDebitNote
		require.NoError(t, inv.Calculate())
		assert.Equal(t, CorrectionTypeR1, inv.Tax.Ext.Get(ExtKeyCorrectionType))
		assert.Equal(t, CorrectionModeDifferences, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("corrective invoice defaults to R1 and S", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCorrective
		require.NoError(t, inv.Calculate())
		assert.Equal(t, CorrectionTypeR1, inv.Tax.Ext.Get(ExtKeyCorrectionType))
		assert.Equal(t, CorrectionModeSubstitution, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("preserves the correction type and sets the mode of the invoice type", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCorrective
		inv.Tax = &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				ExtKeyCorrectionType: CorrectionTypeR4,
				ExtKeyCorrectionMode: CorrectionModeDifferences,
			}),
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, CorrectionTypeR4, inv.Tax.Ext.Get(ExtKeyCorrectionType))
		assert.Equal(t, CorrectionModeSubstitution, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
		assert.NoError(t, rules.Validate(inv))
	})
}

func TestCorrectInvoice(t *testing.T) {
	inv := testInvoiceStandard(t)
	require.NoError(t, inv.Calculate())
	require.NoError(t, inv.Correct(bill.Corrective, bill.WithCopyTax(), bill.WithExtension(ExtKeyCorrectionType, CorrectionTypeR2)))
	assert.NoError(t, rules.Validate(inv))
	assert.Equal(t, CorrectionTypeR2, inv.Tax.Ext.Get(ExtKeyCorrectionType))
	assert.Equal(t, CorrectionModeSubstitution, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
	require.Len(t, inv.Preceding, 1)
	assert.Empty(t, inv.Preceding[0].Ext.Get(ExtKeyCorrectionType))
	assert.NotNil(t, inv.Preceding[0].Tax)

	inv.Code = "C-1"
	require.NoError(t, inv.Correct(bill.Credit))
	assert.Equal(t, CorrectionTypeR1, inv.Tax.Ext.Get(ExtKeyCorrectionType), "not the type of the corrected invoice")
}

func TestNormalizeLegalIdentity(t *testing.T) {
	t.Run("adds NIF without ISO scheme when seller has no legal identity", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		require.NoError(t, inv.Calculate())
		require.Len(t, inv.Supplier.Identities, 1)
		id := inv.Supplier.Identities[0]
		assert.Equal(t, org.IdentityScopeLegal, id.Scope)
		assert.Equal(t, cbc.Code("B98602642"), id.Code)
		assert.False(t, id.Ext.Has(iso.ExtKeySchemeID))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("keeps existing unscoped identity untouched and appends NIF legal identity", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		existing := &org.Identity{
			Key:  org.IdentityKeyGLN,
			Code: "8412345678901",
		}
		inv.Supplier.Identities = []*org.Identity{existing}
		require.NoError(t, inv.Calculate())
		require.Len(t, inv.Supplier.Identities, 2)
		assert.Equal(t, cbc.Code("8412345678901"), inv.Supplier.Identities[0].Code)
		assert.Equal(t, cbc.KeyEmpty, inv.Supplier.Identities[0].Scope)
		assert.Equal(t, org.IdentityScopeLegal, inv.Supplier.Identities[1].Scope)
		assert.Equal(t, cbc.Code("B98602642"), inv.Supplier.Identities[1].Code)
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("adds none to a NIF-IVA", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.TaxID.Scheme = tax.CategoryVAT
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Supplier.Identities)
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("does not touch existing legal identity even if conflicting", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.Identities = []*org.Identity{
			{
				Scope: org.IdentityScopeLegal,
				Code:  "OTHER123",
			},
		}
		require.NoError(t, inv.Calculate())
		require.Len(t, inv.Supplier.Identities, 1)
		assert.Equal(t, cbc.Code("OTHER123"), inv.Supplier.Identities[0].Code)
		assert.Equal(t, org.IdentityScopeLegal, inv.Supplier.Identities[0].Scope)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-12")
	})

	t.Run("adds NIF to the customer", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		require.NoError(t, inv.Calculate())
		require.Len(t, inv.Customer.Identities, 1)
		assert.Equal(t, org.IdentityScopeLegal, inv.Customer.Identities[0].Scope)
		assert.Equal(t, inv.Customer.TaxID.Code, inv.Customer.Identities[0].Code)
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("does not modify third-party issuer", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{
				Name: "Tercero Emisor S.L.",
				TaxID: &tax.Identity{
					Country: l10n.ES.Tax(),
					Code:    "B12345674",
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Ordering.Issuer.Identities)
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("ignores non-ES or empty tax ID", func(t *testing.T) {
		normalizeLegalIdentity(nil)
		p := &org.Party{}
		normalizeLegalIdentity(p)
		assert.Empty(t, p.Identities)

		p.TaxID = &tax.Identity{Country: l10n.FR.Tax(), Code: "732829320"}
		normalizeLegalIdentity(p)
		assert.Empty(t, p.Identities)

		p.TaxID = &tax.Identity{Country: l10n.ES.Tax(), Code: ""}
		normalizeLegalIdentity(p)
		assert.Empty(t, p.Identities)
	})
}

func TestNormalizeLineCharge(t *testing.T) {
	t.Run("defaults to RESTO", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason: "Embalaje especial",
				Amount: num.MakeAmount(1500, 2),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, ChargeTaxResto, inv.Lines[0].Charges[0].Ext.Get(ExtKeyChargeTax))
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("preserves user-supplied L9 tax type", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason: "Impuesto especial electricidad",
				Amount: num.MakeAmount(500, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyChargeTax: ChargeTaxElectricity,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, ChargeTaxElectricity, inv.Lines[0].Charges[0].Ext.Get(ExtKeyChargeTax))
		assert.NoError(t, rules.Validate(inv))
	})
}

func TestPeriodRules(t *testing.T) {
	t.Run("valid same-month period ending on issue date", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.IssueDate = cal.MakeDate(2026, 6, 30)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 1),
				End:   cal.NewDate(2026, 6, 30),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("period with start only fails BR-ES-2", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 1),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-27")
		assert.Contains(t, err.Error(), "BR-ES-2")
	})

	t.Run("period with end only fails BR-ES-2", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				End: cal.NewDate(2026, 6, 10),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-26")
		assert.Contains(t, err.Error(), "BR-ES-2")
	})

	t.Run("period spanning two months fails BR-ES-3", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 5, 15),
				End:   cal.NewDate(2026, 6, 15),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-28")
		assert.Contains(t, err.Error(), "BR-ES-3")
	})

	t.Run("period spanning two years with same month fails BR-ES-3", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2025, 6, 1),
				End:   cal.NewDate(2026, 6, 15),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-28")
	})

	t.Run("period starting and ending on the same day passes the addon", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 10),
				End:   cal.NewDate(2026, 6, 10),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("one-day period dated on the issue date passes the addon", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 15),
				End:   cal.NewDate(2026, 6, 15),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("tax point needs a period", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Tax = &bill.Tax{Point: tax.PointDelivery}
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-INVOICE-37")

		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 1),
				End:   cal.NewDate(2026, 6, 15),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("period end before start is refused by core GOBL-CAL-PERIOD-10", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 12),
				End:   cal.NewDate(2026, 6, 10),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-CAL-PERIOD-10")
	})

	t.Run("period end after issue date fails BR-ES-5", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Period: &cal.Period{
				Start: cal.NewDate(2026, 6, 1),
				End:   cal.NewDate(2026, 6, 16),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-34")
		assert.Contains(t, err.Error(), "BR-ES-5")
	})
}

func TestPrecedingInvoiceRules(t *testing.T) {
	t.Run("preceding without issue date fails BR-ES-7", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Preceding = []*org.DocumentRef{
			{Code: "0001"},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-03")
		assert.Contains(t, err.Error(), "BR-ES-7")
	})

	t.Run("preceding issue date on same day as invoice passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Preceding = []*org.DocumentRef{
			{
				Code:      "0001",
				IssueDate: cal.NewDate(2026, 6, 15),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("preceding issue date after invoice issue date fails BR-ES-CO-9", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Preceding = []*org.DocumentRef{
			{
				Code:      "0001",
				IssueDate: cal.NewDate(2026, 6, 16),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-04")
		assert.Contains(t, err.Error(), "BR-ES-CO-9")
	})

	t.Run("nil and empty preceding entries do not panic", func(t *testing.T) {
		inv := &bill.Invoice{
			IssueDate: cal.MakeDate(2026, 6, 15),
			Preceding: []*org.DocumentRef{nil, {}},
		}
		assert.True(t, invoicePrecedingDatesValid(inv))
	})
}

func TestPartyLegalIdentityRules(t *testing.T) {
	t.Run("customer legal identity matching NIF passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.Identities = []*org.Identity{
			{
				Scope: org.IdentityScopeLegal,
				Code:  "A12345674",
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("customer legal identity not matching NIF fails SPFE-CORE-29", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.Identities = []*org.Identity{
			{
				Scope: org.IdentityScopeLegal,
				Code:  "WRONG999",
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-21")
		assert.Contains(t, err.Error(), "SPFE-CORE-29")
	})

	t.Run("foreign customer tax ID fails BT-47 and BT-48, not SPFE-CORE-29", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.TaxID = &tax.Identity{
			Country: l10n.DE.Tax(),
			Code:    "111111125",
		}
		inv.Customer.Addresses[0] = &org.Address{
			Street:  "Friedrichstrasse 1",
			Country: l10n.DE.ISO(),
		}
		inv.Customer.Identities = []*org.Identity{
			{
				Scope: org.IdentityScopeLegal,
				Code:  "HRB12345",
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-19")
		assert.Contains(t, err.Error(), "BT-47, BT-48")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-21")
	})

	t.Run("foreign supplier tax ID fails BT-31 and BT-32, not BR-ES-CO-10", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.TaxID = &tax.Identity{
			Country: l10n.DE.Tax(),
			Code:    "111111125",
		}
		inv.Supplier.Identities = []*org.Identity{
			{
				Scope: org.IdentityScopeLegal,
				Code:  "HRB12345",
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-11")
		assert.Contains(t, err.Error(), "BT-31, BT-32")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-12")
	})

	t.Run("foreign third-party issuer tax ID fails", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{
				Name: "Drittaussteller GmbH",
				TaxID: &tax.Identity{
					Country: l10n.DE.Tax(),
					Code:    "111111125",
				},
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-31")
		assert.Contains(t, err.Error(), "$.ordering.issuer.tax_id.country")
	})

	t.Run("third-party issuer legal identity matching NIF passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{
				Name: "Tercero Emisor S.L.",
				TaxID: &tax.Identity{
					Country: l10n.ES.Tax(),
					Code:    "B12345674",
				},
				Identities: []*org.Identity{
					{
						Scope: org.IdentityScopeLegal,
						Code:  "B12345674",
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("third-party issuer legal identity not matching NIF fails SPFE-CORE-30", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{
				Name: "Tercero Emisor S.L.",
				TaxID: &tax.Identity{
					Country: l10n.ES.Tax(),
					Code:    "B12345674",
				},
				Identities: []*org.Identity{
					{
						Scope: org.IdentityScopeLegal,
						Code:  "OTHER999",
					},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-33")
		assert.Contains(t, err.Error(), "SPFE-CORE-30")
	})
}

func TestAddressRules(t *testing.T) {
	t.Run("supplier missing street fails BR-ES-8", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.Addresses[0].Street = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-13")
		assert.Contains(t, err.Error(), "BR-ES-8")
	})

	t.Run("ES supplier missing locality, code and region fails BR-ES-9", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.Addresses[0].Locality = ""
		inv.Supplier.Addresses[0].Code = ""
		inv.Supplier.Addresses[0].Region = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-14")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-15")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-16")
		assert.Contains(t, err.Error(), "BR-ES-9")
	})

	t.Run("customer missing street fails BR-ES-10", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.Addresses[0].Street = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-22")
		assert.Contains(t, err.Error(), "BR-ES-10")
	})

	t.Run("ES customer missing locality, code and region fails BR-ES-11", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.Addresses[0].Locality = ""
		inv.Customer.Addresses[0].Code = ""
		inv.Customer.Addresses[0].Region = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-23")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-24")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-25")
		assert.Contains(t, err.Error(), "BR-ES-11")
	})

	t.Run("non-ES customer address only needs street and country", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.Addresses[0] = &org.Address{
			Street:  "10 Downing Street",
			Country: l10n.GB.ISO(),
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("incomplete second supplier ES address fails BR-ES-8 and BR-ES-9", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.Addresses = append(inv.Supplier.Addresses, &org.Address{
			Country: l10n.ES.ISO(),
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-13")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-14")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-15")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-16")
		assert.Contains(t, err.Error(), "supplier.addresses[1].street")
		assert.Contains(t, err.Error(), "supplier.addresses[1].locality")
		assert.Contains(t, err.Error(), "supplier.addresses[1].code")
		assert.Contains(t, err.Error(), "supplier.addresses[1].region")
	})

	t.Run("incomplete second customer ES address fails BR-ES-10 and BR-ES-11", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.Addresses = append(inv.Customer.Addresses, &org.Address{
			Country: l10n.ES.ISO(),
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-22")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-23")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-24")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-25")
		assert.Contains(t, err.Error(), "customer.addresses[1].street")
		assert.Contains(t, err.Error(), "customer.addresses[1].locality")
		assert.Contains(t, err.Error(), "customer.addresses[1].code")
		assert.Contains(t, err.Error(), "customer.addresses[1].region")
	})

	t.Run("second non-ES address without street fails only street rule", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.Addresses = append(inv.Supplier.Addresses, &org.Address{
			Country: l10n.FR.ISO(),
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-13")
		assert.Contains(t, err.Error(), "BR-ES-8")
		assert.Contains(t, err.Error(), "supplier.addresses[1].street")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-14")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-15")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-16")

		inv2 := testInvoiceStandard(t)
		inv2.Customer.Addresses = append(inv2.Customer.Addresses, &org.Address{
			Country: l10n.DE.ISO(),
		})
		require.NoError(t, inv2.Calculate())
		err = rules.Validate(inv2)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-22")
		assert.Contains(t, err.Error(), "BR-ES-10")
		assert.Contains(t, err.Error(), "customer.addresses[1].street")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-23")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-24")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-25")
	})

	t.Run("second non-ES address only needs street and country", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Supplier.Addresses = append(inv.Supplier.Addresses, &org.Address{
			Street:  "10 Rue de Rivoli",
			Country: l10n.FR.ISO(),
		})
		inv.Customer.Addresses = append(inv.Customer.Addresses, &org.Address{
			Street:  "Friedrichstrasse 1",
			Country: l10n.DE.ISO(),
		})
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})
}

func TestInvoiceNumberRule(t *testing.T) {
	t.Run("60 characters pass BR-ES-32", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Series = cbc.CodeEmpty
		inv.Code = cbc.Code(strings.Repeat("1", 60))
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("series not in ASCII fails BR-ES-32", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Series = "FÑ2026"
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-INVOICE-01")
	})

	t.Run("series and code count together", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Series = cbc.Code(strings.Repeat("F", 29))
		inv.Code = cbc.Code(strings.Repeat("1", 30))
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv), "60 with the hyphen between them")

		inv.Code += "1"
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-INVOICE-01")
	})
}

func TestDuePaymentTermsRule(t *testing.T) {
	due := func(t *testing.T, typ cbc.Key) *bill.Invoice {
		inv := testInvoiceStandard(t)
		inv.Type = typ
		inv.Payment = nil
		inv.Preceding = []*org.DocumentRef{{Code: "0001", IssueDate: cal.NewDate(2026, 6, 1)}}
		return inv
	}

	t.Run("debit note without payment fails BR-CO-25", func(t *testing.T) {
		inv := due(t, bill.InvoiceTypeDebitNote)
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-INVOICE-35")
	})

	t.Run("corrective invoice without terms fails BR-CO-25", func(t *testing.T) {
		inv := due(t, bill.InvoiceTypeCorrective)
		inv.Payment = &bill.PaymentDetails{Payee: &org.Party{Name: "Factor S.A."}}
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-INVOICE-36")
	})

	t.Run("negative corrective invoice needs no terms", func(t *testing.T) {
		inv := due(t, bill.InvoiceTypeCorrective)
		inv.Lines[0].Quantity = num.MakeAmount(-2, 0)
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("credit note needs no terms", func(t *testing.T) {
		inv := due(t, bill.InvoiceTypeCreditNote)
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})
}

func TestLineTaxRules(t *testing.T) {
	t.Run("line without taxes fails BR-CO-04", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = nil
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-LINE-01")
	})

	t.Run("line with only a withholding fails BR-CO-04", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Taxes = tax.Set{{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro}}
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-LINE-01")
	})
}

func TestCustomerTaxIDAndThirdPartyIssuerRules(t *testing.T) {
	t.Run("missing customer fails BR-07, BR-10", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer = nil
		require.NoError(t, inv.Calculate())
		assert.ErrorContains(t, rules.Validate(inv), "GOBL-ES-SPFE-BILL-INVOICE-17")
	})

	t.Run("customer missing tax_id fails BT-47, BT-48", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.TaxID = nil
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-18")
		assert.Contains(t, err.Error(), "BT-47, BT-48")
	})

	t.Run("customer empty tax_id code fails BT-47, BT-48", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Customer.TaxID.Code = ""
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-20")
		assert.Contains(t, err.Error(), "BT-47, BT-48")
	})

	t.Run("third-party issuer missing name and tax_id fails BT-ES-3 and BT-ES-4", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-29")
		assert.Contains(t, err.Error(), "BT-ES-3")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-30")
		assert.Contains(t, err.Error(), "BT-ES-4")
	})

	t.Run("third-party issuer empty tax_id code fails BT-ES-4", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Ordering = &bill.Ordering{
			Issuer: &org.Party{
				Name: "Tercero Emisor S.L.",
				TaxID: &tax.Identity{
					Country: l10n.ES.Tax(),
					Code:    "",
				},
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-32")
		assert.Contains(t, err.Error(), "BT-ES-4")
	})
}

func TestCorrectionExtensionRules(t *testing.T) {
	t.Run("invalid correction type fails BR-ES-29", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax = &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				ExtKeyCorrectionType: "R5",
			}),
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-06")
		assert.Contains(t, err.Error(), "BR-ES-29")
	})

	t.Run("invalid correction mode fails BR-ES-30", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCorrective
		require.NoError(t, inv.Calculate())
		inv.Tax.Ext = inv.Tax.Ext.Set(ExtKeyCorrectionMode, "X")
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-07")
		assert.Contains(t, err.Error(), "BR-ES-30")
	})

	t.Run("correction extensions on standard invoice fail SPFE-CORE-51", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Tax = &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				ExtKeyCorrectionType: CorrectionTypeR1,
				ExtKeyCorrectionMode: CorrectionModeSubstitution,
			}),
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-10")
		assert.Contains(t, err.Error(), "SPFE-CORE-51")
	})

	t.Run("document type outside list L1 fails", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		require.NoError(t, inv.Calculate())
		inv.Tax.Ext = inv.Tax.Ext.Set(untdid.ExtKeyDocumentType, "326")
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-05")
	})

	t.Run("missing correction extensions fail BR-ES-29 and BR-ES-30", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Type = bill.InvoiceTypeCorrective
		require.NoError(t, inv.Calculate())
		inv.Tax.Ext = inv.Tax.Ext.Delete(ExtKeyCorrectionType).Delete(ExtKeyCorrectionMode)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-08")
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-09")
	})
}

func TestCurrencyExchangeRateRule(t *testing.T) {
	t.Run("USD without exchange rate to EUR fails BT-6", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Currency = currency.USD
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-02")
		assert.Contains(t, err.Error(), "BT-6")
	})

	t.Run("USD with exchange rate to EUR passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Currency = currency.USD
		inv.ExchangeRates = []*currency.ExchangeRate{
			{
				From:   currency.USD,
				To:     currency.EUR,
				Amount: num.MakeAmount(92, 2),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})
}

func TestDiscountAndChargeRules(t *testing.T) {
	t.Run("document discount and charge without VAT, IGIC, or IPSI fail BR-32 and BR-37", func(t *testing.T) {
		for name, taxes := range map[string]tax.Set{
			"no taxes":           nil,
			"only a withholding": {{Category: es.TaxCategoryIRPF, Rate: es.TaxRatePro}},
		} {
			t.Run(name, func(t *testing.T) {
				inv := testInvoiceStandard(t)
				inv.Discounts = []*bill.Discount{
					{Reason: "Descuento comercial", Amount: num.MakeAmount(1000, 2), Taxes: taxes},
				}
				inv.Charges = []*bill.Charge{
					{Reason: "Gastos de envío", Amount: num.MakeAmount(1000, 2), Taxes: taxes},
				}
				require.NoError(t, inv.Calculate())
				err := rules.Validate(inv)
				assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-DISCOUNT-02")
				assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-CHARGE-02")
			})
		}
	})

	t.Run("document discount without reason fails BT-97 even with UNTDID code", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Discounts = []*bill.Discount{
			{
				Amount: num.MakeAmount(1000, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					untdid.ExtKeyAllowance: "95",
				}),
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-DISCOUNT-01")
		assert.Contains(t, err.Error(), "BT-97")

		inv.Discounts[0].Reason = "Descuento comercial"
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("document charge without reason fails BT-104 even with UNTDID code", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Charges = []*bill.Charge{
			{
				Amount: num.MakeAmount(1000, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					untdid.ExtKeyCharge: "FC",
				}),
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-CHARGE-01")
		assert.Contains(t, err.Error(), "BT-104")

		inv.Charges[0].Reason = "Gastos de envío"
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("document charge with an es-spfe-charge-tax outside L9 fails BT-ES-9", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Charges = []*bill.Charge{
			{
				Reason: "Impuesto especial sobre hidrocarburos",
				Amount: num.MakeAmount(1000, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyChargeTax: "INVALID",
				}),
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				},
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-CHARGE-03")
		assert.Contains(t, err.Error(), "BT-ES-9")

		inv.Charges[0].Ext = inv.Charges[0].Ext.Set(ExtKeyChargeTax, ChargeTaxOtherTaxesFees)
		assert.NoError(t, rules.Validate(inv))

		inv.Charges[0].Ext = inv.Charges[0].Ext.Delete(ExtKeyChargeTax)
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
		assert.Empty(t, inv.Charges[0].Ext.Get(ExtKeyChargeTax), "no default on a document charge")
	})

	t.Run("document charge with a tax type other than IMPTAS needs a percent (BR-ES-13)", func(t *testing.T) {
		charge := func(code cbc.Code, percent *num.Percentage) *bill.Invoice {
			inv := testInvoiceStandard(t)
			ch := &bill.Charge{
				Reason:  "Impuesto o tasa",
				Percent: percent,
				Taxes: tax.Set{
					{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				},
			}
			if percent == nil {
				ch.Amount = num.MakeAmount(1000, 2)
			}
			if code != cbc.CodeEmpty {
				ch.Ext = tax.ExtensionsOf(cbc.CodeMap{ExtKeyChargeTax: code})
			}
			inv.Charges = []*bill.Charge{ch}
			require.NoError(t, inv.Calculate())
			return inv
		}

		for _, code := range []cbc.Code{ChargeTaxHydrocarbons, ChargeTaxResto} {
			err := rules.Validate(charge(code, nil))
			require.Error(t, err, code)
			assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-CHARGE-04", code)
			assert.Contains(t, err.Error(), "BR-ES-13", code)
		}
		assert.NoError(t, rules.Validate(charge(ChargeTaxHydrocarbons, num.NewPercentage(100, 3))))
		assert.NoError(t, rules.Validate(charge(ChargeTaxOtherTaxesFees, nil)))
		assert.NoError(t, rules.Validate(charge(cbc.CodeEmpty, nil)))
	})

	t.Run("line discount without reason fails BT-139", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Discounts = []*bill.LineDiscount{
			{
				Amount: num.MakeAmount(500, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					untdid.ExtKeyAllowance: "95",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-LINEDISCOUNT-01")
		assert.Contains(t, err.Error(), "BT-139")

		inv.Lines[0].Discounts[0].Reason = "Descuento por volumen"
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("line charge without reason fails BT-144", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Amount: num.MakeAmount(500, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					untdid.ExtKeyCharge: "PC",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-LINECHARGE-01")
		assert.Contains(t, err.Error(), "BT-144")

		inv.Lines[0].Charges[0].Reason = "Embalaje"
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("line charge with invalid or missing es-spfe-charge-tax fails BR-ES-23", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Charges = []*bill.LineCharge{
			{
				Reason: "Cargo",
				Amount: num.MakeAmount(500, 2),
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyChargeTax: "INVALID",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-LINECHARGE-02")
		assert.Contains(t, err.Error(), "BR-ES-23")

		inv.Lines[0].Charges[0].Ext = inv.Lines[0].Charges[0].Ext.Delete(ExtKeyChargeTax)
		err = rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-LINECHARGE-02")
	})
}
