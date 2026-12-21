package ubl_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/invopop/gobl"
	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/pkg/examples"
	"github.com/invopop/gobl/uuid"
	"github.com/lestrrat-go/helium"
	"github.com/lestrrat-go/helium/xsd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const staticUUID uuid.UUID = "0195ce71-dc9c-72c8-bf2c-9890a4a9f0a2"

var updateOut = flag.Bool("update", false, "Update the golden files in testdata")

// loadSchema compiles the UBL 2.5 invoice schema once for all the tests. The
// compiler does not leave the folder of a schema, so it starts in the parent one.
var loadSchema = sync.OnceValues(func() (*xsd.Schema, error) {
	dir := filepath.Join("testdata", "schema")
	data, err := os.ReadFile(filepath.Join(dir, "maindoc", "UBL-Invoice-2.5.xsd"))
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	doc, err := helium.NewParser().Parse(ctx, bytes.ReplaceAll(data, []byte("../common/"), []byte("common/")))
	if err != nil {
		return nil, err
	}
	return xsd.NewCompiler().BaseDir(dir).FS(helium.PermissiveFS()).Compile(ctx, doc)
})

// validateSchema checks the XML against the UBL 2.5 invoice schema.
func validateSchema(data []byte) error {
	schema, err := loadSchema()
	if err != nil {
		return err
	}
	ctx := context.Background()
	doc, err := helium.NewParser().Parse(ctx, data)
	if err != nil {
		return err
	}
	collector := helium.NewErrorCollector(ctx, helium.ErrorLevelNone)
	if err := xsd.NewValidator(schema).ErrorHandler(collector).Validate(ctx, doc); err != nil {
		return errors.Join(append(collector.Errors(), err)...)
	}
	return nil
}

func TestConvertExamples(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "examples", "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			env := loadExampleEnvelope(t, file)
			doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
			require.NoError(t, err)
			data, err := goblubl.Encode(doc)
			require.NoError(t, err)
			require.NoError(t, validateSchema(data))

			outPath := filepath.Join("testdata", "convert", "out", strings.TrimSuffix(name, ".yaml")+".xml")
			compareOrUpdateGolden(t, outPath, data)
		})
	}
}

func TestConvertExampleFaithful(t *testing.T) {
	env := loadExampleEnvelope(t, filepath.Join("..", "examples", "invoice-es-spfe-b2b.yaml"))
	doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.FormatFaithful))
	require.NoError(t, err)
	assert.True(t, doc.CopyIndicator)

	data, err := goblubl.Encode(doc)
	require.NoError(t, err)
	assert.Contains(t, string(data), "<cbc:CopyIndicator>true</cbc:CopyIndicator>")
	require.NoError(t, validateSchema(data))

	outPath := filepath.Join("testdata", "convert", "out", "invoice-es-spfe-b2b-faithful.xml")
	compareOrUpdateGolden(t, outPath, data)
}

func TestParseExamples(t *testing.T) {
	convertFiles, err := filepath.Glob(filepath.Join("testdata", "convert", "out", "*.xml"))
	require.NoError(t, err)
	require.NotEmpty(t, convertFiles)

	aeatFiles, err := filepath.Glob(filepath.Join("testdata", "parse", "*.xml"))
	require.NoError(t, err)
	require.NotEmpty(t, aeatFiles)

	files := append(convertFiles, aeatFiles...)
	for _, file := range files {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			env := parseUBLFile(t, file)
			env.Head.UUID = staticUUID
			if inv, ok := env.Extract().(*bill.Invoice); ok {
				inv.UUID = staticUUID
			}
			require.NoError(t, env.Calculate())

			outPath := filepath.Join("testdata", "parse", "out", strings.TrimSuffix(name, ".xml")+".json")
			if *updateOut {
				data, err := json.MarshalIndent(env, "", "\t")
				require.NoError(t, err)
				require.NoError(t, os.MkdirAll(filepath.Dir(outPath), 0o755))
				require.NoError(t, os.WriteFile(outPath, append(data, '\n'), 0o644))
				return
			}

			data, err := json.MarshalIndent(env.Extract(), "", "\t")
			require.NoError(t, err)

			expectedBytes, err := os.ReadFile(outPath)
			require.NoError(t, err)
			expected := new(gobl.Envelope)
			require.NoError(t, json.Unmarshal(expectedBytes, expected))
			expectedData, err := json.MarshalIndent(expected.Extract(), "", "\t")
			require.NoError(t, err)

			assert.JSONEq(t, string(expectedData), string(data), "Invoice should match expected JSON. Update with -update flag.")
		})
	}
}

func TestRoundTripExamples(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "convert", "out", "*.xml"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			env := parseUBLFile(t, file)

			t.Run("validate", func(t *testing.T) {
				err := env.Validate()
				if name == "invoice-es-spfe-export-usd.xml" {
					// Zero-tax USD export carries 0.00 tax in both USD and EUR
					// and no TaxExchangeRate, so the exchange rate to EUR
					// cannot be recovered on import (BT-6).
					require.Error(t, err)
					assert.Contains(t, err.Error(), "GOBL-ES-SPFE-BILL-INVOICE-02")
					return
				}
				assert.NoError(t, err)
			})

			t.Run("round-trip", func(t *testing.T) {
				doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(spfeubl.Format))
				require.NoError(t, err)
				got, err := goblubl.Encode(doc)
				require.NoError(t, err)

				if name == "invoice-es-spfe-b2b-faithful.xml" {
					// CopyIndicator is dropped on import, so re-exporting with
					// Format matches the plain original rather than the faithful
					// copy.
					plain, err := os.ReadFile(filepath.Join("testdata", "convert", "out", "invoice-es-spfe-b2b.xml"))
					require.NoError(t, err)
					assert.Equal(t, string(plain), string(got))
					return
				}

				expected, err := os.ReadFile(file)
				require.NoError(t, err)
				assert.Equal(t, string(expected), string(got))
			})
		})
	}
}

func loadExampleEnvelope(t *testing.T, path string) *gobl.Envelope {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	data, err := examples.Convert(raw, examples.IsEnvelope(path))
	require.NoError(t, err)
	env := new(gobl.Envelope)
	require.NoError(t, json.Unmarshal(data, env))
	return env
}

func parseUBLFile(t *testing.T, path string) *gobl.Envelope {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	doc, err := goblubl.Decode(raw)
	require.NoError(t, err)
	env, err := goblubl.Import(doc)
	require.NoError(t, err)
	return env
}

func compareOrUpdateGolden(t *testing.T, outPath string, data []byte) {
	t.Helper()
	if *updateOut {
		require.NoError(t, os.MkdirAll(filepath.Dir(outPath), 0o755))
		require.NoError(t, os.WriteFile(outPath, data, 0o644))
		return
	}
	expected, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Equal(t, string(expected), string(data), "Output should match expected XML. Update with -update flag.")
}
