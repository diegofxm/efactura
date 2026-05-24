package parser

import (
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/diegofxm/efactura/internal/models"
)

type parserContext struct {
	invoice    models.Invoice
	lines      []models.InvoiceLine
	taxDetails []models.TaxDetail

	currentElement string
	currentPath    []string

	inSupplier        bool
	inCustomer        bool
	inLine            bool
	inTaxTotal        bool
	inTaxSubtotal     bool
	inMonetaryTotal   bool
	inAllowanceCharge bool
	isCharge          bool
	inCountry         bool

	currentLine models.InvoiceLine
	currentTax  models.TaxDetail
	lineNum     int

	taxTotalBase float64
	taxTotalRate float64
}

func ParseXML(xmlContent []byte) (*models.Invoice, []models.InvoiceLine, []models.TaxDetail, error) {
	xmlStr := string(xmlContent)

	// Si es AttachedDocument, extraer la factura embebida
	if strings.Contains(xmlStr, "AttachedDocument") {
		embeddedInvoice := extractEmbeddedInvoice(xmlStr)
		if embeddedInvoice != "" {
			// Parsear la factura embebida
			invoice, lines, taxDetails, err := parseInvoiceXML([]byte(embeddedInvoice))
			if err == nil && invoice.TotalAmount > 0 {
				invoice.XMLContent = xmlStr
				return invoice, lines, taxDetails, nil
			}
		}
	}

	// Parsear como factura normal
	return parseInvoiceXML(xmlContent)
}

func extractEmbeddedInvoice(xmlStr string) string {
	// Buscar el CDATA que contiene la factura embebida
	cdataStart := strings.Index(xmlStr, "<![CDATA[")
	if cdataStart == -1 {
		return ""
	}

	cdataEnd := strings.Index(xmlStr[cdataStart:], "]]>")
	if cdataEnd == -1 {
		return ""
	}

	embedded := xmlStr[cdataStart+9 : cdataStart+cdataEnd]

	// Buscar el inicio de Invoice dentro del CDATA
	invoiceStart := strings.Index(embedded, "<Invoice")
	if invoiceStart == -1 {
		return ""
	}

	// Buscar el cierre de Invoice
	invoiceEnd := strings.Index(embedded[invoiceStart:], "</Invoice>")
	if invoiceEnd == -1 {
		return ""
	}

	return embedded[invoiceStart : invoiceStart+invoiceEnd+10]
}

func parseInvoiceXML(xmlContent []byte) (*models.Invoice, []models.InvoiceLine, []models.TaxDetail, error) {
	decoder := xml.NewDecoder(strings.NewReader(string(xmlContent)))

	ctx := &parserContext{
		invoice: models.Invoice{
			XMLContent: string(xmlContent),
			Currency:   "COP",
		},
	}

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, nil, fmt.Errorf("error parsing XML: %w", err)
		}

		switch elem := token.(type) {
		case xml.StartElement:
			handleStartElement(ctx, elem)
		case xml.EndElement:
			handleEndElement(ctx, elem)
		case xml.CharData:
			handleCharData(ctx, elem)
		}
	}

	finalizeInvoice(ctx)

	return &ctx.invoice, ctx.lines, ctx.taxDetails, nil
}

func handleStartElement(ctx *parserContext, elem xml.StartElement) {
	localName := elem.Name.Local
	ctx.currentPath = append(ctx.currentPath, localName)
	ctx.currentElement = localName

	if localName == "AccountingSupplierParty" {
		ctx.inSupplier = true
		ctx.inCustomer = false
	} else if localName == "AccountingCustomerParty" {
		ctx.inCustomer = true
		ctx.inSupplier = false
	} else if strings.Contains(localName, "InvoiceLine") {
		ctx.inLine = true
		ctx.lineNum++
		ctx.currentLine = models.InvoiceLine{LineNumber: ctx.lineNum}
	} else if localName == "TaxTotal" {
		ctx.inTaxTotal = true
		ctx.currentTax = models.TaxDetail{}
		ctx.taxTotalBase = 0
		ctx.taxTotalRate = 0
	} else if localName == "TaxSubtotal" {
		ctx.inTaxSubtotal = true
	} else if strings.Contains(localName, "LegalMonetaryTotal") || strings.Contains(localName, "MonetaryTotal") {
		ctx.inMonetaryTotal = true
	} else if localName == "AllowanceCharge" {
		ctx.inAllowanceCharge = true
		ctx.isCharge = false
	} else if localName == "Country" {
		ctx.inCountry = true
	}
}

