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

func TestFormatRegistered(t *testing.T) {
	f := convert.FormatFor(spfeubl.Key)
	require.NotNil(t, f)
	assert.Equal(t, cbc.Key("ubl"), f.Syntax)
	assert.Contains(t, f.Countries, l10n.ES)
	assert.NotEmpty(t, f.Import)
}
