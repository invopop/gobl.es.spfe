package ubl

import (
	"slices"
	"strings"
	"time"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/addons/es/tbai"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/head"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/tax"
)

const (
	// Party tax identification scheme for Spanish NIF (BT-32, BT-47, BT-ES-4).
	taxSchemeIDFC = "FC"

	// Fixed third-party issuer type code (BT-ES-5).
	serviceTypeThirdParty = "FacturaciónPorTercero"

	// Envelope key of the VERI*FACTU QR, as a stamp or a link (BT-ES-25).
	stampVerifactuQR cbc.Key = "verifactu-qr"

	// QR system names written to cbc:DocumentDescription (BT-123, BT-ES-25).
	qrSystemVerifactu = "VERIFACTU"
	qrSystemTicketBAI = "TICKETBAI"

	// Subject code of the mentions that Spanish rules require (BT-21).
	noteSubjectRegulatory = "REG"

	// Supporting document reference URNs (BG-24, BT-122, list L10).
	refPrefix        = "urn:aeat:names:specification:schema:"
	refQR            = refPrefix + "QR"
	refAuthorization = refPrefix + "AUT"
	refRectType      = refPrefix + "RECT:TIPO"
	refRectMode      = refPrefix + "RECT:MODALIDAD"
	refRectAmounts   = refPrefix + "RECT:IMPORTES"

	// Corrected amount codes (BT-ES-29, list L2.C).
	rectAmountBase      = "Base"
	rectAmountTax       = "Cuota"
	rectAmountSurcharge = "CuotaRecargo"

	// Item property URNs (BG-32, BT-160, list L8) and their GOBL labels.
	propPrefix    = "urn:aeat:names:specification:schema:lin:"
	propRegime    = propPrefix + "REGI"
	propCadastral = propPrefix + "RCAT"
	propInfo      = propPrefix + "INFO"
	attrLabelRCAT = "RCAT"
	attrLabelINFO = "INFO"

	// National tax type qualifiers for REGI (BT-ES-24).
	taxQualifierVAT  = "IVA"
	taxQualifierIGIC = "IGIC"
	taxQualifierIPSI = "IPSI"
)

// exportInvoice applies the SPFE changes to the exported invoice, turning a
// credit note into an invoice first and changing its signs last.
func exportInvoice(_ *goblubl.Format, env *gobl.Envelope, doc goblubl.Document) error {
	inv, ok := env.Extract().(*bill.Invoice)
	out, ok2 := doc.(*goblubl.Invoice)
	if !ok || !ok2 {
		return nil
	}
	// The base export points to the schema of UBL 2.1, and SPFE uses UBL 2.5.
	out.SchemaLocation = ""
	exportCreditNoteStructure(inv, out)
	exportDocument(env, inv, out)
	exportParties(inv, out)
	exportTaxes(inv, out)
	exportLines(inv, out)
	exportChargeTaxes(inv, out)
	exportCreditNoteSigns(inv, out)
	return nil
}

func exportDocument(env *gobl.Envelope, inv *bill.Invoice, out *goblubl.Invoice) {
	exportDates(inv, out)
	exportNotes(inv, out)
	exportBuyerReference(out)
	exportOrderReference(out)
	exportDocumentRefs(env, inv, out)
	exportPaidDate(inv, out)
	exportTaxExchangeRate(inv, out)
}

// ExportFaithfulCopy marks the document as a faithful copy, for invoices
// exchanged outside the public solution (BT-ES-1). It is not part of Format.
func ExportFaithfulCopy(_ *goblubl.Format, _ *gobl.Envelope, doc goblubl.Document) error {
	if out, ok := doc.(*goblubl.Invoice); ok {
		out.CopyIndicator = true
	}
	return nil
}

// importInvoice restores the SPFE terms, reading the correction codes before
// the type, and the withholdings and charge taxes last, as those steps calculate
// the invoice.
func importInvoice(_ *goblubl.Format, doc goblubl.Document, env *gobl.Envelope) error {
	in, ok := doc.(*goblubl.Invoice)
	inv, ok2 := env.Extract().(*bill.Invoice)
	if !ok || !ok2 {
		return nil
	}
	importDocument(in, inv)
	importQR(in, env.Head)
	importType(in, inv)
	importParties(in, inv)
	importTaxSchemes(inv)
	importLines(in, inv)
	importTaxBreakdown(in, inv)
	importWithholdings(in, inv)
	importChargeTaxes(in, inv)
	return nil
}

