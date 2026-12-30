package ubl_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/invopop/gobl"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readDocumentStatus(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "document-status", "aeat-query.xml"))
	require.NoError(t, err)
	return string(data)
}

func importDocumentStatus(t *testing.T, data string) ([]*gobl.Envelope, error) {
	t.Helper()
	ds, err := goblubl.DecodeDocumentStatus([]byte(data))
	require.NoError(t, err)
	return spfeubl.ImportDocumentStatus(ds)
}

func TestImportDocumentStatus(t *testing.T) {
	t.Run("statuses of both sides", func(t *testing.T) {
		envs, err := importDocumentStatus(t, readDocumentStatus(t))
		require.NoError(t, err)

		for _, env := range envs {
			env.Head.UUID = staticUUID
			env.Extract().(*bill.Status).UUID = staticUUID
			require.NoError(t, env.Calculate())
		}
		data, err := json.MarshalIndent(envs, "", "\t")
		require.NoError(t, err)
		compareOrUpdateGolden(t, filepath.Join("testdata", "document-status", "out", "aeat-query.json"), append(data, '\n'))
	})

	t.Run("valid with the name of the issuer", func(t *testing.T) {
		envs, err := importDocumentStatus(t, readDocumentStatus(t))
		require.NoError(t, err)
		require.NotEmpty(t, envs)
		for _, env := range envs {
			assert.ErrorContains(t, env.Validate(), "GOBL-ES-SPFE-BILL-STATUS-01")
			env.Extract().(*bill.Status).Supplier.Name = "Certificado uno telematicas"
			require.NoError(t, env.Calculate())
			assert.NoError(t, env.Validate())
		}
	})

	t.Run("receipt", func(t *testing.T) {
		envs, err := spfeubl.ImportDocumentStatus(&goblubl.DocumentStatus{
			DocumentResponse: &goblubl.DocumentStatusResponse{
				Response: &goblubl.Response{ResponseCode: &goblubl.IDType{Value: "200"}},
			},
		})
		require.NoError(t, err)
		assert.Empty(t, envs)
	})

	t.Run("unknown code", func(t *testing.T) {
		envs, err := importDocumentStatus(t, strings.Replace(readDocumentStatus(t), ">PAYMENT<", ">OTHER<", 1))
		assert.Len(t, envs, 2)
		assert.ErrorContains(t, err, "additional document response 2, invoice 'F2026-0002'")
		assert.ErrorContains(t, err, "unsupported response code 'OTHER'")
	})

	t.Run("missing invoice", func(t *testing.T) {
		ds, err := goblubl.DecodeDocumentStatus([]byte(readDocumentStatus(t)))
		require.NoError(t, err)
		ds.AdditionalDocumentResponse[1].DocumentReference = nil
		envs, err := spfeubl.ImportDocumentStatus(ds)
		assert.Len(t, envs, 2)
		assert.ErrorContains(t, err, "additional document response 2: document reference is missing")
	})

	t.Run("missing code", func(t *testing.T) {
		envs, err := importDocumentStatus(t, strings.Replace(readDocumentStatus(t), "<cbc:ResponseCode>ACCEPTED</cbc:ResponseCode>", "", 1))
		assert.Len(t, envs, 3)
		assert.ErrorContains(t, err, "response code is missing")
	})
}
