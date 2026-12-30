package ubl

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/schema"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
)

const (
	// Attribute of the due date of a payment or collection.
	attributeDueDate = "DueDate"

	// Document type of the reported invoice.
	documentTypeInvoice = "Invoice"
)

// exportStatus applies the changes of Annex II to the exported status, which has
// one message per line.
func exportStatus(_ *goblubl.Format, env *gobl.Envelope, doc goblubl.Document) error {
	st, ok := env.Extract().(*bill.Status)
	out, ok2 := doc.(*goblubl.ApplicationResponse)
	if !ok || !ok2 {
		return nil
	}
	exportStatusHeader(out)
	for i, dr := range out.DocumentResponse {
		if err := exportStatusLine(st.Lines[i], dr.Response); err != nil {
			return fmt.Errorf("status line %d: %w", i+1, err)
		}
		exportInvoiceIssuer(st.Supplier, dr.DocumentReference)
	}
	return nil
}

// importStatus restores the terms of Annex II, refusing messages of the recipient
// and of the issuer in one status (BR-ANEXOII-4).
func importStatus(_ *goblubl.Format, doc goblubl.Document, env *gobl.Envelope) error {
	in, ok := doc.(*goblubl.ApplicationResponse)
	st, ok2 := env.Extract().(*bill.Status)
	if !ok || !ok2 {
		return nil
	}
	for i, dr := range in.DocumentResponse {
		typ, err := importStatusLine(dr, st.Lines[i])
		if err == nil && i > 0 && typ != st.Type {
			err = errors.New("codes of the recipient and of the issuer cannot be sent together (BR-ANEXOII-4)")
		}
		if err != nil {
			return fmt.Errorf("document response %d: %w", i+1, err)
		}
		st.Type = typ
	}
	importStatusHeader(in, st)
	return importInvoiceIssuer(in, st)
}

// exportStatusHeader leaves the format identifiers out and the parties empty, as
// Annex II has no field for them.
func exportStatusHeader(out *goblubl.ApplicationResponse) {
	out.CustomizationID = ""
	out.ProfileID = nil
	out.SenderParty = new(goblubl.Party)
	out.ReceiverParty = new(goblubl.Party)
}

// importStatusHeader reads the UUID, which the base import does not.
func importStatusHeader(in *goblubl.ApplicationResponse, st *bill.Status) {
	if id, err := uuid.Parse(strings.TrimSpace(in.UUID)); err == nil {
		st.UUID = id
	}
}

// exportStatusLine writes the code of the message, in place of the key, and the
// terms that Annex II has for it.
func exportStatusLine(line *bill.StatusLine, resp *goblubl.Response) error {
	code := line.Ext.Get(addon.ExtKeyStatus)
	if code == cbc.CodeEmpty {
		return fmt.Errorf("ext '%s' is missing", addon.ExtKeyStatus)
	}
	resp.ResponseCode = &goblubl.IDType{Value: code.String()}
	switch code {
	case addon.StatusPayment, addon.StatusSettlement:
		exportDueDate(line, resp)
		exportStatusIndicator(line, resp)
	case addon.StatusRejection:
		exportStatusRejection(line, resp)
	}
	return nil
}

// importStatusLine reads the code of the message, which gives the line key and the
// status type it returns, and the terms that Annex II has for it.
func importStatusLine(dr *goblubl.DocumentResponse, line *bill.StatusLine) (cbc.Key, error) {
	if dr == nil || dr.Response == nil || dr.Response.ResponseCode == nil {
		return "", errors.New("response code is missing")
	}
	code := cbc.Code(strings.TrimSpace(dr.Response.ResponseCode.Value))
	typ, key := addon.StatusMessage(code)
	if typ == cbc.KeyEmpty {
		return "", fmt.Errorf("unsupported response code '%s'", code)
	}
	line.Key = key
	line.Ext = line.Ext.Set(addon.ExtKeyStatus, code)
	var err error
	switch code {
	case addon.StatusPayment, addon.StatusSettlement:
		if err = importDueDate(dr.Response, line); err == nil {
			err = importStatusIndicator(dr.Response, line)
		}
	case addon.StatusRejection:
		err = importStatusRejection(dr.Response, line)
	}
	return typ, err
}

