package addon

import (
	"testing"

	"github.com/invopop/gobl/addons/eu/en16931"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScenarios(t *testing.T) {
	tests := []struct {
		name     string
		invType  cbc.Key
		tags     []cbc.Key
		wantCode cbc.Code
		enCode   cbc.Code // what en16931 alone sets, to verify SPFE wins
		withEN   bool     // also list en16931 explicitly alongside es-spfe-v1
		withPre  bool
	}{
		{
			name:     "standard invoice -> 380",
			invType:  bill.InvoiceTypeStandard,
			wantCode: "380",
			enCode:   "380",
		},
		{
			name:     "prepayment invoice -> 380 (wins over EN 386)",
			invType:  bill.InvoiceTypeStandard,
			tags:     []cbc.Key{tax.TagPrepayment},
			wantCode: "380",
			enCode:   "386",
		},
		{
			name:     "self-billed standard invoice -> 389",
			invType:  bill.InvoiceTypeStandard,
			tags:     []cbc.Key{tax.TagSelfBilled},
			wantCode: "389",
			enCode:   "389",
		},
		{
			name:     "replacement invoice -> 388 (wins over EN 380)",
			invType:  bill.InvoiceTypeStandard,
			tags:     []cbc.Key{tax.TagReplacement},
			wantCode: "388",
			enCode:   "380",
		},
		{
			name:     "corrective invoice -> 384",
			invType:  bill.InvoiceTypeCorrective,
			wantCode: "384",
			enCode:   "384",
			withPre:  true,
		},
		{
			name:     "credit note -> 384 (wins over EN 381)",
			invType:  bill.InvoiceTypeCreditNote,
			wantCode: "384",
			enCode:   "381",
			withPre:  true,
		},
		{
			name:     "debit note -> 384 (wins over EN 383)",
			invType:  bill.InvoiceTypeDebitNote,
			wantCode: "384",
			enCode:   "383",
			withPre:  true,
		},
		{
			name:     "self-billed corrective invoice -> 471 (wins over EN 384)",
			invType:  bill.InvoiceTypeCorrective,
			tags:     []cbc.Key{tax.TagSelfBilled},
			wantCode: "471",
			enCode:   "384",
			withPre:  true,
		},
		{
			name:     "self-billed credit note -> 471 (wins over EN 261)",
			invType:  bill.InvoiceTypeCreditNote,
			tags:     []cbc.Key{tax.TagSelfBilled},
			wantCode: "471",
			enCode:   "261",
			withPre:  true,
		},
		{
			name:     "self-billed debit note -> 471 (wins over EN 383)",
			invType:  bill.InvoiceTypeDebitNote,
			tags:     []cbc.Key{tax.TagSelfBilled},
			wantCode: "471",
			enCode:   "383",
			withPre:  true,
		},
		{
			name:     "credit note with explicit EN addon listed before SPFE -> 384",
			invType:  bill.InvoiceTypeCreditNote,
			wantCode: "384",
			enCode:   "381",
			withEN:   true,
			withPre:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Verify what EN 16931 alone produces for the same invoice when tags allow it.
			if len(tc.tags) == 0 || tc.tags[0] != tax.TagReplacement {
				enInv := testInvoiceStandard(t)
				enInv.Addons = tax.WithAddons(en16931.V2017)
				enInv.Type = tc.invType
				enInv.Tags = tax.WithTags(tc.tags...)
				require.NoError(t, enInv.Calculate())
				assert.Equal(t, tc.enCode, enInv.Tax.Ext.Get(untdid.ExtKeyDocumentType))
			}

			inv := testInvoiceStandard(t)
			if tc.withEN {
				inv.Addons = tax.WithAddons(en16931.V2017, V1)
			}
			inv.Type = tc.invType
			inv.Tags = tax.WithTags(tc.tags...)
			if tc.withPre {
				inv.Preceding = []*org.DocumentRef{
					{
						Code:      "0000",
						IssueDate: cal.NewDate(2026, 6, 1),
					},
				}
			}

			require.NoError(t, inv.Calculate())
			require.NotNil(t, inv.Tax)
			assert.Equal(t, tc.wantCode, inv.Tax.Ext.Get(untdid.ExtKeyDocumentType))
			assert.NoError(t, rules.Validate(inv))
		})
	}
}
