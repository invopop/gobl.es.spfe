package ubl_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.es.spfe/addon"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportStatusWithoutCode(t *testing.T) {
	env := loadExampleEnvelope(t, filepath.Join("..", "examples", "status-es-spfe-default.yaml"))
	env.Extract().(*bill.Status).Lines[0].Ext = tax.Extensions{}
	_, err := goblubl.Export(env, goblubl.WithFormat(spfeubl.Format))
	assert.ErrorContains(t, err, "ext 'es-spfe-status' is missing")
}

func importStatusXML(t *testing.T, data string) (*gobl.Envelope, error) {
	t.Helper()
	doc, err := goblubl.Decode([]byte(data))
	require.NoError(t, err)
	return goblubl.Import(doc, goblubl.WithFormat(spfeubl.Format))
}

func readAEATPayment(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "parse", "aeat-status-payment.xml"))
	require.NoError(t, err)
	return string(raw)
}

func secondInvoice(data, old, repl string) string {
	start := strings.Index(data, "<cac:DocumentResponse>")
	end := strings.Index(data, "</cac:DocumentResponse>") + len("</cac:DocumentResponse>")
	return data[:end] + strings.Replace(data[start:end], old, repl, 1) + data[end:]
}

func TestImportStatusSupplier(t *testing.T) {
	t.Run("parties of the message are not read", func(t *testing.T) {
		const receiver = `<cac:ReceiverParty>
			<cac:PartyTaxScheme><cbc:CompanyID>ESB85905495</cbc:CompanyID><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:PartyTaxScheme>
			<cac:PartyLegalEntity><cbc:RegistrationName>Receiver SL</cbc:RegistrationName></cac:PartyLegalEntity>
		</cac:ReceiverParty>`
		data := strings.Replace(readAEATPayment(t), "xxxx", "A12345674", 1)
		env, err := importStatusXML(t, strings.Replace(data, "<cac:ReceiverParty/>", receiver, 1))
		require.NoError(t, err)
		st := env.Extract().(*bill.Status)
		assert.Equal(t, "A12345674", st.Supplier.TaxID.Code.String())
		assert.Equal(t, "aaaa", st.Supplier.Name)
		assert.Nil(t, st.Customer)
	})

	t.Run("one issuer with two names", func(t *testing.T) {
		env, err := importStatusXML(t, secondInvoice(readAEATPayment(t), "aaaa", "bbbb"))
		require.NoError(t, err)
		st := env.Extract().(*bill.Status)
		assert.Len(t, st.Lines, 2)
		assert.Equal(t, "aaaa", st.Supplier.Name)
	})
}

func TestImportStatusUUID(t *testing.T) {
	withUUID := func(t *testing.T, id string) *bill.Status {
		t.Helper()
		data := strings.Replace(readAEATPayment(t), "<cbc:IssueDate>", "<cbc:UUID>"+id+"</cbc:UUID><cbc:IssueDate>", 1)
		env, err := importStatusXML(t, data)
		require.NoError(t, err)
		return env.Extract().(*bill.Status)
	}

	t.Run("valid", func(t *testing.T) {
		assert.Equal(t, staticUUID, withUUID(t, " "+staticUUID.String()+" ").UUID)
	})

	t.Run("invalid", func(t *testing.T) {
		id := withUUID(t, "message-1").UUID
		assert.NotEqual(t, "message-1", id.String())
		assert.NoError(t, id.Validate())
	})
}

func TestImportStatusDates(t *testing.T) {
	t.Run("goods received before the due date", func(t *testing.T) {
		data := strings.Replace(readAEATPayment(t), "<cac:Status>",
			"<cac:Status><cbc:ReferenceDate>2026-10-01</cbc:ReferenceDate><cac:Condition><cbc:AttributeID>ShipmentDate</cbc:AttributeID></cac:Condition></cac:Status><cac:Status>", 1)
		env, err := importStatusXML(t, data)
		require.NoError(t, err)
		line := env.Extract().(*bill.Status).Lines[0]
		require.Len(t, line.Complements, 1)
		assert.Equal(t, "2026-10-20", line.Complements[0].Instance().(*addon.StatusDates).DueDate.String())
	})

	t.Run("invalid due date", func(t *testing.T) {
		_, err := importStatusXML(t, strings.Replace(readAEATPayment(t), "2026-10-20", "20-10-2026", 1))
		assert.ErrorContains(t, err, "document response 1: due date")
	})
}