func handleEndElement(ctx *parserContext, elem xml.EndElement) {
	if len(ctx.currentPath) > 0 {
		localName := elem.Name.Local

		if localName == "AccountingSupplierParty" {
			ctx.inSupplier = false
		} else if localName == "AccountingCustomerParty" {
			ctx.inCustomer = false
		} else if strings.Contains(localName, "InvoiceLine") {
			if ctx.inLine && ctx.currentLine.ItemDescription != "" {
				ctx.lines = append(ctx.lines, ctx.currentLine)
			}
			ctx.inLine = false
		} else if localName == "TaxTotal" {
			ctx.inTaxTotal = false
		} else if localName == "TaxSubtotal" {
			// Guardar cada TaxSubtotal cuando termina (tanto de factura como de líneas)
			if ctx.inTaxSubtotal && ctx.currentTax.TaxAmount > 0 {
				ctx.taxDetails = append(ctx.taxDetails, ctx.currentTax)
				ctx.currentTax = models.TaxDetail{} // Reset para el siguiente
			}
			ctx.inTaxSubtotal = false
		} else if strings.Contains(localName, "LegalMonetaryTotal") || strings.Contains(localName, "MonetaryTotal") {
			ctx.inMonetaryTotal = false
		} else if localName == "AllowanceCharge" {
			ctx.inAllowanceCharge = false
		} else if localName == "Country" {
			ctx.inCountry = false
		}

		ctx.currentPath = ctx.currentPath[:len(ctx.currentPath)-1]
	}
}

func handleCharData(ctx *parserContext, elem xml.CharData) {
	data := strings.TrimSpace(string(elem))
	if data == "" {
		return
	}

	switch ctx.currentElement {
	case "UUID", "CUFE", "CUDE":
		if ctx.invoice.CUFE == "" {
			ctx.invoice.CUFE = data
		}
	case "ID":
		if !ctx.inLine && !ctx.inTaxSubtotal && ctx.invoice.InvoiceNumber == "" {
			ctx.invoice.InvoiceNumber = data
		} else if ctx.inTaxSubtotal {
			ctx.currentTax.TaxType = data
		}
	case "IssueDate":
		if ctx.invoice.IssueDate.IsZero() {
			if t, err := time.Parse("2006-01-02", data); err == nil {
				ctx.invoice.IssueDate = t
			}
		}
	case "DocumentCurrencyCode":
		ctx.invoice.Currency = data
	case "RegistrationName":
		if ctx.inSupplier && ctx.invoice.SupplierName == "" {
			ctx.invoice.SupplierName = data
		} else if ctx.inCustomer && ctx.invoice.CustomerName == "" {
			ctx.invoice.CustomerName = data
		}
	case "Name":
		if ctx.inCountry {
			// Ignorar Name dentro de Country (ej: "Colombia")
			return
		}
		if ctx.inTaxSubtotal && ctx.currentTax.TaxName == "" {
			ctx.currentTax.TaxName = data
		}
	case "CompanyID":
		if ctx.inSupplier && ctx.invoice.SupplierNIT == "" {
			ctx.invoice.SupplierNIT = data
		} else if ctx.inCustomer && ctx.invoice.CustomerNIT == "" {
			ctx.invoice.CustomerNIT = data
		}

	case "LineExtensionAmount":
		val := parseFloat(data)
		if ctx.inMonetaryTotal && ctx.invoice.BaseAmount == 0 {
			ctx.invoice.BaseAmount = val
		} else if ctx.inLine {
			ctx.currentLine.LineTotal = val
		}

	case "TaxExclusiveAmount":
		if ctx.inMonetaryTotal && ctx.invoice.TaxableAmount == 0 {
			ctx.invoice.TaxableAmount = parseFloat(data)
		}

	case "TaxInclusiveAmount":
		if ctx.inMonetaryTotal {
			val := parseFloat(data)
			if val > ctx.invoice.TotalAmount {
				ctx.invoice.TotalAmount = val
			}
		}

	case "PayableAmount":
		if ctx.inMonetaryTotal {
			ctx.invoice.TotalAmount = parseFloat(data)
		}

	case "TaxAmount":
		val := parseFloat(data)
		if ctx.inTaxTotal && !ctx.inLine {
			if ctx.inTaxSubtotal {
				ctx.currentTax.TaxAmount = val
			} else if ctx.invoice.TaxAmount == 0 {
				ctx.invoice.TaxAmount = val
			}
		} else if ctx.inLine {
			ctx.currentLine.TaxAmount = val
		}

	case "TaxableAmount":
		if ctx.inTaxSubtotal {
			ctx.currentTax.TaxableBase = parseFloat(data)
			ctx.taxTotalBase = ctx.currentTax.TaxableBase
		}

	case "Percent":
		if ctx.inTaxSubtotal {
			ctx.currentTax.TaxRate = parseFloat(data)
			ctx.taxTotalRate = ctx.currentTax.TaxRate
		}

	case "PerUnitAmount":
		if ctx.inTaxSubtotal {
			ctx.currentTax.PerUnitAmount = parseFloat(data)
		}

	case "Description":
		if ctx.inLine && ctx.currentLine.ItemDescription == "" {
			ctx.currentLine.ItemDescription = data
		}

	case "InvoicedQuantity", "Quantity":
		if ctx.inLine {
			ctx.currentLine.Quantity = parseFloat(data)
		}

	case "PriceAmount":
		if ctx.inLine {
			ctx.currentLine.UnitPrice = parseFloat(data)
		}

	case "ChargeIndicator":
		if ctx.inAllowanceCharge {
			ctx.isCharge = (data == "true")
		}

	case "Amount":
		if ctx.inAllowanceCharge && !ctx.inLine {
			val := parseFloat(data)
			if ctx.isCharge {
				ctx.invoice.ChargeAmount += val
			} else {
				ctx.invoice.DiscountAmount += val
			}
		}

	case "AllowanceTotalAmount":
		if ctx.inMonetaryTotal {
			ctx.invoice.DiscountAmount = parseFloat(data)
		}

	case "ChargeTotalAmount":
		if ctx.inMonetaryTotal {
			ctx.invoice.ChargeAmount = parseFloat(data)
		}
	}
}

