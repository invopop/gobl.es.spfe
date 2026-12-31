package addon

import (
	"fmt"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

func normalizeAttribute(attr *org.Attribute) {
	if attr == nil {
		return
	}
	if attr.Text == "" && attr.Ext.Get(ExtKeyPropertySituation).In(PropertyNoReference, PropertyAbroad) {
		attr.Text = "-"
	}
}

func orgAttributeRules() *rules.Set {
	return rules.For(new(org.Attribute),
		rules.Field("ext",
			rules.Assert("01", fmt.Sprintf("item attribute ext '%s' must be a valid L6 property situation code (BT-ES-23)", ExtKeyPropertySituation),
				tax.ExtensionHasValidCode(ExtKeyPropertySituation),
			),
		),
		rules.When(
			is.Func(fmt.Sprintf("property situation %s or %s", PropertySpain, PropertyBasqueNavarre), attrPropertyIn(PropertySpain, PropertyBasqueNavarre)),
			rules.Field("text",
				rules.Assert("02", fmt.Sprintf("item attribute text (cadastral reference) is required when property situation is %s or %s (BR-ES-25)", PropertySpain, PropertyBasqueNavarre),
					is.Present,
				),
			),
		),
		rules.When(
			is.Func(fmt.Sprintf("property situation %s or %s", PropertyNoReference, PropertyAbroad), attrPropertyIn(PropertyNoReference, PropertyAbroad)),
			rules.Field("text",
				rules.Assert("03", fmt.Sprintf("item attribute text (cadastral reference) must be empty or '-' when property situation is %s or %s (BR-ES-25)", PropertyNoReference, PropertyAbroad),
					is.In("", "-"),
				),
			),
		),
		rules.When(
			is.Func("no property situation", attrPropertyIn(cbc.CodeEmpty)),
			rules.Assert("04", "item attribute text or amount is required (BR-54)",
				is.Func("text or amount", attrHasTextOrAmount),
			),
		),
	)
}

func attrPropertyIn(codes ...cbc.Code) func(any) bool {
	return func(val any) bool {
		attr, ok := val.(*org.Attribute)
		return ok && attr != nil && attr.Ext.Get(ExtKeyPropertySituation).In(codes...)
	}
}

func attrHasTextOrAmount(val any) bool {
	attr, ok := val.(*org.Attribute)
	return ok && attr != nil && (attr.Text != "" || attr.Amount != nil)
}
