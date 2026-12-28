package addon

import (
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testStatus(t *testing.T, code cbc.Code) *bill.Status {
	t.Helper()
	return &bill.Status{
		Regime:    tax.WithRegime(l10n.ES.Tax()),
		Addons:    tax.WithAddons(V1),
		IssueDate: cal.MakeDate(2026, 12, 15),
		Code:      "0001",
		Supplier: &org.Party{
			Name: "Proveedor Ejemplo S.L.",
			TaxID: &tax.Identity{
				Country: l10n.ES.Tax(),
				Code:    "B98602642",
			},
		},
		Lines: []*bill.StatusLine{
			{
				Date: cal.NewDate(2026, 12, 15),
				Ext:  tax.ExtensionsOf(cbc.CodeMap{ExtKeyStatus: code}),
				Doc: &org.DocumentRef{
					Series:    "F2026",
					Code:      "0001",
					IssueDate: cal.NewDate(2026, 11, 15),
				},
			},
		},
	}
}

func testStatusDates(t *testing.T, sd *StatusDates) *schema.Object {
	t.Helper()
	obj, err := schema.NewObject(sd)
	require.NoError(t, err)
	return obj
}

func testStatusPayment(t *testing.T) *bill.Status {
	t.Helper()
	st := testStatus(t, StatusPayment)
	st.Lines[0].Complements = []*schema.Object{
		testStatusDates(t, &StatusDates{DueDate: cal.NewDate(2026, 12, 15)}),
	}
	return st
}

func testStatusRejection(t *testing.T) *bill.Status {
	t.Helper()
	st := testStatus(t, StatusRejection)
	st.Lines[0].Ext = st.Lines[0].Ext.Set(ExtKeyStatusRejection, StatusRejectionCommercial)
	return st
}

func TestNormalizeStatus(t *testing.T) {
	messages := map[cbc.Code]struct {
		typ cbc.Key
		key cbc.Key
	}{
		StatusPayment:          {bill.StatusTypeResponse, bill.StatusLinePaid},
		StatusRejection:        {bill.StatusTypeResponse, bill.StatusLineRejected},
		StatusSettlement:       {bill.StatusTypeUpdate, bill.StatusLinePaid},
		StatusDefault:          {bill.StatusTypeUpdate, bill.StatusLineOther},
		StatusCancelPayment:    {bill.StatusTypeResponse, bill.StatusLineOther},
		StatusCancelRejection:  {bill.StatusTypeResponse, bill.StatusLineOther},
		StatusCancelSettlement: {bill.StatusTypeUpdate, bill.StatusLineOther},
		StatusCancelDefault:    {bill.StatusTypeUpdate, bill.StatusLineOther},
	}
	for code, msg := range messages {
		t.Run(code.String(), func(t *testing.T) {
			st := testStatus(t, code)
			require.NoError(t, st.Calculate())
			assert.Equal(t, msg.typ, st.Type)
			assert.Equal(t, msg.key, st.Lines[0].Key)
		})
	}

	t.Run("over another type and key", func(t *testing.T) {
		st := testStatus(t, StatusCancelPayment)
		st.Type = bill.StatusTypeUpdate
		st.Lines[0].Key = bill.StatusLinePaid
		require.NoError(t, st.Calculate())
		assert.Equal(t, bill.StatusTypeResponse, st.Type)
		assert.Equal(t, bill.StatusLineOther, st.Lines[0].Key)
	})
}

func TestStatusValid(t *testing.T) {
	statuses := map[string]*bill.Status{
		"payment":     testStatusPayment(t),
		"rejection":   testStatusRejection(t),
		"settlement":  testStatus(t, StatusSettlement),
		"non-payment": testStatus(t, StatusDefault),
	}
	for name, st := range statuses {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, st.Calculate())
			assert.NoError(t, rules.Validate(st))
		})
	}
}

func TestStatusCancellation(t *testing.T) {
	for _, code := range statusCodesCancel {
		t.Run(code.String(), func(t *testing.T) {
			st := testStatus(t, code)
			st.Lines[0].Date = nil
			require.NoError(t, st.Calculate())
			assert.NoError(t, rules.Validate(st))
		})
	}

	t.Run("without the invoice", func(t *testing.T) {
		st := testStatus(t, StatusCancelPayment)
		st.Lines[0].Doc = nil
		require.NoError(t, st.Calculate())
		assert.ErrorContains(t, rules.Validate(st), "GOBL-ES-SPFE-BILL-STATUSLINE-02")
	})
}

func TestStatusIssuerRules(t *testing.T) {
	t.Run("supplier without name fails BR-RECHAZO-5", func(t *testing.T) {
		st := testStatusRejection(t)
		st.Supplier.Name = ""
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-STATUS-01")
		assert.Contains(t, err.Error(), "BR-RECHAZO-5")
	})

	t.Run("supplier without tax ID fails BR-PAGO-7", func(t *testing.T) {
		st := testStatusPayment(t)
		st.Supplier.TaxID = nil
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-STATUS-02")
		assert.Contains(t, err.Error(), "BR-PAGO-7")
	})

	t.Run("supplier tax ID without code fails BR-COBRO-4", func(t *testing.T) {
		st := testStatus(t, StatusSettlement)
		st.Supplier.TaxID.Code = ""
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-STATUS-02")
		assert.Contains(t, err.Error(), "BR-COBRO-4")
	})
}

