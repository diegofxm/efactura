package models

import "time"

type Invoice struct {
	ID            int       `json:"id"`
	CUFE          string    `json:"cufe"`
	InvoiceNumber string    `json:"invoice_number"`
	IssueDate     time.Time `json:"issue_date"`
	SupplierName  string    `json:"supplier_name"`
	SupplierNIT   string    `json:"supplier_nit"`
	CustomerName  string    `json:"customer_name"`
	CustomerNIT   string    `json:"customer_nit"`

	// Valores base
	BaseAmount    float64 `json:"base_amount"`
	TaxableAmount float64 `json:"taxable_amount"`

	// Descuentos y Cargos
	DiscountAmount float64 `json:"discount_amount"`
	ChargeAmount   float64 `json:"charge_amount"`

	// Impuestos (códigos 01-04)
	TaxAmount float64 `json:"tax_amount"`
	IVAAmount float64 `json:"iva_amount"` // 01
	INCAmount float64 `json:"inc_amount"` // 04
	ICAAmount float64 `json:"ica_amount"` // 03

	// Retenciones (códigos 05-07)
	RetentionAmount  float64 `json:"retention_amount"`
	ReteIVAAmount    float64 `json:"rete_iva_amount"`    // 05
	ReteFuenteAmount float64 `json:"rete_fuente_amount"` // 06
	ReteICAAmount    float64 `json:"rete_ica_amount"`    // 07

	// Total
	TotalAmount float64 `json:"total_amount"`

	Currency         string    `json:"currency"`
	XMLContent       string    `json:"-"`
	OriginalFilename string    `json:"original_filename"`
	CreatedAt        time.Time `json:"created_at"`
}

type TaxDetail struct {
	ID            int     `json:"id"`
	InvoiceID     int     `json:"invoice_id"`
	TaxType       string  `json:"tax_type"`
	TaxName       string  `json:"tax_name"`
	TaxableBase   float64 `json:"taxable_base"`
	TaxRate       float64 `json:"tax_rate"`
	TaxAmount     float64 `json:"tax_amount"`
	PerUnitAmount float64 `json:"per_unit_amount"`
}

type InvoiceLine struct {
	ID              int     `json:"id"`
	InvoiceID       int     `json:"invoice_id"`
	LineNumber      int     `json:"line_number"`
	ItemDescription string  `json:"item_description"`
	Quantity        float64 `json:"quantity"`
	UnitPrice       float64 `json:"unit_price"`
	LineTotal       float64 `json:"line_total"`
	TaxAmount       float64 `json:"tax_amount"`
}
