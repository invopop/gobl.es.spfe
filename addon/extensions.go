package addon

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/tax"
)

// Extension keys for the Spanish SPFE addon.
const (
	ExtKeyCorrectionType    cbc.Key = "es-spfe-correction-type"
	ExtKeyCorrectionMode    cbc.Key = "es-spfe-correction-mode"
	ExtKeyRegime            cbc.Key = "es-spfe-regime"
	ExtKeyRegimeAdditional  cbc.Key = "es-spfe-regime-additional"
	ExtKeyWithholding       cbc.Key = "es-spfe-withholding"
	ExtKeyPropertySituation cbc.Key = "es-spfe-property-situation"
	ExtKeyChargeTax         cbc.Key = "es-spfe-charge-tax"
)

// Corrective invoice type codes (Annex I, list L2.A).
const (
	CorrectionTypeR1 cbc.Code = "R1"
	CorrectionTypeR2 cbc.Code = "R2"
	CorrectionTypeR3 cbc.Code = "R3"
	CorrectionTypeR4 cbc.Code = "R4"
)

// Corrective invoice mode codes (Annex I, list L2.B).
const (
	CorrectionModeDifferences  cbc.Code = "I"
	CorrectionModeSubstitution cbc.Code = "S"
)

// Regime key codes for VAT, IGIC and IPSI (Annex I, lists L3A, L3B, L3C).
const (
	RegimeGeneral                cbc.Code = "01"
	RegimeExport                 cbc.Code = "02"
	RegimeUsedGoods              cbc.Code = "03"
	RegimeInvestmentGold         cbc.Code = "04"
	RegimeTravelAgencies         cbc.Code = "05"
	RegimeEntityGroup            cbc.Code = "06"
	RegimeCashBasis              cbc.Code = "07"
	RegimeOtherIndirectTax       cbc.Code = "08"
	RegimeTravelAgencyIntermed   cbc.Code = "09"
	RegimeBusinessPremisesRental cbc.Code = "11"
	RegimePendingPublicWorks     cbc.Code = "14"
	RegimePendingSuccessive      cbc.Code = "15"
	RegimeRetailTrader           cbc.Code = "17"
	RegimeSmallBusiness          cbc.Code = "18"
	RegimeExemptDomestic         cbc.Code = "19"
	RegimeSimplified             cbc.Code = "20"
)

// Withholding type codes (Annex I, list L5).
const (
	WithholdingPro            cbc.Code = "01"
	WithholdingAgriculture    cbc.Code = "02"
	WithholdingForestry       cbc.Code = "03"
	WithholdingBusiness95     cbc.Code = "04"
	WithholdingPublicForests  cbc.Code = "05"
	WithholdingUrbanLeaseIRPF cbc.Code = "06"
	WithholdingIPTechnical    cbc.Code = "07"
	WithholdingDirectorRIS    cbc.Code = "08"
	WithholdingImageRightsRIS cbc.Code = "09"
	WithholdingUrbanLeaseRIS  cbc.Code = "10"
	WithholdingOther          cbc.Code = "11"
)

// Property situation codes (Annex I, list L6).
const (
	PropertySpain         cbc.Code = "01"
	PropertyBasqueNavarre cbc.Code = "02"
	PropertyNoReference   cbc.Code = "03"
	PropertyAbroad        cbc.Code = "04"
)

// Charge tax or levy type codes (Annex I, list L9).
const (
	ChargeTaxHydrocarbons         cbc.Code = "IEH"
	ChargeTaxBeer                 cbc.Code = "IECE"
	ChargeTaxIntermediateProducts cbc.Code = "IEPI"
	ChargeTaxAlcohol              cbc.Code = "IEA"
	ChargeTaxTobacco              cbc.Code = "IET"
	ChargeTaxECigarette           cbc.Code = "IELC"
	ChargeTaxElectricity          cbc.Code = "IEE"
	ChargeTaxCoal                 cbc.Code = "IEC"
	ChargeTaxPlastic              cbc.Code = "IEP"
	ChargeTaxWaste                cbc.Code = "IEDE"
	ChargeTaxOtherTaxesFees       cbc.Code = "IMPTAS"
	ChargeTaxResto                cbc.Code = "RESTO"
)

