package addon

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/pkg/here"
)

// IdentityKeyInvoicingAuthorization is the key of the supplier identity with an
// invoicing authorization of the tax agency (BT-ES-26).
const IdentityKeyInvoicingAuthorization cbc.Key = "es-invoicing-authorization"

var identities = []*cbc.Definition{
	{
		Key: IdentityKeyInvoicingAuthorization,
		Name: i18n.String{
			i18n.EN: "Invoicing Authorization",
			i18n.ES: "Autorización de Facturación",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Reference number of an invoicing authorization that the tax agency
				granted to the supplier (BT-ES-26), with its description (BT-123).
				Only for the invoices issued under it.
			`),
			i18n.ES: here.Doc(`
				Número de referencia de una autorización de facturación concedida al
				emisor por la administración tributaria (BT-ES-26), con su descripción
				(BT-123). Solo para las facturas expedidas a su amparo.
			`),
		},
		Sources: sourceAnnexI,
	},
}
