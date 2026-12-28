package addon

import (
	"fmt"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
)

// -- Normalisation --------------------------------------------------------

// StatusMessage returns the status type and the line key that a status message
// code stands for, and none for an unknown code.
func StatusMessage(code cbc.Code) (typ, key cbc.Key) {
	switch {
	case code.In(statusCodesResponse...):
		typ = bill.StatusTypeResponse
	case code.In(statusCodesUpdate...):
		typ = bill.StatusTypeUpdate
	default:
		return cbc.KeyEmpty, cbc.KeyEmpty
	}
	switch code {
	case StatusPayment, StatusSettlement:
		return typ, bill.StatusLinePaid
	case StatusRejection:
		return typ, bill.StatusLineRejected
	}
	return typ, bill.StatusLineOther
}

// normalizeStatus sets the status type and the line keys that the status message
// codes stand for, over any others.
func normalizeStatus(st *bill.Status) {
	if st == nil {
		return
	}
	for _, line := range st.Lines {
		if line == nil {
			continue
		}
		if typ, key := StatusMessage(line.Ext.Get(ExtKeyStatus)); typ != cbc.KeyEmpty {
			st.Type, line.Key = typ, key
		}
	}
}

// -- Rule sets ------------------------------------------------------------

func billStatusRules() *rules.Set {
	return rules.For(new(bill.Status),
		rules.Field("supplier",
			rules.Field("name",
				rules.Assert("01", "status supplier name is required (BR-PAGO-7, BR-RECHAZO-5, BR-COBRO-4, BR-IMPAGO-4)",
					is.Present,
				),
			),
			rules.Assert("02", "status supplier tax ID code is required (BR-PAGO-7, BR-RECHAZO-5, BR-COBRO-4, BR-IMPAGO-4)",
				org.PartyHasTaxIDCode(),
			),
		),
		rules.Assert("03", fmt.Sprintf("status lines must all have codes of the recipient (%s) or all of the issuer (%s); use a separate status for each (BR-ANEXOII-4)",
			strings.Join(cbc.CodeStrings(statusCodesResponse), ", "), strings.Join(cbc.CodeStrings(statusCodesUpdate), ", ")),
			is.Func("lines share type", statusLinesShareType),
		),
	)
}

func billStatusLineRules() *rules.Set {
	return rules.For(new(bill.StatusLine),
		rules.When(
			is.Not(statusCodeIn(statusCodesCancel...)),
			rules.Field("date",
				rules.Assert("01", "status line date is required (BR-PAGO-1, BR-RECHAZO-1, BR-COBRO-1, BR-IMPAGO-1)",
					is.Present,
					cal.DateNotZero(),
				),
			),
		),
		rules.Field("doc",
			rules.Assert("02", "status line document is required (BR-PAGO-7, BR-RECHAZO-5, BR-COBRO-4, BR-IMPAGO-4)",
				is.Present,
			),
			rules.Field("issue_date",
				rules.Assert("03", "status line document issue date is required (BR-PAGO-7, BR-RECHAZO-5, BR-COBRO-4, BR-IMPAGO-4)",
					is.Present,
					cal.DateNotZero(),
				),
			),
		),
		rules.When(
			statusCodeIn(StatusPayment),
			rules.Field("complements",
				rules.Assert("04", fmt.Sprintf("status line complement '%s' with a 'due_date' is required for a payment (BR-PAGO-3)", schema.Lookup(StatusDates{})),
					is.Func("has due date", complementsHaveDueDate),
				),
			),
		),
		rules.When(
			statusCodeIn(StatusRejection),
			rules.Field("ext",
				rules.Assert("05", fmt.Sprintf("status line ext '%s' is required for a rejection and must be a valid L1 code (BR-RECHAZO-4)", ExtKeyStatusRejection),
					tax.ExtensionsRequire(ExtKeyStatusRejection),
					tax.ExtensionHasValidCode(ExtKeyStatusRejection),
				),
			),
		),
		rules.Field("ext",
			rules.Assert("06", fmt.Sprintf("status line ext '%s' is required and must be a valid Annex II code", ExtKeyStatus),
				tax.ExtensionsRequire(ExtKeyStatus),
				tax.ExtensionHasValidCode(ExtKeyStatus),
			),
		),
	)
}

// -- Predicates -----------------------------------------------------------

// statusLinesShareType checks that the codes of all the lines give the type of the
// status, as the recipient and the issuer send theirs apart.
func statusLinesShareType(val any) bool {
	st, ok := val.(*bill.Status)
	if !ok || st == nil {
		return true
	}
	for _, line := range st.Lines {
		if line == nil {
			continue
		}
		if typ, _ := StatusMessage(line.Ext.Get(ExtKeyStatus)); typ != cbc.KeyEmpty && typ != st.Type {
			return false
		}
	}
	return true
}

func statusCodeIn(codes ...cbc.Code) rules.Test {
	return is.Func(
		fmt.Sprintf("status code in [%s]", strings.Join(cbc.CodeStrings(codes), ", ")),
		func(val any) bool {
			line, ok := val.(*bill.StatusLine)
			return ok && line != nil && line.Ext.Get(ExtKeyStatus).In(codes...)
		},
	)
}

func complementsHaveDueDate(val any) bool {
	comps, _ := val.([]*schema.Object)
	for _, c := range comps {
		if c == nil {
			continue
		}
		if sd, ok := c.Instance().(*StatusDates); ok && sd.DueDate != nil && !sd.DueDate.IsZero() {
			return true
		}
	}
	return false
}