func importDocument(in *goblubl.Invoice, inv *bill.Invoice) {
	importDates(inv)
	importNotes(in, inv)
	importBuyerReference(in, inv)
	importDocumentRefs(in, inv)
	importPaidDate(in, inv)
}

// exportDates writes the operation date as the tax point date (BT-7), never
// the value date.
func exportDates(inv *bill.Invoice, out *goblubl.Invoice) {
	out.TaxPointDate = ""
	if inv.OperationDate != nil && !inv.OperationDate.IsZero() {
		out.TaxPointDate = inv.OperationDate.String()
	}
}

// importDates reads the tax point date (BT-7) as the operation date, in place
// of the value date.
func importDates(inv *bill.Invoice) {
	if inv.ValueDate != nil {
		inv.OperationDate = inv.ValueDate
		inv.ValueDate = nil
	}
}

// exportNotes writes the notes as UBL 2.5 annotations, followed by the legal
// mentions (BG-1, EN 16931:2026).
func exportNotes(inv *bill.Invoice, out *goblubl.Invoice) {
	out.Note = nil
	out.Annotation = nil
	for _, n := range inv.Notes {
		if n == nil || n.Text == "" {
			continue
		}
		annotation := goblubl.Annotation{AnnotationContent: n.Text}
		if code := n.Ext.Get(untdid.ExtKeyTextSubject); code != cbc.CodeEmpty {
			subject := code.String()
			annotation.SubjectCode = &subject
		}
		out.Annotation = append(out.Annotation, annotation)
	}
	exportLegalMentions(inv, out)
}

// exportLegalMentions writes the tax notes with no tax category, such as the
// ones of self-billing or cash basis, which are not exemption reasons (BT-21).
// An imported invoice already has the mention in its notes, and is not repeated.
func exportLegalMentions(inv *bill.Invoice, out *goblubl.Invoice) {
	if inv.Tax == nil {
		return
	}
	subject := noteSubjectRegulatory
	for _, n := range inv.Tax.Notes {
		if n == nil || n.Text == "" || n.Ext.Has(untdid.ExtKeyTaxCategory) ||
			slices.ContainsFunc(out.Annotation, func(a goblubl.Annotation) bool { return a.AnnotationContent == n.Text }) {
			continue
		}
		out.Annotation = append(out.Annotation, goblubl.Annotation{
			SubjectCode:       &subject,
			AnnotationContent: n.Text,
		})
	}
}

// importNotes reads the UBL 2.5 annotations as the notes (BG-1, EN 16931:2026).
func importNotes(in *goblubl.Invoice, inv *bill.Invoice) {
	var notes []*org.Note
	for _, a := range in.Annotation {
		text := strings.TrimSpace(a.AnnotationContent)
		if text == "" {
			continue
		}
		n := &org.Note{Text: text}
		if a.SubjectCode != nil {
			if code := strings.TrimSpace(*a.SubjectCode); code != "" {
				n.Ext = tax.ExtensionsOf(cbc.CodeMap{untdid.ExtKeyTextSubject: cbc.Code(code)})
			}
		}
		notes = append(notes, n)
	}
	if len(notes) > 0 {
		inv.Notes = notes
	}
}

// exportBuyerReference moves the buyer reference to the UBL 2.5
// cac:BuyerAssignedReference (BT-10, EN 16931:2026).
func exportBuyerReference(out *goblubl.Invoice) {
	if out.BuyerReference == "" {
		return
	}
	out.BuyerAssignedReference = []goblubl.BuyerAssignedReference{
		{BuyerReference: out.BuyerReference},
	}
	out.BuyerReference = ""
}

// importBuyerReference reads the first UBL 2.5 cac:BuyerAssignedReference as the
// ordering code (BT-10, EN 16931:2026).
func importBuyerReference(in *goblubl.Invoice, inv *bill.Invoice) {
	for _, ref := range in.BuyerAssignedReference {
		if code := strings.TrimSpace(ref.BuyerReference); code != "" {
			if inv.Ordering == nil {
				inv.Ordering = new(bill.Ordering)
			}
			inv.Ordering.Code = cbc.Code(code)
			return
		}
	}
}