var sourceAnnexI = []*cbc.Source{
	{
		Title: i18n.String{
			i18n.EN: "Orden HAC/1028/2026, Annex I",
			i18n.ES: "Orden HAC/1028/2026, Anexo I",
		},
		URL: "https://www.boe.es/buscar/doc.php?id=BOE-A-2026-20587",
	},
}

// regimeCodes has the regime keys of lists L3A, L3B and L3C.
var regimeCodes = []*cbc.Definition{
	{
		Code: RegimeGeneral,
		Name: i18n.String{
			i18n.EN: "Operation under general regime and not included in other keys",
			i18n.ES: "Operación en régimen general y no incluidas en otras claves",
		},
	},
	{
		Code: RegimeExport,
		Name: i18n.String{
			i18n.EN: "Export",
			i18n.ES: "Exportación",
		},
	},
	{
		Code: RegimeUsedGoods,
		Name: i18n.String{
			i18n.EN: "Operations under the special regime for used goods, works of art, antiques and collectibles",
			i18n.ES: "Operaciones a las que se aplique el régimen especial de bienes usados, objetos de arte, antigüedades y objetos de colección",
		},
	},
	{
		Code: RegimeInvestmentGold,
		Name: i18n.String{
			i18n.EN: "Special regime for investment gold",
			i18n.ES: "Régimen especial del oro de inversión",
		},
	},
	{
		Code: RegimeTravelAgencies,
		Name: i18n.String{
			i18n.EN: "Special regime for travel agencies",
			i18n.ES: "Régimen especial de las agencias de viajes",
		},
	},
	{
		Code: RegimeEntityGroup,
		Name: i18n.String{
			i18n.EN: "Special group of entities regime (Advanced Level)",
			i18n.ES: "Régimen especial grupo de entidades (Nivel Avanzado)",
		},
		Desc: i18n.String{
			i18n.EN: "L3A (VAT): Special VAT group of entities regime (Advanced Level). L3B (IGIC): Special IGIC group of entities regime (Advanced Level).",
			i18n.ES: "L3A (IVA): Régimen especial grupo de entidades en IVA (Nivel Avanzado). L3B (IGIC): Régimen especial grupo de entidades en IGIC (Nivel Avanzado).",
		},
	},
	{
		Code: RegimeCashBasis,
		Name: i18n.String{
			i18n.EN: "Special cash accounting regime",
			i18n.ES: "Régimen especial del criterio de caja",
		},
	},
	{
		Code: RegimeOtherIndirectTax,
		Name: i18n.String{
			i18n.EN: "Operations subject to another Spanish indirect tax (IPSI, IGIC or VAT)",
			i18n.ES: "Operaciones sujetas a IPSI, IGIC o IVA",
		},
		Desc: i18n.String{
			i18n.EN: "L3A (VAT): Operations subject to IPSI / IGIC. L3B (IGIC): Operations subject to IPSI / VAT. L3C (IPSI): Operations subject to IGIC / VAT.",
			i18n.ES: "L3A (IVA): Operaciones sujetas al IPSI / IGIC (Impuesto sobre la Producción, los Servicios y la Importación / Impuesto General Indirecto Canario). L3B (IGIC): Operaciones sujetas al IPSI / IVA (Impuesto sobre la Producción, los Servicios y la Importación / Impuesto sobre el Valor Añadido). L3C (IPSI): Operaciones sujetas al IGIC / IVA (Impuesto General Indirecto Canario / Impuesto sobre el Valor Añadido).",
		},
	},
	{
		Code: RegimeTravelAgencyIntermed,
		Name: i18n.String{
			i18n.EN: "Invoicing of travel agency services acting as intermediaries in the name and on behalf of third parties (D.A.4.ª RD1619/2012)",
			i18n.ES: "Facturación de las prestaciones de servicios de agencias de viaje que actúan como mediadoras en nombre y por cuenta ajena (D.A.4.ª RD1619/2012)",
		},
	},
	{
		Code: RegimeBusinessPremisesRental,
		Name: i18n.String{
			i18n.EN: "Business premises leasing operations",
			i18n.ES: "Operaciones de arrendamiento de local de negocio",
		},
	},
	{
		Code: RegimePendingPublicWorks,
		Name: i18n.String{
			i18n.EN: "Invoice with tax pending accrual in construction work certifications addressed to a Public Administration",
			i18n.ES: "Factura con impuesto pendiente de devengo en certificaciones de obra cuyo destinatario sea una Administración Pública",
		},
		Desc: i18n.String{
			i18n.EN: "L3A (VAT): Invoice with VAT pending accrual in construction work certifications addressed to a Public Administration. L3B (IGIC): Invoice with IGIC pending accrual in construction work certifications addressed to a Public Administration.",
			i18n.ES: "L3A (IVA): Factura con IVA pendiente de devengo en certificaciones de obra cuyo destinatario sea una Administración Pública. L3B (IGIC): Factura con IGIC pendiente de devengo en certificaciones de obra cuyo destinatario sea una Administración Pública.",
		},
	},
	{
		Code: RegimePendingSuccessive,
		Name: i18n.String{
			i18n.EN: "Invoice with tax pending accrual in successive-tract operations",
			i18n.ES: "Factura con impuesto pendiente de devengo en operaciones de tracto sucesivo",
		},
		Desc: i18n.String{
			i18n.EN: "L3A (VAT): Invoice with VAT pending accrual in successive-tract operations. L3B (IGIC): Invoice with IGIC pending accrual in successive-tract operations.",
			i18n.ES: "L3A (IVA): Factura con IVA pendiente de devengo en operaciones de tracto sucesivo. L3B (IGIC): Factura con IGIC pendiente de devengo en operaciones de tracto sucesivo.",
		},
	},
	{
		Code: RegimeRetailTrader,
		Name: i18n.String{
			i18n.EN: "Special retail trader regime",
			i18n.ES: "Régimen especial de comerciante minorista",
		},
	},
	{
		Code: RegimeSmallBusiness,
		Name: i18n.String{
			i18n.EN: "Special small business or professional regime",
			i18n.ES: "Régimen especial del pequeño empresario o profesional",
		},
	},
	{
		Code: RegimeExemptDomestic,
		Name: i18n.String{
			i18n.EN: "Exempt domestic operations",
			i18n.ES: "Operaciones interiores exentas",
		},
		Desc: i18n.String{
			i18n.EN: "L3B (IGIC): Exempt domestic operations under Article 25 of Law 19/1994. L3C (IPSI): Exempt domestic operations.",
			i18n.ES: "L3B (IGIC): Operaciones interiores exentas por aplicación artículo 25 Ley 19/1994. L3C (IPSI): Operaciones interiores exentas.",
		},
	},
	{
		Code: RegimeSimplified,
		Name: i18n.String{
			i18n.EN: "Simplified regime",
			i18n.ES: "Régimen simplificado",
		},
	},
}

