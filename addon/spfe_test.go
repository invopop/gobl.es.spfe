package addon

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/addons/es/sii"
	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testInvoiceStandard(t *testing.T) *bill.Invoice {
	t.Helper()
	return &bill.Invoice{
		Regime:    tax.WithRegime(l10n.ES.Tax()),
		Addons:    tax.WithAddons(V1),
		Type:      bill.InvoiceTypeStandard,
		Currency:  currency.EUR,
		IssueDate: cal.MakeDate(2026, 6, 15),
		Series:    "F2026",
		Code:      "0001",
		Supplier: &org.Party{
			Name: "Proveedor Ejemplo S.L.",
			TaxID: &tax.Identity{
				Country: l10n.ES.Tax(),
				Code:    "B98602642",
			},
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
			Name: "Cliente Ejemplo S.A.",
			TaxID: &tax.Identity{
				Country: l10n.ES.Tax(),
				Code:    "A12345674",
			},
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
				Quantity: num.MakeAmount(2, 0),
				Item: &org.Item{
					Name:  "Servicios de consultoría",
					Price: num.NewAmount(10000, 2),
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.RateGeneral,
					},
				},
			},
		},
		Payment: &bill.PaymentDetails{
			Terms: &pay.Terms{
				Notes: "Pago a 30 días",
			},
		},
	}
}

func TestAddonRegistration(t *testing.T) {
	ad := tax.AddonForKey(V1)
	require.NotNil(t, ad)
	assert.Equal(t, V1, ad.Key)
	assert.Equal(t, []cbc.Key{en16931.V2017}, ad.Requires)
	assert.NotEmpty(t, ad.Name)
	assert.NotEmpty(t, ad.Description)
	assert.NotEmpty(t, ad.Sources)
	assert.Len(t, ad.Extensions, 9)
	assert.Len(t, ad.Tags, 1)
	assert.Len(t, ad.Scenarios, 1)
}

func TestExtensionsDefinitions(t *testing.T) {
	expected := map[cbc.Key]struct {
		schema string
		codes  []cbc.Code
	}{
		ExtKeyCorrectionType: {
			schema: bill.ShortSchemaTax,
			codes:  []cbc.Code{"R1", "R2", "R3", "R4"},
		},
		ExtKeyCorrectionMode: {
			schema: bill.ShortSchemaTax,
			codes:  []cbc.Code{"I", "S"},
		},
		ExtKeyRegime: {
			schema: tax.ShortSchemaCombo,
			codes:  []cbc.Code{"01", "02", "03", "04", "05", "06", "07", "08", "09", "11", "14", "15", "17", "18", "19", "20"},
		},
		ExtKeyWithholding: {
			schema: tax.ShortSchemaCombo,
			codes:  []cbc.Code{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11"},
		},
		ExtKeyProperty: {
			schema: org.ShortSchemaAttribute,
			codes:  []cbc.Code{"01", "02", "03", "04"},
		},
		ExtKeyTaxType: {
			schema: bill.ShortSchemaLineCharge,
			codes:  []cbc.Code{"IEH", "IECE", "IEPI", "IEA", "IET", "IELC", "IEE", "IEC", "IEP", "IEDE", "IMPTAS", "RESTO"},
		},
		ExtKeyStatus: {
			schema: bill.ShortSchemaStatusLine,
			codes:  []cbc.Code{"PAYMENT", "REJECTION", "SETTLEMENT", "DEFAULT", "CANCELPAYMENT", "CANCELREJECTION", "CANCELSETTLEMENT", "CANCELDEFAULT"},
		},
		ExtKeyStatusIndicator: {
			schema: bill.ShortSchemaStatusLine,
			codes:  []cbc.Code{"CorrectedInvoice", "NegativeAmountInvoice", "FinancingArrangement"},
		},
		ExtKeyStatusRejection: {
			schema: bill.ShortSchemaStatusLine,
			codes:  []cbc.Code{"01", "02"},
		},
	}

	for key, want := range expected {
		t.Run(string(key), func(t *testing.T) {
			def := tax.ExtensionForKey(key)
			require.NotNil(t, def)
			require.NotNil(t, def.Usage)
			assert.Contains(t, def.Usage.Keys, V1)
			assert.Contains(t, def.Usage.Schemas, want.schema)

			for lang, name := range def.Name {
				assert.True(t, strings.HasPrefix(name, "SPFE: "), "name in %s must start with 'SPFE: ', got %q", lang, name)
			}

			gotCodes := cbc.DefinitionCodes(def.Values)
			assert.Equal(t, want.codes, gotCodes)
			for _, v := range def.Values {
				assert.NotEmpty(t, v.Name["es"], "missing ES name for %s/%s", key, v.Code)
				assert.NotEmpty(t, v.Name["en"], "missing EN name for %s/%s", key, v.Code)
			}
		})
	}
}

func TestStandardInvoiceValid(t *testing.T) {
	inv := testInvoiceStandard(t)
	require.NoError(t, inv.Calculate())
	assert.NoError(t, rules.Validate(inv))
}

func TestCoexistenceWithSII(t *testing.T) {
	inv := testInvoiceStandard(t)
	inv.Addons = tax.WithAddons(V1, sii.V1)
	inv.Type = bill.InvoiceTypeCorrective
	inv.Preceding = []*org.DocumentRef{
		{
			Series:    "F2026",
			Code:      "0001",
			IssueDate: cal.NewDate(2026, 6, 1),
			Tax: &tax.Total{
				Categories: []*tax.CategoryTotal{
					{
						Code: tax.CategoryVAT,
						Rates: []*tax.RateTotal{
							{
								Key:     tax.KeyStandard,
								Base:    num.MakeAmount(20000, 2),
								Percent: num.NewPercentage(210, 3),
								Amount:  num.MakeAmount(4200, 2),
							},
						},
						Amount: num.MakeAmount(4200, 2),
					},
				},
				Sum: num.MakeAmount(4200, 2),
			},
		},
	}

	require.NoError(t, inv.Calculate())
	assert.NoError(t, rules.Validate(inv))

	require.Len(t, inv.Preceding, 1)
	require.NotNil(t, inv.Preceding[0].Tax)
	assert.Equal(t, num.MakeAmount(4200, 2), inv.Preceding[0].Tax.Sum)
	require.Len(t, inv.Preceding[0].Tax.Categories, 1)
	assert.Equal(t, tax.CategoryVAT, inv.Preceding[0].Tax.Categories[0].Code)

	assert.Equal(t, CorrectionTypeR1, inv.Tax.Ext.Get(ExtKeyCorrectionType))
	assert.Equal(t, CorrectionModeSubstitution, inv.Tax.Ext.Get(ExtKeyCorrectionMode))
	assert.Equal(t, cbc.Code("R1"), inv.Tax.Ext.Get(sii.ExtKeyDocType))
	assert.Equal(t, cbc.Code("S"), inv.Tax.Ext.Get(sii.ExtKeyCorrectionType))
}