// exportOrderReference drops the order number that the base export makes up when
// there is none (BT-13). UBL needs it next to a sales order (BT-14).
func exportOrderReference(out *goblubl.Invoice) {
	if ref := out.OrderReference; ref != nil && ref.ID == goblubl.OrderReferenceNotApplicable && ref.SalesOrderID == "" {
		out.OrderReference = nil
	}
}

// exportTaxExchangeRate writes the exchange rate to the VAT accounting currency,
// when there is one (BT-6, BT-167, EN 16931:2026).
func exportTaxExchangeRate(inv *bill.Invoice, out *goblubl.Invoice) {
	if out.TaxCurrencyCode == "" {
		return
	}
	rate := currency.MatchExchangeRate(inv.ExchangeRates, inv.Currency, currency.Code(out.TaxCurrencyCode))
	if rate == nil {
		return
	}
	source := inv.Currency.String()
	target := out.TaxCurrencyCode
	amount := rate.Amount.String()
	out.TaxExchangeRate = &goblubl.ExchangeRate{
		SourceCurrencyCode: &source,
		TargetCurrencyCode: &target,
		CalculationRate:    &amount,
	}
	if rate.At != nil {
		date := rate.At.Date().String()
		out.TaxExchangeRate.Date = &date
	}
}

// exportDocumentRefs writes only the fixed references of the Order: the QR, the
// invoicing authorizations, and the type, mode and amounts of a correction (BG-24).
// The AEAT refuses any other reference that is not in list L10, also the invoiced
// object (BT-18).
func exportDocumentRefs(env *gobl.Envelope, inv *bill.Invoice, out *goblubl.Invoice) {
	var refs []goblubl.Reference
	if ref, ok := qrReference(env.Head); ok {
		refs = append(refs, ref)
	}
	refs = append(refs, authorizationRefs(inv)...)

	if inv.Tax != nil {
		if typ := inv.Tax.Ext.Get(addon.ExtKeyCorrectionType); typ != cbc.CodeEmpty {
			refs = append(refs, correctionRef(refRectType, addon.ExtKeyCorrectionType, typ))
		}
		if mode := inv.Tax.Ext.Get(addon.ExtKeyCorrectionMode); mode != cbc.CodeEmpty {
			refs = append(refs, correctionRef(refRectMode, addon.ExtKeyCorrectionMode, mode))
			if mode == addon.CorrectionModeSubstitution {
				refs = append(refs, correctedAmountRefs(inv)...)
			}
		}
	}

	out.AdditionalDocumentReference = refs
}

// correctionRef returns the reference of a correction type or mode, described with
// the text that its list gives the code (BT-123).
func correctionRef(id string, key cbc.Key, code cbc.Code) goblubl.Reference {
	ref := goblubl.Reference{
		ID:               goblubl.IDType{Value: id},
		DocumentTypeCode: code.String(),
	}
	if def := tax.ExtensionForKey(key).CodeDef(code); def != nil {
		ref.DocumentDescription = def.Name.In(i18n.ES)
	}
	return ref
}

// qrReference returns the QR reference of the VERI*FACTU or TicketBAI stamp of
// the envelope, or false when it has neither (BT-ES-25).
func qrReference(h *head.Header) (goblubl.Reference, bool) {
	if h == nil {
		return goblubl.Reference{}, false
	}
	if s := h.GetStamp(stampVerifactuQR); s != nil && s.Value != "" {
		return goblubl.Reference{
			ID:                  goblubl.IDType{Value: refQR},
			UUID:                s.Value,
			DocumentDescription: qrSystemVerifactu,
		}, true
	}
	if s := h.GetStamp(tbai.StampQR); s != nil && s.Value != "" {
		return goblubl.Reference{
			ID:                  goblubl.IDType{Value: refQR},
			UUID:                s.Value,
			DocumentDescription: qrSystemTicketBAI,
		}, true
	}
	return goblubl.Reference{}, false
}

// importQR adds the QR to the envelope as a link, as an envelope can't have stamps
// until it is signed (BT-ES-25).
func importQR(in *goblubl.Invoice, h *head.Header) {
	for _, ref := range in.AdditionalDocumentReference {
		url := strings.TrimSpace(ref.UUID)
		if strings.TrimSpace(ref.ID.Value) != refQR || url == "" {
			continue
		}
		link := &head.Link{
			Category: head.LinkCategoryKeyVerification,
			Key:      stampVerifactuQR,
			Title:    "QR VERI*FACTU",
			URL:      url,
		}
		if strings.TrimSpace(ref.DocumentDescription) == qrSystemTicketBAI {
			link.Key = tbai.StampQR
			link.Title = "QR TicketBAI"
		}
		h.AddLink(link)
	}
}