var extensions = []*cbc.Definition{
	{
		Key: ExtKeyCorrectionType,
		Name: i18n.String{
			i18n.EN: "SPFE: Correction Type",
			i18n.ES: "SPFE: Tipo de Factura Rectificativa",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{bill.ShortSchemaTax},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Corrective invoice type code (Annex I, list L2.A). Required for
				corrective invoices, credit notes and debit notes; defaults to ~R1~.
			`),
			i18n.ES: here.Doc(`
				Código de tipo de factura rectificativa (Anexo I, lista L2.A).
				Obligatorio en facturas rectificativas, notas de crédito y notas
				de débito; por defecto toma el valor ~R1~.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: CorrectionTypeR1,
				Name: i18n.String{
					i18n.EN: "Corrective Invoice (Error grounded in law and Article 80 One, Two and Six LIVA)",
					i18n.ES: "Factura Rectificativa (Error fundado en derecho y artículo 80 Uno Dos y Seis LIVA)",
				},
			},
			{
				Code: CorrectionTypeR2,
				Name: i18n.String{
					i18n.EN: "Corrective Invoice (Article 80.3)",
					i18n.ES: "Factura Rectificativa (artículo 80.3)",
				},
			},
			{
				Code: CorrectionTypeR3,
				Name: i18n.String{
					i18n.EN: "Corrective Invoice (Article 80.4)",
					i18n.ES: "Factura Rectificativa (artículo 80.4)",
				},
			},
			{
				Code: CorrectionTypeR4,
				Name: i18n.String{
					i18n.EN: "Corrective Invoice (Other)",
					i18n.ES: "Factura Rectificativa (Resto)",
				},
			},
		},
	},
	{
		Key: ExtKeyCorrectionMode,
		Name: i18n.String{
			i18n.EN: "SPFE: Correction Mode",
			i18n.ES: "SPFE: Modalidad de Factura Rectificativa",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{bill.ShortSchemaTax},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Corrective invoice mode code (Annex I, list L2.B). Required for
				corrective invoices (~S~), credit notes (~I~) and debit notes (~I~).
			`),
			i18n.ES: here.Doc(`
				Código de modalidad de factura rectificativa (Anexo I, lista L2.B).
				Obligatorio en facturas rectificativas (~S~), notas de crédito (~I~)
				y notas de débito (~I~).
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: CorrectionModeDifferences,
				Name: i18n.String{
					i18n.EN: "Corrective by differences",
					i18n.ES: "Rectificativa por diferencias",
				},
			},
			{
				Code: CorrectionModeSubstitution,
				Name: i18n.String{
					i18n.EN: "Corrective by substitution",
					i18n.ES: "Rectificativa por sustitución",
				},
			},
		},
	},
	{
		Key: ExtKeyRegime,
		Name: i18n.String{
			i18n.EN: "SPFE: Tax Regime",
			i18n.ES: "SPFE: Clave de Régimen",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{tax.ShortSchemaCombo},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Tax regime key for VAT (Annex I, list L3A), IGIC (list L3B) and
				IPSI (list L3C) operations. Defaults to ~01~ for VAT, IGIC and
				IPSI combos, ~02~ for VAT and IGIC exports, and ~19~ for exempt
				IPSI combos.
			`),
			i18n.ES: here.Doc(`
				Clave de régimen para operaciones sujetas a IVA (Anexo I, lista L3A),
				IGIC (lista L3B) e IPSI (lista L3C). Por defecto toma el valor ~01~
				para IVA, IGIC e IPSI, ~02~ para exportaciones de IVA e IGIC, y
				~19~ para operaciones exentas de IPSI.
			`),
		},
		Values: regimeCodes,
	},
	{
		Key: ExtKeyRegimeAdditional,
		Name: i18n.String{
			i18n.EN: "SPFE: Additional Tax Regime",
			i18n.ES: "SPFE: Clave de Régimen Adicional",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{tax.ShortSchemaCombo},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Second tax regime key of a line, when two apply, such as cash basis
				(~07~) and rental of business premises (~11~). The lowest one is
				always kept in ~es-spfe-regime~.

				| ~es-spfe-regime~ | VAT and IGIC       | IPSI |
				| ---------------- | ------------------ | ---- |
				| ~03~             | ~07~               |      |
				| ~05~             | ~07~, ~09~         |      |
				| ~06~             | ~11~, ~14~, ~15~   |      |
				| ~07~             | ~11~               |      |
				| ~08~             | ~11~               | ~11~ |
				| ~11~             | ~15~               | ~20~ |
			`),
			i18n.ES: here.Doc(`
				Segunda clave de régimen de una línea, cuando se aplican dos, como el
				criterio de caja (~07~) y el arrendamiento de local de negocio (~11~).
				La menor queda siempre en ~es-spfe-regime~.

				| ~es-spfe-regime~ | IVA e IGIC         | IPSI |
				| ---------------- | ------------------ | ---- |
				| ~03~             | ~07~               |      |
				| ~05~             | ~07~, ~09~         |      |
				| ~06~             | ~11~, ~14~, ~15~   |      |
				| ~07~             | ~11~               |      |
				| ~08~             | ~11~               | ~11~ |
				| ~11~             | ~15~               | ~20~ |
			`),
		},
		Values: regimeCodes,
	},
	{
		Key: ExtKeyWithholding,
		Name: i18n.String{
			i18n.EN: "SPFE: Withholding Type",
			i18n.ES: "SPFE: Tipo de Retención",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{tax.ShortSchemaCombo},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Withholding concept code for retained tax combos (Annex I, list L5).
				Required on every IRPF and IRNR combo; defaults to ~01~ for ~pro~ and
				~pro-start~ rates.
			`),
			i18n.ES: here.Doc(`
				Código de concepto de retención en combinaciones de impuestos
				retenidos (Anexo I, lista L5). Obligatorio en cada retención IRPF o IRNR;
				por defecto toma el valor ~01~ para ~pro~ y ~pro-start~.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: WithholdingPro,
				Name: i18n.String{
					i18n.EN: "Income from professional activities",
					i18n.ES: "Rendimiento de actividades profesionales",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.1.c) first clause RIRPF",
					i18n.ES: "Artículo 75.1.c) Inciso primero RIRPF",
				},
			},
			{
				Code: WithholdingAgriculture,
				Name: i18n.String{
					i18n.EN: "Income from agricultural and livestock activities",
					i18n.ES: "Rendimiento de actividades agrícolas y ganaderas",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.1.c) second clause RIRPF",
					i18n.ES: "Artículo 75.1.c) Inciso segundo RIRPF",
				},
			},
			{
				Code: WithholdingForestry,
				Name: i18n.String{
					i18n.EN: "Income from forestry activities",
					i18n.ES: "Rendimiento de actividades forestales",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.1.c) third clause RIRPF",
					i18n.ES: "Artículo 75.1.c) Inciso tercero RIRPF",
				},
			},
			{
				Code: WithholdingBusiness95,
				Name: i18n.String{
					i18n.EN: "Income from business activities under Article 95.6.2 RIRPF",
					i18n.ES: "Rendimientos de actividades empresariales del artículo 95.6.2.º RIRPF",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.1.c) fourth clause RIRPF",
					i18n.ES: "Artículo 75.1.c) Inciso cuarto RIRPF",
				},
			},
			{
				Code: WithholdingPublicForests,
				Name: i18n.String{
					i18n.EN: "Capital gains from forestry exploitation by residents in public woodlands",
					i18n.ES: "Ganancias patrimoniales de los aprovechamientos forestales de los vecinos en montes públicos",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.1.d) second clause RIRPF",
					i18n.ES: "Artículo 75.1. d) Inciso segundo RIRPF",
				},
			},
			{
				Code: WithholdingUrbanLeaseIRPF,
				Name: i18n.String{
					i18n.EN: "Income from leasing or subleasing of urban premises",
					i18n.ES: "Rendimientos de arrendamientos o subarrendamientos de locales urbanos",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.2.a) RIRPF",
					i18n.ES: "Artículo 75.2.a) RIRPF",
				},
			},
			{
				Code: WithholdingIPTechnical,
				Name: i18n.String{
					i18n.EN: "Income from intellectual or industrial property, technical assistance, leasing of movable property, businesses or mines, and image rights",
					i18n.ES: "Rendimientos procedentes de la propiedad intelectual, industrial, de la prestación de asistencia técnica, del arrendamiento de bienes muebles, negocios o minas, del subarrendamiento sobre los bienes anteriores y los procedentes de la cesión del derecho a la explotación del derecho de imagen",
				},
				Desc: i18n.String{
					i18n.EN: "Article 75.2.b) RIRPF",
					i18n.ES: "Artículo 75.2.b) RIRPF",
				},
			},
			{
				Code: WithholdingDirectorRIS,
				Name: i18n.String{
					i18n.EN: "Remuneration obtained as a director or board member of other companies",
					i18n.ES: "Las contraprestaciones obtenidas como consecuencia de la atribución de cargos de administrador o consejero en otras sociedades",
				},
				Desc: i18n.String{
					i18n.EN: "Article 60.1.c) RIS",
					i18n.ES: "Artículo 60.1.c) RIS",
				},
			},
			{
				Code: WithholdingImageRightsRIS,
				Name: i18n.String{
					i18n.EN: "Income from the assignment of image rights or authorisation for their use, even when constituting business income",
					i18n.ES: "Las rentas procedentes de la cesión del derecho a la explotación de la imagen o del consentimiento o autorización para su utilización, aun cuando constituyan ingresos derivados de explotaciones económicas",
				},
				Desc: i18n.String{
					i18n.EN: "Article 60.1.d) RIS",
					i18n.ES: "Artículo 60.1.d) RIS",
				},
			},
			{
				Code: WithholdingUrbanLeaseRIS,
				Name: i18n.String{
					i18n.EN: "Income from leasing or subleasing of urban real estate, even when constituting business income",
					i18n.ES: "Las rentas procedentes del arrendamiento o subarrendamiento de inmuebles urbanos, aun cuando constituyan ingresos derivados de explotaciones económicas",
				},
				Desc: i18n.String{
					i18n.EN: "Article 60.1.e) RIS",
					i18n.ES: "Artículo 60.1.e) RIS",
				},
			},
			{
				Code: WithholdingOther,
				Name: i18n.String{
					i18n.EN: "Other",
					i18n.ES: "Otros",
				},
			},
		},
	},
	{
		Key: ExtKeyPropertySituation,
		Name: i18n.String{
			i18n.EN: "SPFE: Property Situation",
			i18n.ES: "SPFE: Situación del Inmueble",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{org.ShortSchemaAttribute},
			Paths:   []string{"$.lines[*].item.attributes[*]"},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Property situation code for the cadastral reference of a leased
				property (Annex I, list L6), carried on an item attribute whose
				~text~ holds the cadastral reference (or ~-~ for situations ~03~
				and ~04~).
			`),
			i18n.ES: here.Doc(`
				Código de situación del inmueble para la referencia catastral de un
				inmueble arrendado (Anexo I, lista L6), informado en un atributo del
				artículo cuyo campo ~text~ contiene la referencia catastral (o ~-~
				para las situaciones ~03~ y ~04~).
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: PropertySpain,
				Name: i18n.String{
					i18n.EN: "Property with cadastral reference located anywhere in Spain, except the Basque Country and Navarre",
					i18n.ES: "Inmueble con referencia catastral situado en cualquier punto del territorio español, excepto País Vasco y Navarra",
				},
			},
			{
				Code: PropertyBasqueNavarre,
				Name: i18n.String{
					i18n.EN: "Property located in the Autonomous Community of the Basque Country or the Foral Community of Navarre",
					i18n.ES: "Inmueble situado en la Comunidad Autónoma del País Vasco o en la Comunidad Foral de Navarra",
				},
			},
			{
				Code: PropertyNoReference,
				Name: i18n.String{
					i18n.EN: "Property in any of the above situations but without a cadastral reference",
					i18n.ES: "Inmueble en cualquiera de las situaciones anteriores pero sin referencia catastral",
				},
			},
			{
				Code: PropertyAbroad,
				Name: i18n.String{
					i18n.EN: "Property located abroad",
					i18n.ES: "Inmueble situado en el extranjero",
				},
			},
		},
	},
	{
		Key: ExtKeyChargeTax,
		Name: i18n.String{
			i18n.EN: "SPFE: Charge Tax Type",
			i18n.ES: "SPFE: Tipo de Impuesto o Tasa del Cargo",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{bill.ShortSchemaLineCharge, bill.ShortSchemaCharge},
		},
		Sources: sourceAnnexI,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Tax or levy type code included as a charge (Annex I, list L9).
				Required on every line charge, where it defaults to ~RESTO~.
				Optional on a document charge, with no default: a document charge
				that carries it is a tax other than VAT (BG-ES-2), and one without
				it is a plain charge.
			`),
			i18n.ES: here.Doc(`
				Código del tipo de impuesto o tasa incluido como cargo (Anexo I,
				lista L9). Obligatorio en cada cargo de línea, donde por defecto
				toma el valor ~RESTO~. Opcional en un cargo a nivel de documento,
				sin valor por defecto: un cargo de documento que lo lleva es un
				impuesto distinto del IVA (BG-ES-2), y uno sin él es un cargo
				sin más.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: ChargeTaxHydrocarbons,
				Name: i18n.String{
					i18n.EN: "Excise duty on hydrocarbons",
					i18n.ES: "Impuesto especial sobre los hidrocarburos",
				},
			},
			{
				Code: ChargeTaxBeer,
				Name: i18n.String{
					i18n.EN: "Excise duty on beer",
					i18n.ES: "Impuesto especial sobre la cerveza",
				},
			},
			{
				Code: ChargeTaxIntermediateProducts,
				Name: i18n.String{
					i18n.EN: "Excise duty on intermediate products",
					i18n.ES: "Impuesto especial sobre productos intermedios",
				},
			},
			{
				Code: ChargeTaxAlcohol,
				Name: i18n.String{
					i18n.EN: "Excise duty on alcohol and derived beverages",
					i18n.ES: "Impuesto especial sobre el alcohol y bebidas derivadas",
				},
			},
			{
				Code: ChargeTaxTobacco,
				Name: i18n.String{
					i18n.EN: "Excise duty on tobacco products",
					i18n.ES: "Impuesto especial sobre las labores del tabaco",
				},
			},
			{
				Code: ChargeTaxECigarette,
				Name: i18n.String{
					i18n.EN: "Tax on liquids for electronic cigarettes and other tobacco-related products",
					i18n.ES: "Impuesto sobre los líquidos para cigarrillos electrónicos y otros productos relacionados con el tabaco",
				},
			},
			{
				Code: ChargeTaxElectricity,
				Name: i18n.String{
					i18n.EN: "Excise duty on electricity",
					i18n.ES: "Impuesto especial sobre la electricidad",
				},
			},
			{
				Code: ChargeTaxCoal,
				Name: i18n.String{
					i18n.EN: "Excise duty on coal",
					i18n.ES: "Impuesto especial sobre el carbón",
				},
			},
			{
				Code: ChargeTaxPlastic,
				Name: i18n.String{
					i18n.EN: "Special tax on non-reusable plastic packaging (article 82.9.a) of Law 7/2022, of 8 April)",
					i18n.ES: "Impuesto especial sobre los envases de plástico no reutilizables (artículo 82.9.a) Ley 7/2022, de 8 de abril)",
				},
			},
			{
				Code: ChargeTaxWaste,
				Name: i18n.String{
					i18n.EN: "Tax on waste landfilling, incineration and co-incineration",
					i18n.ES: "Impuesto sobre el depósito de residuos en vertederos, la incineración y la coincineración de residuos",
				},
			},
			{
				Code: ChargeTaxOtherTaxesFees,
				Name: i18n.String{
					i18n.EN: "Other taxes and fees",
					i18n.ES: "Otros impuestos y tasas",
				},
				Desc: i18n.String{
					i18n.EN: "A tax or fee that is part of the invoice total (BG-ES-2).",
					i18n.ES: "Un impuesto o tasa que forma parte del total de la factura (BG-ES-2).",
				},
			},
			{
				Code: ChargeTaxResto,
				Name: i18n.String{
					i18n.EN: "Other charges at line or document level",
					i18n.ES: "Otros cargos a nivel de línea o documento",
				},
			},
		},
	},
}