// exportDueDate writes the due date of the StatusDates complement (BR-PAGO-3).
func exportDueDate(line *bill.StatusLine, resp *goblubl.Response) {
	sd := statusDates(line)
	if sd == nil || sd.DueDate == nil || sd.DueDate.IsZero() {
		return
	}
	resp.Status = append(resp.Status, &goblubl.Status{
		ReferenceDate: sd.DueDate.String(),
		Condition: []*goblubl.Condition{
			{AttributeID: goblubl.IDType{Value: attributeDueDate}},
		},
	})
}

func statusDates(line *bill.StatusLine) *addon.StatusDates {
	for _, c := range line.Complements {
		if c == nil {
			continue
		}
		if sd, ok := c.Instance().(*addon.StatusDates); ok {
			return sd
		}
	}
	return nil
}

// importDueDate reads the due date as a StatusDates complement (BR-PAGO-3).
func importDueDate(resp *goblubl.Response, line *bill.StatusLine) error {
	for _, s := range resp.Status {
		if s == nil || s.ReferenceDate == "" || !hasAttribute(s, attributeDueDate) {
			continue
		}
		t, err := time.Parse("2006-01-02", strings.TrimSpace(s.ReferenceDate))
		if err != nil {
			return fmt.Errorf("due date: %w", err)
		}
		d := cal.DateOf(t)
		obj, err := schema.NewObject(&addon.StatusDates{DueDate: &d})
		if err != nil {
			return err
		}
		line.Complements = append(line.Complements, obj)
		return nil
	}
	return nil
}

func hasAttribute(s *goblubl.Status, id string) bool {
	for _, c := range s.Condition {
		if c != nil && strings.TrimSpace(c.AttributeID.Value) == id {
			return true
		}
	}
	return false
}

// exportStatusIndicator writes the indicator of a payment as a status reason
// (BR-PAGO-5, BR-PAGO-6), and the one of a collection as a condition.
func exportStatusIndicator(line *bill.StatusLine, resp *goblubl.Response) {
	code := line.Ext.Get(addon.ExtKeyStatus)
	ind := line.Ext.Get(addon.ExtKeyStatusIndicator)
	switch {
	case code == addon.StatusPayment && ind.In(addon.StatusIndicatorCorrected, addon.StatusIndicatorNegative):
		resp.Status = append(resp.Status, &goblubl.Status{
			StatusReason: []string{ind.String()},
		})
	case code == addon.StatusSettlement && ind == addon.StatusIndicatorFinancing:
		resp.Status = append(resp.Status, &goblubl.Status{
			Condition: []*goblubl.Condition{
				{AttributeID: goblubl.IDType{Value: ind.String()}},
			},
		})
	}
}

// importStatusIndicator reads the indicator of a payment or collection, which can
// have only one (BR-PAGO-5, BR-PAGO-6).
func importStatusIndicator(resp *goblubl.Response, line *bill.StatusLine) error {
	for _, s := range resp.Status {
		if s == nil {
			continue
		}
		for _, r := range s.StatusReason {
			if !cbc.Code(strings.TrimSpace(r)).In(addon.StatusIndicatorCorrected, addon.StatusIndicatorNegative) {
				continue
			}
			if err := setStatusExt(line, addon.ExtKeyStatusIndicator, r); err != nil {
				return err
			}
		}
		if hasAttribute(s, addon.StatusIndicatorFinancing.String()) {
			if err := setStatusExt(line, addon.ExtKeyStatusIndicator, addon.StatusIndicatorFinancing.String()); err != nil {
				return err
			}
		}
	}
	return nil
}

// setStatusExt sets an extension of the line, and fails when it already has
// another value.
func setStatusExt(line *bill.StatusLine, key cbc.Key, value string) error {
	code := cbc.Code(strings.TrimSpace(value))
	if code == cbc.CodeEmpty {
		return nil
	}
	if prev := line.Ext.Get(key); prev != cbc.CodeEmpty && prev != code {
		return fmt.Errorf("ext '%s' cannot be both '%s' and '%s'", key, prev, code)
	}
	line.Ext = line.Ext.Set(key, code)
	return nil
}