// authorizationRefs returns the reference of each invoicing authorization in the
// supplier identities (BT-ES-26).
func authorizationRefs(inv *bill.Invoice) []goblubl.Reference {
	if inv.Supplier == nil {
		return nil
	}
	var refs []goblubl.Reference
	for _, id := range inv.Supplier.Identities {
		if id.Key != addon.IdentityKeyInvoicingAuthorization {
			continue
		}
		refs = append(refs, goblubl.Reference{
			ID:                  goblubl.IDType{Value: refAuthorization},
			UUID:                id.Code.String(),
			DocumentDescription: id.Description,
		})
	}
	return refs
}

// correctedAmountRefs returns the base, tax and surcharge references with the
// sums of the corrected invoices, leaving their retained taxes out (BT-ES-29).
func correctedAmountRefs(inv *bill.Invoice) []goblubl.Reference {
	zero := inv.Currency.Def().Zero()
	base, taxAmount, surcharge := zero, zero, zero
	found := false
	for _, ref := range inv.Preceding {
		if ref.Tax == nil {
			continue
		}
		found = true
		for _, cat := range ref.Tax.Categories {
			if cat.Retained {
				continue
			}
			for _, r := range cat.Rates {
				base = base.Add(r.Base)
			}
			taxAmount = taxAmount.Add(cat.Amount)
			if cat.Surcharge != nil {
				surcharge = surcharge.Add(*cat.Surcharge)
			}
		}
	}
	if !found {
		return nil
	}
	return []goblubl.Reference{
		{
			ID:                  goblubl.IDType{Value: refRectAmounts},
			DocumentTypeCode:    rectAmountBase,
			DocumentDescription: base.String(),
		},
		{
			ID:                  goblubl.IDType{Value: refRectAmounts},
			DocumentTypeCode:    rectAmountTax,
			DocumentDescription: taxAmount.String(),
		},
		{
			ID:                  goblubl.IDType{Value: refRectAmounts},
			DocumentTypeCode:    rectAmountSurcharge,
			DocumentDescription: surcharge.String(),
		},
	}
}

// importDocumentRefs reads the invoicing authorizations and the correction codes
// and amounts from the fixed references of the Order (BG-24).
func importDocumentRefs(in *goblubl.Invoice, inv *bill.Invoice) {
	importAuthorizations(in, inv)
	importCorrectionCodes(in, inv)
	importCorrectedAmounts(in, inv)
}

// importAuthorizations reads the invoicing authorizations as supplier identities
// (BT-ES-26).
func importAuthorizations(in *goblubl.Invoice, inv *bill.Invoice) {
	if inv.Supplier == nil {
		return
	}
	for _, ref := range in.AdditionalDocumentReference {
		code := cbc.Code(strings.TrimSpace(ref.UUID))
		if strings.TrimSpace(ref.ID.Value) != refAuthorization || code == cbc.CodeEmpty {
			continue
		}
		inv.Supplier.Identities = append(inv.Supplier.Identities, &org.Identity{
			Key:         addon.IdentityKeyInvoicingAuthorization,
			Code:        code,
			Description: strings.TrimSpace(ref.DocumentDescription),
		})
	}
}

// importCorrectionCodes reads the correction type and mode from their
// references (BT-ES-27, BT-ES-28).
func importCorrectionCodes(in *goblubl.Invoice, inv *bill.Invoice) {
	for _, ref := range in.AdditionalDocumentReference {
		var key cbc.Key
		switch strings.TrimSpace(ref.ID.Value) {
		case refRectType:
			key = addon.ExtKeyCorrectionType
		case refRectMode:
			key = addon.ExtKeyCorrectionMode
		}
		code := cbc.Code(strings.TrimSpace(ref.DocumentTypeCode))
		if key == cbc.KeyEmpty || code == cbc.CodeEmpty {
			continue
		}
		if inv.Tax == nil {
			inv.Tax = new(bill.Tax)
		}
		inv.Tax.Ext = inv.Tax.Ext.Set(key, code)
	}
}