func TestImportStatusErrors(t *testing.T) {
	t.Run("two indicators on a payment", func(t *testing.T) {
		data := strings.Replace(readAEATPayment(t), "</cac:Response>",
			"<cac:Status><cbc:StatusReason>CorrectedInvoice</cbc:StatusReason></cac:Status>"+
				"<cac:Status><cbc:StatusReason>NegativeAmountInvoice</cbc:StatusReason></cac:Status></cac:Response>", 1)
		_, err := importStatusXML(t, data)
		assert.ErrorContains(t, err, "ext 'es-spfe-status-indicator' cannot be both 'CorrectedInvoice' and 'NegativeAmountInvoice'")
	})

	t.Run("two indicators on a collection", func(t *testing.T) {
		data := strings.Replace(readAEATPayment(t), ">PAYMENT<", ">SETTLEMENT<", 1)
		data = strings.Replace(data, "</cac:Response>",
			"<cac:Status><cbc:StatusReason>CorrectedInvoice</cbc:StatusReason><cac:Condition><cbc:AttributeID>FinancingArrangement</cbc:AttributeID></cac:Condition></cac:Status></cac:Response>", 1)
		_, err := importStatusXML(t, data)
		assert.ErrorContains(t, err, "ext 'es-spfe-status-indicator' cannot be both 'CorrectedInvoice' and 'FinancingArrangement'")
	})

	t.Run("two codes on a rejection", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("testdata", "convert", "out", "status-es-spfe-rejection.xml"))
		require.NoError(t, err)
		data := strings.Replace(string(raw), "</cac:Response>",
			"<cac:Status><cbc:ConditionCode>02</cbc:ConditionCode></cac:Status></cac:Response>", 1)
		_, err = importStatusXML(t, data)
		assert.ErrorContains(t, err, "ext 'es-spfe-status-rejection' cannot be both '01' and '02'")
	})

	t.Run("cancel code of an invoice is not supported", func(t *testing.T) {
		data := strings.Replace(readAEATPayment(t), ">PAYMENT<", ">CANCELINVOICE<", 1)
		_, err := importStatusXML(t, data)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported response code 'CANCELINVOICE'")
	})

	t.Run("recipient and issuer codes in one message", func(t *testing.T) {
		data := secondInvoice(readAEATPayment(t), ">PAYMENT<", ">SETTLEMENT<")
		_, err := importStatusXML(t, data)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "BR-ANEXOII-4")
	})

	t.Run("invoices of two issuers", func(t *testing.T) {
		data := secondInvoice(readAEATPayment(t), "xxxx", "A12345674")
		_, err := importStatusXML(t, data)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "same issuer")
	})
}

func TestStatusIndicator(t *testing.T) {
	examples := map[cbc.Code]string{
		addon.StatusIndicatorCorrected: "payment",
		addon.StatusIndicatorNegative:  "payment",
		addon.StatusIndicatorFinancing: "settlement",
	}
	for code, name := range examples {
		t.Run(code.String(), func(t *testing.T) {
			env := loadExampleEnvelope(t, filepath.Join("..", "examples", "status-es-spfe-"+name+".yaml"))
			line := env.Extract().(*bill.Status).Lines[0]
			line.Ext = line.Ext.Set(addon.ExtKeyStatusIndicator, code)
			line.Complements = nil
			doc, err := goblubl.Export(env, goblubl.WithFormat(spfeubl.Format))
			require.NoError(t, err)
			data, err := goblubl.Encode(doc)
			require.NoError(t, err)

			env, err = importStatusXML(t, string(data))
			require.NoError(t, err)
			line = env.Extract().(*bill.Status).Lines[0]
			assert.Equal(t, code, line.Ext.Get(addon.ExtKeyStatusIndicator))
			assert.Empty(t, line.Complements)
		})
	}
}

func TestExportStatusWithoutField(t *testing.T) {
	export := func(t *testing.T, name string, change func(*bill.StatusLine)) string {
		t.Helper()
		env := loadExampleEnvelope(t, filepath.Join("..", "examples", "status-es-spfe-"+name+".yaml"))
		change(env.Extract().(*bill.Status).Lines[0])
		doc, err := goblubl.Export(env, goblubl.WithFormat(spfeubl.Format))
		require.NoError(t, err)
		data, err := goblubl.Encode(doc)
		require.NoError(t, err)
		return string(data)
	}

	t.Run("collection indicator on a payment", func(t *testing.T) {
		data := export(t, "payment", func(line *bill.StatusLine) {
			line.Ext = line.Ext.Set(addon.ExtKeyStatusIndicator, addon.StatusIndicatorFinancing)
		})
		assert.NotContains(t, data, "FinancingArrangement")
	})

	t.Run("payment indicator on a collection", func(t *testing.T) {
		data := export(t, "settlement", func(line *bill.StatusLine) {
			line.Ext = line.Ext.Set(addon.ExtKeyStatusIndicator, addon.StatusIndicatorCorrected)
		})
		assert.NotContains(t, data, "CorrectedInvoice")
	})

	t.Run("empty due date on a collection", func(t *testing.T) {
		data := export(t, "settlement", func(line *bill.StatusLine) {
			line.Complements[0].Instance().(*addon.StatusDates).DueDate = new(cal.Date)
		})
		assert.NotContains(t, data, "ReferenceDate")
	})
}

func TestImportStatusCancellation(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "convert", "out", "status-es-spfe-cancel-payment.xml"))
	require.NoError(t, err)
	types := map[cbc.Code]cbc.Key{
		addon.StatusCancelRejection:  bill.StatusTypeResponse,
		addon.StatusCancelSettlement: bill.StatusTypeUpdate,
		addon.StatusCancelDefault:    bill.StatusTypeUpdate,
	}
	for code, typ := range types {
		t.Run(code.String(), func(t *testing.T) {
			env, err := importStatusXML(t, strings.Replace(string(raw), ">CANCELPAYMENT<", ">"+code.String()+"<", 1))
			require.NoError(t, err)
			st := env.Extract().(*bill.Status)
			assert.Equal(t, typ, st.Type)
			assert.Equal(t, bill.StatusLineOther, st.Lines[0].Key)
			assert.Equal(t, code, st.Lines[0].Ext.Get(addon.ExtKeyStatus))
		})
	}
}