func finalizeInvoice(ctx *parserContext) {
	if ctx.invoice.CUFE == "" {
		hash := sha256.Sum256([]byte(ctx.invoice.XMLContent))
		ctx.invoice.CUFE = fmt.Sprintf("HASH-%x", hash[:16])
	}

	if ctx.invoice.InvoiceNumber == "" {
		ctx.invoice.InvoiceNumber = ctx.invoice.CUFE[:min(20, len(ctx.invoice.CUFE))]
	}

	if ctx.invoice.IssueDate.IsZero() {
		ctx.invoice.IssueDate = time.Now()
	}

	for _, tax := range ctx.taxDetails {
		taxType := strings.ToUpper(tax.TaxType)
		taxName := strings.ToUpper(tax.TaxName)

		// Impuestos (01-04)
		if strings.Contains(taxType, "01") || strings.Contains(taxName, "IVA") {
			ctx.invoice.IVAAmount += tax.TaxAmount
		} else if strings.Contains(taxType, "02") || strings.Contains(taxName, "IC") || strings.Contains(taxName, "CONSUMO") {
			// IC (Impuesto al Consumo) - código 02
			ctx.invoice.INCAmount += tax.TaxAmount
		} else if strings.Contains(taxType, "03") || strings.Contains(taxName, "ICA") {
			ctx.invoice.ICAAmount += tax.TaxAmount
		} else if strings.Contains(taxType, "04") || strings.Contains(taxName, "INC") {
			ctx.invoice.INCAmount += tax.TaxAmount
		}

		// Retenciones (05-07)
		if strings.Contains(taxType, "05") || (strings.Contains(taxName, "RET") && strings.Contains(taxName, "IVA")) {
			ctx.invoice.ReteIVAAmount += tax.TaxAmount
			ctx.invoice.RetentionAmount += tax.TaxAmount
		} else if strings.Contains(taxType, "06") || strings.Contains(taxName, "FUENTE") || strings.Contains(taxName, "RENTA") {
			ctx.invoice.ReteFuenteAmount += tax.TaxAmount
			ctx.invoice.RetentionAmount += tax.TaxAmount
		} else if strings.Contains(taxType, "07") || (strings.Contains(taxName, "RET") && strings.Contains(taxName, "ICA")) {
			ctx.invoice.ReteICAAmount += tax.TaxAmount
			ctx.invoice.RetentionAmount += tax.TaxAmount
		}
	}

	if ctx.invoice.BaseAmount == 0 && ctx.invoice.TaxableAmount > 0 {
		ctx.invoice.BaseAmount = ctx.invoice.TaxableAmount
	}

	if ctx.invoice.TotalAmount == 0 && ctx.invoice.BaseAmount > 0 {
		ctx.invoice.TotalAmount = ctx.invoice.BaseAmount + ctx.invoice.TaxAmount - ctx.invoice.RetentionAmount
	}
}

func parseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