// importCorrectedAmounts restores the taxes of the invoice a substitution
// corrects from its amount references (BT-ES-29).
func importCorrectedAmounts(in *goblubl.Invoice, inv *bill.Invoice) {
	var base, taxAmount, surcharge num.Amount
	found := false
	for _, ref := range in.AdditionalDocumentReference {
		if strings.TrimSpace(ref.ID.Value) != refRectAmounts {
			continue
		}
		amount, err := num.AmountFromString(normalizeNumeric(ref.DocumentDescription))
		if err != nil {
			continue
		}
		switch strings.TrimSpace(ref.DocumentTypeCode) {
		case rectAmountBase:
			base = amount
			found = true
		case rectAmountTax:
			taxAmount = amount
			found = true
		case rectAmountSurcharge:
			surcharge = amount
			found = true
		}
	}
	if !found || inv.Tax == nil || inv.Tax.Ext.Get(addon.ExtKeyCorrectionMode) != addon.CorrectionModeSubstitution ||
		len(inv.Preceding) == 0 || inv.Preceding[0] == nil {
		return
	}
	inv.Preceding[0].Tax = correctedTaxTotal(base, taxAmount, surcharge)
}

// correctedTaxTotal returns the tax total of a corrected invoice from its base,
// tax and surcharge amounts, as one VAT rate.
func correctedTaxTotal(base, taxAmount, surcharge num.Amount) *tax.Total {
	rt := &tax.RateTotal{
		Base:   base,
		Amount: taxAmount,
	}
	if !base.IsZero() {
		if !taxAmount.IsZero() || !surcharge.IsZero() {
			p := correctedPercent(taxAmount, base)
			rt.Percent = &p
		}
		if !surcharge.IsZero() {
			rt.Surcharge = &tax.RateTotalSurcharge{
				Percent: correctedPercent(surcharge, base),
				Amount:  surcharge,
			}
		}
	}
	ct := &tax.CategoryTotal{
		Code:   tax.CategoryVAT,
		Rates:  []*tax.RateTotal{rt},
		Amount: taxAmount,
	}
	sum := taxAmount
	if !surcharge.IsZero() {
		s := surcharge
		ct.Surcharge = &s
		sum = sum.Add(surcharge)
	}
	return &tax.Total{
		Categories: []*tax.CategoryTotal{ct},
		Sum:        sum,
	}
}

// correctedPercent returns the percent with the fewest decimals that gives the
// amount from the base, as Calculate works the amount out again from it.
func correctedPercent(amount, base num.Amount) num.Percentage {
	var p num.Percentage
	for exp := uint32(3); exp <= 12; exp++ {
		r := amount.RescaleUp(exp).Divide(base).Rescale(exp)
		p = num.MakePercentage(r.Value(), r.Exp())
		if p.Of(base).Equals(amount) {
			break
		}
	}
	return p
}

// exportPaidDate adds the date of the last advance as the paid date (BT-ES-2)
// when dated advances pay the invoice (BR-ES-1).
func exportPaidDate(inv *bill.Invoice, out *goblubl.Invoice) {
	if inv.Payment == nil || len(inv.Payment.Advances) == 0 {
		return
	}
	if inv.Totals == nil || inv.Totals.Payable.IsNegative() || inv.Totals.Due == nil || inv.Totals.Due.IsPositive() {
		return
	}
	var latest cal.Date
	for _, adv := range inv.Payment.Advances {
		if adv.Date == nil || adv.Date.IsZero() {
			return
		}
		if latest.IsZero() || adv.Date.After(latest.Date) {
			latest = *adv.Date
		}
	}
	paidDate := latest.String()
	out.PrepaidPayment = []goblubl.PrepaidPayment{
		{PaidDate: &paidDate},
	}
}

// importPaidDate restores the paid date (BT-ES-2) on the first advance, which
// comes from the prepaid amount with no date.
func importPaidDate(in *goblubl.Invoice, inv *bill.Invoice) {
	if inv.Payment == nil || len(inv.Payment.Advances) == 0 {
		return
	}
	for _, pp := range in.PrepaidPayment {
		if pp.PaidDate == nil {
			continue
		}
		d := strings.TrimSpace(*pp.PaidDate)
		if d == "" {
			continue
		}
		if t, err := time.Parse("2006-01-02", d); err == nil {
			dt := cal.DateOf(t)
			inv.Payment.Advances[0].Date = &dt
			return
		}
	}
}

