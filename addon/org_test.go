package addon

import (
	"testing"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPropertyAttribute(t *testing.T) {
	t.Run("situation 01 with reference passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Text: "1234567VK4713N0001WX",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: PropertySpain,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
		assert.Equal(t, "1234567VK4713N0001WX", inv.Lines[0].Item.Attributes[0].Text)
	})

	t.Run("situation 02 with reference passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Text: "U0123456A",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: PropertyBasqueNavarre,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("situation 01 without text fails BR-ES-25", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Code: "1234567VK4713N0001WX",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: PropertySpain,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-02")
		assert.Contains(t, err.Error(), "$.lines[0].item.attributes[0].text")
		assert.NotContains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-04")
	})

	t.Run("situation 03 with hyphen passes", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Text: "-",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: PropertyNoReference,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
	})

	t.Run("situations 03 and 04 with empty text get hyphen and pass", func(t *testing.T) {
		for _, code := range []cbc.Code{PropertyNoReference, PropertyAbroad} {
			inv := testInvoiceStandard(t)
			inv.Lines[0].Item.Attributes = []*org.Attribute{
				{
					Key: "cadastral-reference",
					Ext: tax.ExtensionsOf(cbc.CodeMap{
						ExtKeyPropertySituation: code,
					}),
				},
			}
			require.NoError(t, inv.Calculate())
			assert.Equal(t, "-", inv.Lines[0].Item.Attributes[0].Text, code)
			assert.NoError(t, rules.Validate(inv), code)
		}
	})

	t.Run("situation 03 with real reference is not changed and fails BR-ES-25", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Text: "1234567VK4713N0001WX",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: PropertyNoReference,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1234567VK4713N0001WX", inv.Lines[0].Item.Attributes[0].Text)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-03")
		assert.Contains(t, err.Error(), "BR-ES-25")
		assert.Contains(t, err.Error(), "$.lines[0].item.attributes[0].text")
	})

	t.Run("situation 04 with real reference is not changed and fails BR-ES-25", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Text: "FOREIGN-REF-1",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: PropertyAbroad,
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "FOREIGN-REF-1", inv.Lines[0].Item.Attributes[0].Text)
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-03")
		assert.Contains(t, err.Error(), "BR-ES-25")
		assert.Contains(t, err.Error(), "$.lines[0].item.attributes[0].text")
	})

	t.Run("invalid property situation code fails BT-ES-23", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  "cadastral-reference",
				Text: "1234567VK4713N0001WX",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					ExtKeyPropertySituation: "05",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-01")
		assert.Contains(t, err.Error(), "BT-ES-23")
		assert.Contains(t, err.Error(), "$.lines[0].item.attributes[0].ext")
	})

	t.Run("plain attributes without es-spfe-property-situation are untouched", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{
			{
				Key:  org.AttributeKeyColor,
				Text: "blue",
			},
			{
				Key:    org.AttributeKeyWeight,
				Amount: num.NewAmount(500, 2),
				Unit:   org.UnitKilogram,
			},
		}
		require.NoError(t, inv.Calculate())
		assert.NoError(t, rules.Validate(inv))
		assert.Equal(t, "blue", inv.Lines[0].Item.Attributes[0].Text)
		assert.Empty(t, inv.Lines[0].Item.Attributes[1].Text)
	})
}

func TestAttributeValue(t *testing.T) {
	validate := func(t *testing.T, attr *org.Attribute) error {
		t.Helper()
		inv := testInvoiceStandard(t)
		inv.Lines[0].Item.Attributes = []*org.Attribute{attr}
		require.NoError(t, inv.Calculate())
		return rules.Validate(inv)
	}

	t.Run("only a code fails BR-54", func(t *testing.T) {
		err := validate(t, &org.Attribute{Label: "Lote", Code: "L123"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-04")
		assert.Contains(t, err.Error(), "BR-54")
	})

	t.Run("only a date fails BR-54", func(t *testing.T) {
		err := validate(t, &org.Attribute{Label: "Caducidad", Date: cal.NewDate(2027, 1, 31)})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-ORG-ATTRIBUTE-04")
	})

	t.Run("a text passes", func(t *testing.T) {
		assert.NoError(t, validate(t, &org.Attribute{Label: "Lote", Text: "L123"}))
	})

	t.Run("an amount passes", func(t *testing.T) {
		assert.NoError(t, validate(t, &org.Attribute{Label: "Peso", Amount: num.NewAmount(500, 2)}))
	})
}