// exportStatusRejection writes the rejection type as the condition code
// (BR-RECHAZO-4).
func exportStatusRejection(line *bill.StatusLine, resp *goblubl.Response) {
	code := line.Ext.Get(addon.ExtKeyStatusRejection)
	if code == cbc.CodeEmpty {
		return
	}
	resp.Status = append(resp.Status, &goblubl.Status{
		ConditionCode: &goblubl.IDType{Value: code.String()},
	})
}

// importStatusRejection reads the rejection type from the condition code
// (BR-RECHAZO-4), or from the status reason in the answer to a query.
func importStatusRejection(resp *goblubl.Response, line *bill.StatusLine) error {
	for _, s := range resp.Status {
		if s == nil {
			continue
		}
		codes := s.StatusReason
		if s.ConditionCode != nil {
			codes = append(codes, s.ConditionCode.Value)
		}
		for _, code := range codes {
			if err := setStatusExt(line, addon.ExtKeyStatusRejection, code); err != nil {
				return err
			}
		}
	}
	return nil
}

// exportInvoiceIssuer writes the NIF and name of the supplier as the issuer of
// the reported invoice (BR-PAGO-7, BR-RECHAZO-5, BR-COBRO-4, BR-IMPAGO-4).
func exportInvoiceIssuer(sup *org.Party, ref *goblubl.ResponseDocumentReference) {
	if ref == nil {
		return
	}
	ref.DocumentType = documentTypeInvoice
	ref.IssuerParty = invoiceIssuer(sup)
}

func invoiceIssuer(sup *org.Party) *goblubl.Party {
	if sup == nil {
		return nil
	}
	p := new(goblubl.Party)
	if sup.TaxID != nil && sup.TaxID.Code != cbc.CodeEmpty {
		scheme := taxSchemeIDFC
		p.PartyTaxScheme = []goblubl.PartyTaxScheme{
			{
				CompanyID: &goblubl.IDType{SchemeID: &scheme, Value: sup.TaxID.Code.String()},
				TaxScheme: &goblubl.TaxScheme{
					ID: goblubl.IDType{Value: goblubl.TaxSchemeTaxRegistration},
				},
			},
		}
	}
	if sup.Name != "" {
		name := sup.Name
		p.PartyLegalEntity = &goblubl.PartyLegalEntity{RegistrationName: &name}
	}
	return p
}

// importInvoiceIssuer reads the issuer of the reported invoices as the supplier,
// in place of the parties of the message, which Annex II does not use. It refuses
// invoices of issuers with different NIFs, as a status has one supplier.
func importInvoiceIssuer(in *goblubl.ApplicationResponse, st *bill.Status) error {
	st.Supplier, st.Customer = nil, nil
	for i, dr := range in.DocumentResponse {
		if dr.DocumentReference == nil || dr.DocumentReference.IssuerParty == nil {
			continue
		}
		sup := goblInvoiceIssuer(dr.DocumentReference.IssuerParty)
		if st.Supplier == nil {
			st.Supplier = sup
		} else if st.Supplier.TaxID.Code != sup.TaxID.Code {
			return fmt.Errorf("document response %d: the invoices of one status must have the same issuer", i+1)
		}
	}
	return nil
}

func goblInvoiceIssuer(p *goblubl.Party) *org.Party {
	return &org.Party{
		Name:  issuerName(p),
		TaxID: &tax.Identity{Country: l10n.ES.Tax(), Code: issuerNIF(p)},
	}
}

func issuerNIF(p *goblubl.Party) cbc.Code {
	for _, pts := range p.PartyTaxScheme {
		if pts.CompanyID != nil {
			if nif := cbc.Code(strings.TrimSpace(pts.CompanyID.Value)); nif != cbc.CodeEmpty {
				return nif
			}
		}
	}
	return cbc.CodeEmpty
}

func issuerName(p *goblubl.Party) string {
	if p.PartyLegalEntity == nil || p.PartyLegalEntity.RegistrationName == nil {
		return ""
	}
	return strings.TrimSpace(*p.PartyLegalEntity.RegistrationName)
}