// exportParties writes Spanish tax IDs as NIFs, in place of ES VAT numbers
// (BT-32, BT-47), and the type code of a third-party issuer (BT-ES-5).
func exportParties(inv *bill.Invoice, out *goblubl.Invoice) {
	// The base export writes the invoicing authorizations as seller identifiers.
	for _, ref := range authorizationRefs(inv) {
		seller := out.AccountingSupplierParty.Party
		seller.PartyIdentification = slices.DeleteFunc(seller.PartyIdentification, func(id goblubl.Identification) bool {
			return id.ID != nil && id.ID.Value == ref.UUID
		})
	}
	exportSpanishTaxID(inv.Supplier, out.AccountingSupplierParty.Party)
	exportSpanishTaxID(inv.Customer, out.AccountingCustomerParty.Party)
	if inv.Ordering != nil && inv.Ordering.Issuer != nil &&
		out.AccountingSupplierParty.Party != nil &&
		out.AccountingSupplierParty.Party.ServiceProviderParty != nil {
		spp := out.AccountingSupplierParty.Party.ServiceProviderParty
		code := serviceTypeThirdParty
		spp.ServiceTypeCode = &code
		exportSpanishTaxID(inv.Ordering.Issuer, spp.Party)
	}
}

// exportSpanishTaxID writes the Spanish tax ID of a party as a NIF, leaving any
// other tax ID as it is.
func exportSpanishTaxID(p *org.Party, out *goblubl.Party) {
	if p == nil || out == nil || len(out.PartyTaxScheme) == 0 {
		return
	}
	if p.TaxID == nil || p.TaxID.Country.Code() != l10n.ES || p.TaxID.Code == "" {
		return
	}
	if p.TaxID.Scheme == tax.CategoryVAT {
		// The base export already wrote the VAT form (BT-31, BT-48). The AEAT
		// refuses a legal identifier with another text.
		if le := out.PartyLegalEntity; le != nil && le.CompanyID != nil && le.CompanyID.Value == p.TaxID.Code.String() {
			le.CompanyID.Value = p.TaxID.String()
		}
		return
	}
	scheme := taxSchemeIDFC
	out.PartyTaxScheme[0] = goblubl.PartyTaxScheme{
		CompanyID: &goblubl.IDType{
			SchemeID: &scheme,
			Value:    p.TaxID.Code.String(),
		},
		TaxScheme: &goblubl.TaxScheme{
			ID: goblubl.IDType{Value: goblubl.TaxSchemeTaxRegistration},
		},
	}
}

// importParties restores the NIFs of the seller, buyer and third-party issuer
// as tax IDs, in place of tax identities (BT-32, BT-47, BT-ES-4).
func importParties(in *goblubl.Invoice, inv *bill.Invoice) {
	importSpanishTaxID(in.AccountingSupplierParty.Party, inv.Supplier)
	importSpanishTaxID(in.AccountingCustomerParty.Party, inv.Customer)
	if inv.Ordering != nil &&
		in.AccountingSupplierParty.Party != nil &&
		in.AccountingSupplierParty.Party.ServiceProviderParty != nil {
		importSpanishTaxID(in.AccountingSupplierParty.Party.ServiceProviderParty.Party, inv.Ordering.Issuer)
	}
}

// importSpanishTaxID restores the NIF of a party with no tax ID as a Spanish
// tax ID, and drops the tax identity that held it.
func importSpanishTaxID(in *goblubl.Party, p *org.Party) {
	if in == nil || p == nil {
		return
	}
	if p.TaxID != nil {
		importSpanishVATForm(p)
		return
	}
	var code cbc.Code
	for _, pts := range in.PartyTaxScheme {
		if pts.TaxScheme != nil &&
			strings.TrimSpace(pts.TaxScheme.ID.Value) == goblubl.TaxSchemeTaxRegistration &&
			pts.CompanyID != nil && pts.CompanyID.SchemeID != nil &&
			strings.TrimSpace(*pts.CompanyID.SchemeID) == taxSchemeIDFC {
			if v := strings.TrimSpace(pts.CompanyID.Value); v != "" {
				code = cbc.Code(v)
				break
			}
		}
	}
	if code == cbc.CodeEmpty {
		return
	}
	p.TaxID = &tax.Identity{
		Country: l10n.ES.Tax(),
		Code:    code,
	}
	var kept []*org.Identity
	for _, id := range p.Identities {
		if id.Scope == org.IdentityScopeTax && strings.TrimSpace(id.Code.String()) == code.String() {
			continue
		}
		kept = append(kept, id)
	}
	p.Identities = kept
}