func TestStatusMessageRules(t *testing.T) {
	t.Run("messages of the recipient and of the issuer", func(t *testing.T) {
		st := testStatus(t, StatusCancelPayment)
		st.Lines = append(st.Lines, testStatus(t, StatusDefault).Lines...)
		require.NoError(t, st.Calculate())
		assert.ErrorContains(t, rules.Validate(st), "GOBL-ES-SPFE-BILL-STATUS-03")
	})

	t.Run("unknown code", func(t *testing.T) {
		st := testStatus(t, "OTHER")
		require.NoError(t, st.Calculate())
		assert.ErrorContains(t, rules.Validate(st), "GOBL-ES-SPFE-BILL-STATUSLINE-06")
	})

	t.Run("type and key without code", func(t *testing.T) {
		st := testStatus(t, StatusSettlement)
		st.Type = bill.StatusTypeUpdate
		st.Lines[0].Key = bill.StatusLinePaid
		st.Lines[0].Ext = tax.Extensions{}
		require.NoError(t, st.Calculate())
		assert.ErrorContains(t, rules.Validate(st), "GOBL-ES-SPFE-BILL-STATUSLINE-06")
	})
}

func TestStatusLineRules(t *testing.T) {
	t.Run("line without date fails BR-IMPAGO-1", func(t *testing.T) {
		st := testStatus(t, StatusDefault)
		st.Lines[0].Date = nil
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-STATUSLINE-01")
		assert.Contains(t, err.Error(), "BR-IMPAGO-1")
	})

	t.Run("line without doc fails BR-PAGO-7", func(t *testing.T) {
		st := testStatusPayment(t)
		st.Lines[0].Doc = nil
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-STATUSLINE-02")
		assert.Contains(t, err.Error(), "BR-PAGO-7")
	})

	t.Run("doc without issue date fails BR-IMPAGO-4", func(t *testing.T) {
		st := testStatus(t, StatusDefault)
		st.Lines[0].Doc.IssueDate = nil
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-STATUSLINE-03")
		assert.Contains(t, err.Error(), "BR-IMPAGO-4")
	})
}

func TestStatusDueDateRules(t *testing.T) {
	t.Run("payment without complement fails BR-PAGO-3", func(t *testing.T) {
		st := testStatusPayment(t)
		st.Lines[0].Complements = nil
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-STATUSLINE-04")
		assert.ErrorContains(t, err, "BR-PAGO-3")
	})

	t.Run("payment without due date fails BR-PAGO-3", func(t *testing.T) {
		st := testStatusPayment(t)
		st.Lines[0].Complements = []*schema.Object{testStatusDates(t, &StatusDates{})}
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-STATUSLINE-04")
		assert.ErrorContains(t, err, "BR-PAGO-3")
	})
}

func TestStatusRejectionRules(t *testing.T) {
	t.Run("rejected line without code fails BR-RECHAZO-4", func(t *testing.T) {
		st := testStatus(t, StatusRejection)
		st.Lines[0].Reasons = []*bill.Reason{{Key: bill.ReasonKeyQuality}}
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-STATUSLINE-05")
		assert.ErrorContains(t, err, "BR-RECHAZO-4")
	})

	t.Run("rejected line with code not in L1 fails BR-RECHAZO-4", func(t *testing.T) {
		st := testStatusRejection(t)
		st.Lines[0].Ext = st.Lines[0].Ext.Set(ExtKeyStatusRejection, "03")
		require.NoError(t, st.Calculate())
		err := rules.Validate(st)
		assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-STATUSLINE-05")
		assert.ErrorContains(t, err, "BR-RECHAZO-4")
	})
}

func TestStatusEmptyDates(t *testing.T) {
	// Dates as they come from JSON: empty, missing or misspelled.
	dates := map[string]string{
		"empty":      `"due_date": ""`,
		"missing":    ``,
		"misspelled": `"dueDate": "2026-12-20"`,
	}
	for name, d := range dates {
		t.Run(name+" due date", func(t *testing.T) {
			sep := ""
			if d != "" {
				sep = ","
			}
			obj := new(schema.Object)
			require.NoError(t, obj.UnmarshalJSON([]byte(`{"$schema": "https://spfe.gobl.org/v1/status-dates"`+sep+d+`}`)))
			st := testStatusPayment(t)
			st.Lines[0].Complements = []*schema.Object{obj}
			env, err := gobl.Envelop(st)
			if err == nil {
				err = env.Validate()
			}
			assert.ErrorContains(t, err, "GOBL-ES-SPFE-BILL-STATUSLINE-04")
		})
	}

	t.Run("empty line date", func(t *testing.T) {
		st := testStatusPayment(t)
		st.Lines[0].Date = new(cal.Date)
		require.NoError(t, st.Calculate())
		assert.ErrorContains(t, rules.Validate(st), "GOBL-ES-SPFE-BILL-STATUSLINE-01")
	})

	t.Run("empty doc issue date", func(t *testing.T) {
		st := testStatusPayment(t)
		st.Lines[0].Doc.IssueDate = new(cal.Date)
		require.NoError(t, st.Calculate())
		assert.ErrorContains(t, rules.Validate(st), "GOBL-ES-SPFE-BILL-STATUSLINE-03")
	})
}
