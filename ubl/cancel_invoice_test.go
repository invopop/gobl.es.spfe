package ubl_test

import (
	"path/filepath"
	"testing"

	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/cal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCancelInvoice(t *testing.T) {
	date := cal.MakeDate(2026, 11, 20)

	t.Run("message", func(t *testing.T) {
		env := loadExampleEnvelope(t, filepath.Join("..", "examples", "invoice-es-spfe-b2b.yaml"))
		doc, err := spfeubl.CancelInvoice(env, "CANCEL-20261120-0001", date)
		require.NoError(t, err)
		data, err := goblubl.Encode(doc)
		require.NoError(t, err)
		require.NoError(t, validateSchema(data))
		compareOrUpdateGolden(t, filepath.Join("testdata", "cancel", "out", "invoice-es-spfe-b2b.xml"), data)
	})

	t.Run("same invoice as the one sent", func(t *testing.T) {
		files, err := filepath.Glob(filepath.Join("..", "examples", "invoice-*.yaml"))
		require.NoError(t, err)
		require.NotEmpty(t, files)
		for _, file := range files {
			env := loadExampleEnvelope(t, file)
			doc, err := spfeubl.CancelInvoice(env, "0001", date)
			require.NoError(t, err)
			sent, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
			require.NoError(t, err)

			ref := doc.DocumentResponse[0].DocumentReference
			seller := sent.AccountingSupplierParty.Party
			assert.Equal(t, sent.ID, ref.ID, file)
			assert.Equal(t, sent.IssueDate, ref.IssueDate, file)
			assert.Equal(t, seller.PartyTaxScheme[0].CompanyID, ref.IssuerParty.PartyTaxScheme[0].CompanyID, file)
			assert.Equal(t, seller.PartyLegalEntity.RegistrationName, ref.IssuerParty.PartyLegalEntity.RegistrationName, file)
		}
	})

	t.Run("not an invoice", func(t *testing.T) {
		env := loadExampleEnvelope(t, filepath.Join("..", "examples", "status-es-spfe-payment.yaml"))
		_, err := spfeubl.CancelInvoice(env, "0001", date)
		assert.ErrorContains(t, err, "only invoices can be cancelled")
	})
}
