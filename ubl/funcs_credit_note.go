package ubl

import (
	"encoding/xml"
	"strings"

	"github.com/invopop/gobl.es.spfe/addon"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
)

// exportCreditNoteStructure writes a credit note as an Invoice with its type
// code (BT-3), in place of a CreditNote, before the other steps.
func exportCreditNoteStructure(inv *bill.Invoice, out *goblubl.Invoice) {
	if !inv.Type.In(bill.InvoiceTypeCreditNote) {
		return
	}

	out.XMLName = xml.Name{Local: "Invoice"}
	out.UBLNamespace = goblubl.NamespaceUBLInvoice
	out.InvoiceTypeCode = out.CreditNoteTypeCode
	out.CreditNoteTypeCode = nil

	out.InvoiceLines = out.CreditNoteLines
	out.CreditNoteLines = nil
	for i := range out.InvoiceLines {
		out.InvoiceLines[i].InvoicedQuantity = out.InvoiceLines[i].CreditedQuantity
		out.InvoiceLines[i].CreditedQuantity = nil
	}

	// A CreditNote has its due date on the first payment means, or none
	// without payment instructions; an Invoice has it on the document.
	if len(out.PaymentMeans) > 0 && out.PaymentMeans[0].PaymentDueDate != nil {
		out.DueDate = *out.PaymentMeans[0].PaymentDueDate
		out.PaymentMeans[0].PaymentDueDate = nil
	} else if inv.Payment != nil && inv.Payment.Terms != nil && len(inv.Payment.Terms.DueDates) > 0 &&
		inv.Payment.Terms.DueDates[0] != nil && inv.Payment.Terms.DueDates[0].Date != nil {
		out.DueDate = inv.Payment.Terms.DueDates[0].Date.String()
	}
}

// exportCreditNoteSigns writes the amounts and quantities of a credit note as
// negative, in place of positive.
func exportCreditNoteSigns(inv *bill.Invoice, out *goblubl.Invoice) {
	if !inv.Type.In(bill.InvoiceTypeCreditNote) {
		return
	}
	negateUBLAmounts(out)
}

// importType reads types 384, 388 and 471 as GOBL types and tags, and a
// negative differences correction as a positive credit note (BT-3, BT-ES-28).
func importType(in *goblubl.Invoice, inv *bill.Invoice) {
	if in.InvoiceTypeCode == nil {
		return
	}
	code := strings.TrimSpace(in.InvoiceTypeCode.Value)
	switch code {
	case "388":
		inv.Type = bill.InvoiceTypeStandard
		addTag(inv, tax.TagReplacement)
	case "384", "471":
		if code == "471" {
			addTag(inv, tax.TagSelfBilled)
		}
		var mode cbc.Code
		if inv.Tax != nil {
			mode = inv.Tax.Ext.Get(addon.ExtKeyCorrectionMode)
		}
		if mode != addon.CorrectionModeDifferences {
			inv.Type = bill.InvoiceTypeCorrective
			return
		}
		if isNegativeTotal(in) {
			inv.Type = bill.InvoiceTypeCreditNote
			negateGOBLInvoice(inv)
			// The UBL document too, so the totals compared after this step are
			// all positive.
			negateUBLAmounts(in)
		} else {
			inv.Type = bill.InvoiceTypeDebitNote
		}
	}
}

func addTag(inv *bill.Invoice, tag cbc.Key) {
	if !inv.HasTags(tag) {
		inv.SetTags(append(inv.GetTags(), tag)...)
	}
}

// isNegativeTotal looks at the total with tax or, when a correction of only the
// IRPF leaves it at zero, at the amount due before advances.
func isNegativeTotal(in *goblubl.Invoice) bool {
	totals := in.LegalMonetaryTotal
	total, _ := parseAmount(totals.TaxInclusiveAmount)
	if total.IsZero() && totals.PayableAmount != nil {
		total, _ = parseAmount(*totals.PayableAmount)
		if totals.PrepaidAmount != nil {
			prepaid, _ := parseAmount(*totals.PrepaidAmount)
			total = total.MatchPrecision(prepaid).Add(prepaid)
		}
	}
	return total.IsNegative()
}

