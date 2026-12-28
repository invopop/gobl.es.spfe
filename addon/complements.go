package addon

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/schema"
)

// SchemaBase is the base of the schema IDs of the SPFE complements.
const SchemaBase schema.ID = "https://spfe.gobl.org/v1"

func init() {
	schema.Register(SchemaBase,
		StatusDates{},
	)
}

// StatusDates holds the dates of a status message (Annex II) that a GOBL status
// line has no field for.
type StatusDates struct {
	// Date the payment of the invoice is due (BR-PAGO-3).
	DueDate *cal.Date `json:"due_date" jsonschema:"title=Due Date"`
}
