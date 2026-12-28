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
	ExtKeyCorrectionType  cbc.Key = "es-spfe-correction-type"
	ExtKeyCorrectionMode  cbc.Key = "es-spfe-correction-mode"
	ExtKeyRegime          cbc.Key = "es-spfe-regime"
	ExtKeyWithholding     cbc.Key = "es-spfe-withholding"
	ExtKeyProperty        cbc.Key = "es-spfe-property"
	ExtKeyTaxType         cbc.Key = "es-spfe-tax-type"
	ExtKeyStatus          cbc.Key = "es-spfe-status"
	ExtKeyStatusIndicator cbc.Key = "es-spfe-status-indicator"
	ExtKeyStatusRejection cbc.Key = "es-spfe-status-rejection"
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
	TaxTypeHydrocarbons         cbc.Code = "IEH"
	TaxTypeBeer                 cbc.Code = "IECE"
	TaxTypeIntermediateProducts cbc.Code = "IEPI"
	TaxTypeAlcohol              cbc.Code = "IEA"
	TaxTypeTobacco              cbc.Code = "IET"
	TaxTypeECigarette           cbc.Code = "IELC"
	TaxTypeElectricity          cbc.Code = "IEE"
	TaxTypeCoal                 cbc.Code = "IEC"
	TaxTypePlastic              cbc.Code = "IEP"
	TaxTypeWaste                cbc.Code = "IEDE"
	TaxTypeOtherTaxesFees       cbc.Code = "IMPTAS"
	TaxTypeResto                cbc.Code = "RESTO"
)

// Status message codes (Annex II).
const (
	StatusPayment          cbc.Code = "PAYMENT"
	StatusRejection        cbc.Code = "REJECTION"
	StatusSettlement       cbc.Code = "SETTLEMENT"
	StatusDefault          cbc.Code = "DEFAULT"
	StatusCancelPayment    cbc.Code = "CANCELPAYMENT"
	StatusCancelRejection  cbc.Code = "CANCELREJECTION"
	StatusCancelSettlement cbc.Code = "CANCELSETTLEMENT"
	StatusCancelDefault    cbc.Code = "CANCELDEFAULT"
)

// statusCodesResponse lists the status message codes of the recipient.
var statusCodesResponse = []cbc.Code{
	StatusPayment,
	StatusRejection,
	StatusCancelPayment,
	StatusCancelRejection,
}

// statusCodesUpdate lists the status message codes of the issuer.
var statusCodesUpdate = []cbc.Code{
	StatusSettlement,
	StatusDefault,
	StatusCancelSettlement,
	StatusCancelDefault,
}

// statusCodesCancel lists the status message codes that cancel another one.
var statusCodesCancel = []cbc.Code{
	StatusCancelPayment,
	StatusCancelRejection,
	StatusCancelSettlement,
	StatusCancelDefault,
}

// Status indicator codes of a payment or collection (Annex II).
const (
	StatusIndicatorCorrected cbc.Code = "CorrectedInvoice"
	StatusIndicatorNegative  cbc.Code = "NegativeAmountInvoice"
	StatusIndicatorFinancing cbc.Code = "FinancingArrangement"
)

