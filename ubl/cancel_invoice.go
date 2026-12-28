package ubl

import (
	"encoding/xml"
	"errors"

	"github.com/invopop/gobl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
)

// Response code of the message that cancels an invoice (Annex I).
const responseCodeCancelInvoice = "CANCELINVOICE"

// CancelInvoice builds the message that cancels an invoice sent to the SPFE, or
// its faithful copy, from the invoice itself (Annex I). The id is the one of the
// message, and the date is when the invoice is cancelled.
func CancelInvoice(env *gobl.Envelope, id string, date cal.Date) (*goblubl.ApplicationResponse, error) {
	inv, ok := env.Extract().(*bill.Invoice)
	if !ok {
		return nil, errors.New("only invoices can be cancelled")
	}
	ref := &goblubl.ResponseDocumentReference{
		ID:        inv.Series.Join(inv.Code).String(),
		IssueDate: inv.IssueDate.String(),
	}
	exportInvoiceIssuer(inv.Supplier, ref)
	return &goblubl.ApplicationResponse{
		XMLName:       xml.Name{Local: "ApplicationResponse"},
		CACNamespace:  goblubl.NamespaceCAC,
		CBCNamespace:  goblubl.NamespaceCBC,
		UBLNamespace:  goblubl.NamespaceUBLApplicationResponse,
		UBLVersionID:  goblubl.Version,
		ID:            id,
		IssueDate:     date.String(),
		SenderParty:   new(goblubl.Party),
		ReceiverParty: new(goblubl.Party),
		DocumentResponse: []*goblubl.DocumentResponse{
			{
				Response: &goblubl.Response{
					ResponseCode:  &goblubl.IDType{Value: responseCodeCancelInvoice},
					EffectiveDate: date.String(),
				},
				DocumentReference: ref,
			},
		},
	}, nil
}