// importSpanishVATForm marks a Spanish tax ID received in the VAT form (BT-31,
// BT-48) with the scheme VAT, and gives its number in the identities as the NIF.
func importSpanishVATForm(p *org.Party) {
	if p.TaxID.Country.Code() != l10n.ES {
		return
	}
	p.TaxID.Normalize()
	p.TaxID.Scheme = tax.CategoryVAT
	p.Identities = slices.DeleteFunc(p.Identities, func(id *org.Identity) bool {
		return id.Scope == org.IdentityScopeTax && id.Code == p.TaxID.Code
	})
	for _, id := range p.Identities {
		if id.Scope == org.IdentityScopeLegal && id.Code.String() == p.TaxID.String() {
			id.Code = p.TaxID.Code
		}
	}
}

// exportLines writes the item properties of the Order and the tax type of each
// line charge (BG-32, BT-ES-22 to BT-ES-24).
func exportLines(inv *bill.Invoice, out *goblubl.Invoice) {
	for i := range out.InvoiceLines {
		line := inv.Lines[i]
		outLine := &out.InvoiceLines[i]
		if line.Item != nil && outLine.Item != nil {
			exportLineProperties(line, outLine.Item)
		}
		for j, ch := range line.Charges {
			if code := ch.Ext.Get(addon.ExtKeyChargeTax); code != cbc.CodeEmpty {
				outLine.AllowanceCharge[j].TaxCategory = []*goblubl.TaxCategory{
					{
						TaxScheme: &goblubl.TaxScheme{
							TaxTypeCode: &goblubl.IDType{Value: code.String()},
						},
					},
				}
			}
		}
	}
}

// exportLineProperties writes the regime key and attributes as REGI, RCAT and
// INFO properties, in place of properties named by label (BG-32).
func exportLineProperties(line *bill.Line, item *goblubl.Item) {
	var baseProps []goblubl.AdditionalItemProperty
	if item.AdditionalItemProperty != nil {
		baseProps = *item.AdditionalItemProperty
	}

	props := regimeProperties(line.Taxes)

	for j, attr := range line.Item.Attributes {
		if prop := attr.Ext.Get(addon.ExtKeyPropertySituation); prop != cbc.CodeEmpty {
			props = append(props, goblubl.AdditionalItemProperty{
				Name:           propCadastral,
				Value:          attr.Text,
				ValueQualifier: []string{prop.String()},
			})
			continue
		}
		// The base export wrote the text or the amount as the value.
		props = append(props, goblubl.AdditionalItemProperty{
			Name:  propInfo,
			Value: baseProps[j].Value,
		})
	}

	item.AdditionalItemProperty = nil
	if len(props) > 0 {
		item.AdditionalItemProperty = &props
	}
}

// regimeProperties returns a REGI property for each regime key of the VAT, IGIC or
// IPSI tax (BT-ES-24).
func regimeProperties(taxes tax.Set) []goblubl.AdditionalItemProperty {
	tc := lineTaxCombo(taxes)
	if tc == nil {
		return nil
	}
	qual := taxQualifierVAT
	switch tc.Category {
	case es.TaxCategoryIGIC:
		qual = taxQualifierIGIC
	case es.TaxCategoryIPSI:
		qual = taxQualifierIPSI
	}
	var props []goblubl.AdditionalItemProperty
	for _, ext := range []cbc.Key{addon.ExtKeyRegime, addon.ExtKeyRegimeAdditional} {
		if key := tc.Ext.Get(ext); key != cbc.CodeEmpty {
			props = append(props, goblubl.AdditionalItemProperty{
				Name:           propRegime,
				Value:          key.String(),
				ValueQualifier: []string{qual},
			})
		}
	}
	return props
}