// negateGOBLInvoice negates the quantities and the discount, charge and advance
// amounts of the invoice.
func negateGOBLInvoice(inv *bill.Invoice) {
	for _, line := range inv.Lines {
		line.Quantity = line.Quantity.Negate()
		for _, d := range line.Discounts {
			d.Amount = d.Amount.Negate()
			if d.Base != nil {
				b := d.Base.Negate()
				d.Base = &b
			}
		}
		for _, c := range line.Charges {
			c.Amount = c.Amount.Negate()
			if c.Base != nil {
				b := c.Base.Negate()
				c.Base = &b
			}
		}
	}
	for _, d := range inv.Discounts {
		d.Amount = d.Amount.Negate()
		if d.Base != nil {
			b := d.Base.Negate()
			d.Base = &b
		}
	}
	for _, c := range inv.Charges {
		c.Amount = c.Amount.Negate()
		if c.Base != nil {
			b := c.Base.Negate()
			c.Base = &b
		}
	}
	if inv.Payment != nil {
		for _, adv := range inv.Payment.Advances {
			adv.Amount = adv.Amount.Negate()
		}
	}
}

// negateUBLAmounts negates the amounts and quantities of the document, leaving
// zeros, prices, percentages, rates and corrected amounts as they are.
func negateUBLAmounts(doc *goblubl.Invoice) {
	for i := range doc.InvoiceLines {
		line := &doc.InvoiceLines[i]
		if line.InvoicedQuantity != nil {
			line.InvoicedQuantity.Value = negateNumber(line.InvoicedQuantity.Value)
		}
		line.LineExtensionAmount.Value = negateNumber(line.LineExtensionAmount.Value)
		for _, ac := range line.AllowanceCharge {
			ac.Amount.Value = negateNumber(ac.Amount.Value)
			ac.BaseAmount = negateAmount(ac.BaseAmount)
		}
	}

	for i := range doc.AllowanceCharge {
		ac := &doc.AllowanceCharge[i]
		ac.Amount.Value = negateNumber(ac.Amount.Value)
		ac.BaseAmount = negateAmount(ac.BaseAmount)
		if ac.TaxTotal == nil {
			continue
		}
		ac.TaxTotal.TaxAmount.Value = negateNumber(ac.TaxTotal.TaxAmount.Value)
		for j := range ac.TaxTotal.TaxSubtotal {
			ac.TaxTotal.TaxSubtotal[j].TaxableAmount = negateAmount(ac.TaxTotal.TaxSubtotal[j].TaxableAmount)
			ac.TaxTotal.TaxSubtotal[j].TaxAmount.Value = negateNumber(ac.TaxTotal.TaxSubtotal[j].TaxAmount.Value)
		}
	}

	negateTaxTotals(doc.TaxTotal)
	negateTaxTotals(doc.WithholdingTaxTotal)

	m := &doc.LegalMonetaryTotal
	m.LineExtensionAmount.Value = negateNumber(m.LineExtensionAmount.Value)
	m.TaxExclusiveAmount.Value = negateNumber(m.TaxExclusiveAmount.Value)
	m.TaxInclusiveAmount.Value = negateNumber(m.TaxInclusiveAmount.Value)
	m.AllowanceTotalAmount = negateAmount(m.AllowanceTotalAmount)
	m.ChargeTotalAmount = negateAmount(m.ChargeTotalAmount)
	m.PrepaidAmount = negateAmount(m.PrepaidAmount)
	m.PayableRoundingAmount = negateAmount(m.PayableRoundingAmount)
	m.PayableAmount = negateAmount(m.PayableAmount)

	for i := range doc.CollectionInvoiceLines {
		doc.CollectionInvoiceLines[i].TaxInclusiveLineExtensionAmount = negateAmount(doc.CollectionInvoiceLines[i].TaxInclusiveLineExtensionAmount)
	}
}

func negateTaxTotals(totals []goblubl.TaxTotal) {
	for i := range totals {
		totals[i].TaxAmount.Value = negateNumber(totals[i].TaxAmount.Value)
		for j := range totals[i].TaxSubtotal {
			totals[i].TaxSubtotal[j].TaxableAmount.Value = negateNumber(totals[i].TaxSubtotal[j].TaxableAmount.Value)
			totals[i].TaxSubtotal[j].TaxAmount.Value = negateNumber(totals[i].TaxSubtotal[j].TaxAmount.Value)
		}
	}
}

func negateAmount(a *goblubl.Amount) *goblubl.Amount {
	if a == nil {
		return nil
	}
	cp := *a
	cp.Value = negateNumber(cp.Value)
	return &cp
}

func negateNumber(s string) string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "+")
	if rest, neg := strings.CutPrefix(s, "-"); neg {
		return rest
	}
	if isZeroNumber(s) {
		return s
	}
	return "-" + s
}

func isZeroNumber(s string) bool {
	for i := range len(s) {
		if s[i] != '0' && s[i] != '.' {
			return false
		}
	}
	return true
}
