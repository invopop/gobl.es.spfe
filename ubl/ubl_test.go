package ubl_test

import (
	"testing"

	spfeubl "github.com/invopop/gobl.es.spfe/ubl"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/convert"
	"github.com/invopop/gobl/l10n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatsRegistered(t *testing.T) {
	for _, k := range []cbc.Key{spfeubl.Key, spfeubl.KeyFaithful} {
		f := convert.FormatFor(k)
		require.NotNil(t, f, k)
		assert.Equal(t, cbc.Key("ubl"), f.Syntax)
		assert.Contains(t, f.Countries, l10n.ES)
	}
	assert.NotEmpty(t, spfeubl.Format.Import)
	assert.Empty(t, spfeubl.FormatFaithful.Import)
}