// importLines reads the REGI, RCAT and INFO item properties and the tax type of
// each line charge (BG-32, BT-ES-22 to BT-ES-24).
func importLines(in *goblubl.Invoice, inv *bill.Invoice) {
	idx := 0
	for i := range in.InvoiceLines {
		inLine := &in.InvoiceLines[i]
		if inLine.Price == nil {
			continue
		}
		if idx >= len(inv.Lines) {
			break
		}
		line := inv.Lines[idx]
		idx++

		if inLine.Item != nil && inLine.Item.AdditionalItemProperty != nil && line.Item != nil {
			importLineProperties(line, *inLine.Item.AdditionalItemProperty)
		}
		if inLine.Item != nil {
			importLineTax(line, inLine.Item)
		}

		chIdx := 0
		for _, ac := range inLine.AllowanceCharge {
			if ac == nil || !ac.ChargeIndicator {
				continue
			}
			if chIdx < len(line.Charges) &&
				len(ac.TaxCategory) > 0 && ac.TaxCategory[0] != nil &&
				ac.TaxCategory[0].TaxScheme != nil &&
				ac.TaxCategory[0].TaxScheme.TaxTypeCode != nil {
				if v := strings.TrimSpace(ac.TaxCategory[0].TaxScheme.TaxTypeCode.Value); v != "" {
					line.Charges[chIdx].Ext = line.Charges[chIdx].Ext.Set(
						addon.ExtKeyChargeTax,
						cbc.Code(v),
					)
				}
			}
			chIdx++
		}
	}
}

// importLineProperties reads REGI back into the regime keys and RCAT and INFO
// into attributes, keeping the other attributes.
func importLineProperties(line *bill.Line, props []goblubl.AdditionalItemProperty) {
	baseAttrs := line.Item.Attributes
	baseIdx := 0
	var attrs []*org.Attribute
	var regimes []cbc.Code
	for _, prop := range props {
		var baseAttr *org.Attribute
		hasBase := prop.Name != "" &&
			(prop.Value != "" || (prop.ValueQuantity != nil && prop.ValueQuantity.Value != ""))
		if hasBase && baseIdx < len(baseAttrs) {
			baseAttr = baseAttrs[baseIdx]
			baseIdx++
		}

		val := strings.TrimSpace(prop.Value)
		switch strings.TrimSpace(prop.Name) {
		case propRegime:
			if val != "" {
				regimes = append(regimes, cbc.Code(val))
			}
		case propCadastral:
			attr := &org.Attribute{
				Label: attrLabelRCAT,
				Text:  val,
			}
			if len(prop.ValueQualifier) > 0 {
				if q := strings.TrimSpace(prop.ValueQualifier[0]); q != "" {
					attr.Ext = attr.Ext.Set(addon.ExtKeyPropertySituation, cbc.Code(q))
				}
			}
			attrs = append(attrs, attr)
		case propInfo:
			if baseAttr != nil {
				baseAttr.Label = attrLabelINFO
				attrs = append(attrs, baseAttr)
				continue
			}
			attrs = append(attrs, &org.Attribute{
				Label: attrLabelINFO,
				Text:  val,
			})
		default:
			if baseAttr != nil {
				attrs = append(attrs, baseAttr)
			}
		}
	}
	line.Item.Attributes = attrs
	setLineRegimes(line.Taxes, regimes)
}

// setLineRegimes puts the lowest key first, as the addon does, because the import
// reads it before Calculate.
func setLineRegimes(taxes tax.Set, keys []cbc.Code) {
	tc := lineTaxCombo(taxes)
	if tc == nil {
		return
	}
	slices.Sort(keys)
	if len(keys) > 0 {
		tc.Ext = tc.Ext.Set(addon.ExtKeyRegime, keys[0])
	}
	if len(keys) > 1 {
		tc.Ext = tc.Ext.Set(addon.ExtKeyRegimeAdditional, keys[1])
	}
}

func normalizeNumeric(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "+")
	if rest, ok := strings.CutPrefix(s, "-."); ok {
		return "-0." + rest
	}
	if strings.HasPrefix(s, ".") {
		return "0" + s
	}
	return s
}

func parseAmount(a goblubl.Amount) (num.Amount, bool) {
	s := normalizeNumeric(a.Value)
	if s == "" {
		return num.AmountZero, false
	}
	v, err := num.AmountFromString(s)
	if err != nil {
		return num.AmountZero, false
	}
	return v, true
}

func parseOptAmount(a *goblubl.Amount, exp uint32) *num.Amount {
	if a == nil {
		return nil
	}
	v, ok := parseAmount(*a)
	if !ok {
		return nil
	}
	v = v.RescaleUp(exp)
	return &v
}

func parsePercent(s *string) *num.Percentage {
	if s == nil {
		return nil
	}
	v := normalizeNumeric(*s)
	if v == "" {
		return nil
	}
	if !strings.HasSuffix(v, "%") {
		v += "%"
	}
	p, err := num.PercentageFromString(v)
	if err != nil {
		return nil
	}
	return &p
}