// Rejection type codes (Annex II, list L1).
const (
	StatusRejectionCommercial cbc.Code = "01"
	StatusRejectionPrivateUse cbc.Code = "02"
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

var sourceAnnexII = []*cbc.Source{
	{
		Title: i18n.String{
			i18n.EN: "Orden HAC/1028/2026, Annex II",
			i18n.ES: "Orden HAC/1028/2026, Anexo II",
		},
		URL: "https://www.boe.es/buscar/doc.php?id=BOE-A-2026-20587",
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
		Values: []*cbc.Definition{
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
		},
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
		Key: ExtKeyProperty,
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
		Key: ExtKeyTaxType,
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
				Code: TaxTypeHydrocarbons,
				Name: i18n.String{
					i18n.EN: "Excise duty on hydrocarbons",
					i18n.ES: "Impuesto especial sobre los hidrocarburos",
				},
			},
			{
				Code: TaxTypeBeer,
				Name: i18n.String{
					i18n.EN: "Excise duty on beer",
					i18n.ES: "Impuesto especial sobre la cerveza",
				},
			},
			{
				Code: TaxTypeIntermediateProducts,
				Name: i18n.String{
					i18n.EN: "Excise duty on intermediate products",
					i18n.ES: "Impuesto especial sobre productos intermedios",
				},
			},
			{
				Code: TaxTypeAlcohol,
				Name: i18n.String{
					i18n.EN: "Excise duty on alcohol and derived beverages",
					i18n.ES: "Impuesto especial sobre el alcohol y bebidas derivadas",
				},
			},
			{
				Code: TaxTypeTobacco,
				Name: i18n.String{
					i18n.EN: "Excise duty on tobacco products",
					i18n.ES: "Impuesto especial sobre las labores del tabaco",
				},
			},
			{
				Code: TaxTypeECigarette,
				Name: i18n.String{
					i18n.EN: "Tax on liquids for electronic cigarettes and other tobacco-related products",
					i18n.ES: "Impuesto sobre los líquidos para cigarrillos electrónicos y otros productos relacionados con el tabaco",
				},
			},
			{
				Code: TaxTypeElectricity,
				Name: i18n.String{
					i18n.EN: "Excise duty on electricity",
					i18n.ES: "Impuesto especial sobre la electricidad",
				},
			},
			{
				Code: TaxTypeCoal,
				Name: i18n.String{
					i18n.EN: "Excise duty on coal",
					i18n.ES: "Impuesto especial sobre el carbón",
				},
			},
			{
				Code: TaxTypePlastic,
				Name: i18n.String{
					i18n.EN: "Special tax on non-reusable plastic packaging (article 82.9.a) of Law 7/2022, of 8 April)",
					i18n.ES: "Impuesto especial sobre los envases de plástico no reutilizables (artículo 82.9.a) Ley 7/2022, de 8 de abril)",
				},
			},
			{
				Code: TaxTypeWaste,
				Name: i18n.String{
					i18n.EN: "Tax on waste landfilling, incineration and co-incineration",
					i18n.ES: "Impuesto sobre el depósito de residuos en vertederos, la incineración y la coincineración de residuos",
				},
			},
			{
				Code: TaxTypeOtherTaxesFees,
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
				Code: TaxTypeResto,
				Name: i18n.String{
					i18n.EN: "Other charges at line or document level",
					i18n.ES: "Otros cargos a nivel de línea o documento",
				},
			},
		},
	},
	{
		Key: ExtKeyStatus,
		Name: i18n.String{
			i18n.EN: "SPFE: Status",
			i18n.ES: "SPFE: Estado",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{bill.ShortSchemaStatusLine},
		},
		Sources: sourceAnnexII,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Status message code (Annex II). Required on every status line, with no
				default. The status type and the line key are always set from it.
			`),
			i18n.ES: here.Doc(`
				Código de mensaje de estado (Anexo II). Obligatorio en cada línea de
				estado, sin valor por defecto. El tipo de estado y la clave de la línea
				se asignan siempre a partir de él.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: StatusPayment,
				Name: i18n.String{
					i18n.EN: "Payment",
					i18n.ES: "Pago",
				},
				Desc: i18n.String{
					i18n.EN: "The recipient paid the whole invoice.",
					i18n.ES: "El destinatario ha pagado la factura completa.",
				},
			},
			{
				Code: StatusRejection,
				Name: i18n.String{
					i18n.EN: "Rejection",
					i18n.ES: "Rechazo",
				},
				Desc: i18n.String{
					i18n.EN: "The recipient rejects the invoice.",
					i18n.ES: "El destinatario rechaza la factura.",
				},
			},
			{
				Code: StatusSettlement,
				Name: i18n.String{
					i18n.EN: "Collection",
					i18n.ES: "Cobro",
				},
				Desc: i18n.String{
					i18n.EN: "The issuer collected the whole invoice.",
					i18n.ES: "El emisor ha cobrado la factura completa.",
				},
			},
			{
				Code: StatusDefault,
				Name: i18n.String{
					i18n.EN: "Non-payment",
					i18n.ES: "Impago",
				},
				Desc: i18n.String{
					i18n.EN: "The issuer reports that the invoice was not paid.",
					i18n.ES: "El emisor comunica que la factura no se ha pagado.",
				},
			},
			{
				Code: StatusCancelPayment,
				Name: i18n.String{
					i18n.EN: "Payment cancellation",
					i18n.ES: "Anulación del pago",
				},
				Desc: i18n.String{
					i18n.EN: "Cancels a payment that the recipient reported before.",
					i18n.ES: "Anula un pago que el destinatario comunicó antes.",
				},
			},
			{
				Code: StatusCancelRejection,
				Name: i18n.String{
					i18n.EN: "Rejection cancellation",
					i18n.ES: "Anulación del rechazo",
				},
				Desc: i18n.String{
					i18n.EN: "Cancels a rejection that the recipient reported before.",
					i18n.ES: "Anula un rechazo que el destinatario comunicó antes.",
				},
			},
			{
				Code: StatusCancelSettlement,
				Name: i18n.String{
					i18n.EN: "Collection cancellation",
					i18n.ES: "Anulación del cobro",
				},
				Desc: i18n.String{
					i18n.EN: "Cancels a collection that the issuer reported before.",
					i18n.ES: "Anula un cobro que el emisor comunicó antes.",
				},
			},
			{
				Code: StatusCancelDefault,
				Name: i18n.String{
					i18n.EN: "Non-payment cancellation",
					i18n.ES: "Anulación del impago",
				},
				Desc: i18n.String{
					i18n.EN: "Cancels a non-payment that the issuer reported before.",
					i18n.ES: "Anula un impago que el emisor comunicó antes.",
				},
			},
		},
	},
	{
		Key: ExtKeyStatusIndicator,
		Name: i18n.String{
			i18n.EN: "SPFE: Status Indicator",
			i18n.ES: "SPFE: Indicador del Estado",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{bill.ShortSchemaStatusLine},
		},
		Sources: sourceAnnexII,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Indicator code of a payment (~CorrectedInvoice~ or
				~NegativeAmountInvoice~) or of a collection (~FinancingArrangement~)
				(Annex II). It has no default.
			`),
			i18n.ES: here.Doc(`
				Código de indicador de un pago (~CorrectedInvoice~ o
				~NegativeAmountInvoice~) o de un cobro (~FinancingArrangement~)
				(Anexo II). No tiene valor por defecto.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: StatusIndicatorCorrected,
				Name: i18n.String{
					i18n.EN: "Corrected invoice",
					i18n.ES: "Factura rectificada",
				},
				Desc: i18n.String{
					i18n.EN: "The invoice was corrected before its payment is reported. Not for an invoice with type 384 or 471 (BR-PAGO-5).",
					i18n.ES: "La factura ha sido rectificada antes de informar de su pago. No se admite en una factura de tipo 384 o 471 (BR-PAGO-5).",
				},
			},
			{
				Code: StatusIndicatorNegative,
				Name: i18n.String{
					i18n.EN: "Corrective invoice",
					i18n.ES: "Factura rectificativa",
				},
				Desc: i18n.String{
					i18n.EN: "Corrective invoice that has no payment of its own. Only for an invoice with type 384 or 471 (BR-PAGO-6).",
					i18n.ES: "Factura rectificativa sin pago asociado. Solo se admite en una factura de tipo 384 o 471 (BR-PAGO-6).",
				},
			},
			{
				Code: StatusIndicatorFinancing,
				Name: i18n.String{
					i18n.EN: "Financing arrangement",
					i18n.ES: "Mecanismo de financiación",
				},
				Desc: i18n.String{
					i18n.EN: "The collection was made through a financing arrangement of the issuer.",
					i18n.ES: "El cobro se ha producido a través de un mecanismo de financiación concertado por el emisor.",
				},
			},
		},
	},
	{
		Key: ExtKeyStatusRejection,
		Name: i18n.String{
			i18n.EN: "SPFE: Rejection Type",
			i18n.ES: "SPFE: Tipo de Rechazo",
		},
		Usage: &cbc.Usage{
			Keys:    []cbc.Key{V1},
			Schemas: []string{bill.ShortSchemaStatusLine},
		},
		Sources: sourceAnnexII,
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Rejection type code (Annex II, list L1). Required on every ~rejected~
				status line, with no default.
			`),
			i18n.ES: here.Doc(`
				Código de tipo de rechazo (Anexo II, lista L1). Obligatorio en cada línea
				de estado ~rejected~, sin valor por defecto.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: StatusRejectionCommercial,
				Name: i18n.String{
					i18n.EN: "Commercial rejection",
					i18n.ES: "Rechazo comercial",
				},
			},
			{
				Code: StatusRejectionPrivateUse,
				Name: i18n.String{
					i18n.EN: "Private use",
					i18n.ES: "Consumo particular",
				},
				Desc: i18n.String{
					i18n.EN: "The invoice is for private consumption or not related to the business activity.",
					i18n.ES: "La factura es de un consumo particular o no está afecta a la actividad.",
				},
			},
		},
	},
}
