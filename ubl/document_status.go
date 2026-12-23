package ubl

import (
	"errors"
	"fmt"
	"strings"

	"github.com/invopop/gobl"
	goblubl "github.com/invopop/gobl.ubl"
)

// responseCodeAccepted is the code of an invoice without any status, as none was
// reported or all were cancelled. It does not mean that the recipient accepted it.
const responseCodeAccepted = "ACCEPTED"

// ImportDocumentStatus converts the result of a query into one envelope per
// status, as it mixes statuses of the recipient and of the issuer, on invoices of
// several issuers. The error lists those that cannot be read, and the rest are
// returned with it.
//
// An invoice with the code ACCEPTED has no status, and neither does a receipt.
func ImportDocumentStatus(ds *goblubl.DocumentStatus) ([]*gobl.Envelope, error) {
	var envs []*gobl.Envelope
	var errs []error
	for i, dr := range ds.AdditionalDocumentResponse {
		if dr == nil || dr.Response == nil || dr.Response.ResponseCode == nil {
			errs = append(errs, fmt.Errorf("additional document response %d: response code is missing", i+1))
			continue
		}
		if strings.TrimSpace(dr.Response.ResponseCode.Value) == responseCodeAccepted {
			continue
		}
		if len(dr.DocumentReference) == 0 {
			errs = append(errs, fmt.Errorf("additional document response %d: document reference is missing", i+1))
			continue
		}
		for _, ref := range dr.DocumentReference {
			env, err := goblubl.Import(&goblubl.ApplicationResponse{
				ID:        ds.ID,
				IssueDate: ds.IssueDate,
				DocumentResponse: []*goblubl.DocumentResponse{
					{Response: dr.Response, DocumentReference: ref},
				},
			}, goblubl.WithFormat(Format))
			if err != nil {
				errs = append(errs, fmt.Errorf("additional document response %d, invoice '%s': %w", i+1, invoiceID(ref), err))
				continue
			}
			envs = append(envs, env)
		}
	}
	return envs, errors.Join(errs...)
}

func invoiceID(ref *goblubl.ResponseDocumentReference) string {
	if ref == nil {
		return ""
	}
	return strings.TrimSpace(ref.ID)
}
