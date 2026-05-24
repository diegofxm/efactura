package repository

import (
	"database/sql"

	"github.com/diegofxm/efactura/internal/models"
)

type InvoiceRepository struct {
	db *sql.DB
}

func NewInvoiceRepository(db *sql.DB) *InvoiceRepository {
	return &InvoiceRepository{db: db}
}

type Stats struct {
	TotalInvoices int     `json:"total_invoices"`
	TotalAmount   float64 `json:"total_amount"`
	TotalTaxes    float64 `json:"total_taxes"`
	AvgInvoice    float64 `json:"avg_invoice"`
}

func (r *InvoiceRepository) GetStats() (*Stats, error) {
	var stats Stats

	err := r.db.QueryRow(`
		SELECT 
			COUNT(*) as total_invoices,
			COALESCE(SUM(total_amount), 0) as total_amount,
			COALESCE(SUM(iva_amount + inc_amount + ica_amount), 0) as total_taxes,
			COALESCE(AVG(total_amount), 0) as avg_invoice
		FROM invoices
	`).Scan(&stats.TotalInvoices, &stats.TotalAmount, &stats.TotalTaxes, &stats.AvgInvoice)

	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *InvoiceRepository) Create(invoice *models.Invoice, lines []models.InvoiceLine, taxDetails []models.TaxDetail) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO invoices (
			cufe, invoice_number, issue_date, supplier_name, supplier_nit,
			customer_name, customer_nit, base_amount, taxable_amount, 
			discount_amount, charge_amount, tax_amount,
			iva_amount, inc_amount, ica_amount, retention_amount,
			rete_iva_amount, rete_fuente_amount, rete_ica_amount, total_amount,
			currency, xml_content, original_filename
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, invoice.CUFE, invoice.InvoiceNumber, invoice.IssueDate, invoice.SupplierName,
		invoice.SupplierNIT, invoice.CustomerName, invoice.CustomerNIT, invoice.BaseAmount,
		invoice.TaxableAmount, invoice.DiscountAmount, invoice.ChargeAmount, invoice.TaxAmount,
		invoice.IVAAmount, invoice.INCAmount, invoice.ICAAmount, invoice.RetentionAmount,
		invoice.ReteIVAAmount, invoice.ReteFuenteAmount, invoice.ReteICAAmount, invoice.TotalAmount,
		invoice.Currency, invoice.XMLContent, invoice.OriginalFilename)

	if err != nil {
		return err
	}

	invoiceID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, line := range lines {
		_, err := tx.Exec(`
			INSERT INTO invoice_lines (
				invoice_id, line_number, item_description, quantity,
				unit_price, line_total, tax_amount
			) VALUES (?, ?, ?, ?, ?, ?, ?)
		`, invoiceID, line.LineNumber, line.ItemDescription, line.Quantity,
			line.UnitPrice, line.LineTotal, line.TaxAmount)

		if err != nil {
			return err
		}
	}

	for _, tax := range taxDetails {
		_, err := tx.Exec(`
			INSERT INTO tax_details (
				invoice_id, tax_type, tax_name, taxable_base,
				tax_rate, tax_amount, per_unit_amount
			) VALUES (?, ?, ?, ?, ?, ?, ?)
		`, invoiceID, tax.TaxType, tax.TaxName, tax.TaxableBase,
			tax.TaxRate, tax.TaxAmount, tax.PerUnitAmount)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *InvoiceRepository) GetAll(limit, offset int, filters map[string]string) ([]models.Invoice, int, error) {
	query := `SELECT id, cufe, invoice_number, issue_date, supplier_name, supplier_nit,
		customer_name, customer_nit, base_amount, taxable_amount, 
		discount_amount, charge_amount, tax_amount,
		iva_amount, inc_amount, ica_amount, retention_amount,
		rete_iva_amount, rete_fuente_amount, rete_ica_amount, total_amount,
		currency, original_filename, created_at FROM invoices WHERE 1=1`

	countQuery := `SELECT COUNT(*) FROM invoices WHERE 1=1`

	args := []interface{}{}

	if supplierNIT, ok := filters["supplier_nit"]; ok && supplierNIT != "" {
		query += " AND supplier_nit LIKE ?"
		countQuery += " AND supplier_nit LIKE ?"
		args = append(args, "%"+supplierNIT+"%")
	}

	if customerNIT, ok := filters["customer_nit"]; ok && customerNIT != "" {
		query += " AND customer_nit LIKE ?"
		countQuery += " AND customer_nit LIKE ?"
		args = append(args, "%"+customerNIT+"%")
	}

	if dateFrom, ok := filters["date_from"]; ok && dateFrom != "" {
		query += " AND issue_date >= ?"
		countQuery += " AND issue_date >= ?"
		args = append(args, dateFrom)
	}

	if dateTo, ok := filters["date_to"]; ok && dateTo != "" {
		query += " AND issue_date <= ?"
		countQuery += " AND issue_date <= ?"
		args = append(args, dateTo)
	}

	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += " ORDER BY issue_date DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []models.Invoice
	for rows.Next() {
		var inv models.Invoice
		err := rows.Scan(
			&inv.ID, &inv.CUFE, &inv.InvoiceNumber, &inv.IssueDate,
			&inv.SupplierName, &inv.SupplierNIT, &inv.CustomerName,
			&inv.CustomerNIT, &inv.BaseAmount, &inv.TaxableAmount,
			&inv.DiscountAmount, &inv.ChargeAmount, &inv.TaxAmount,
			&inv.IVAAmount, &inv.INCAmount, &inv.ICAAmount, &inv.RetentionAmount,
			&inv.ReteIVAAmount, &inv.ReteFuenteAmount, &inv.ReteICAAmount, &inv.TotalAmount,
			&inv.Currency, &inv.OriginalFilename, &inv.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		invoices = append(invoices, inv)
	}

	return invoices, total, nil
}

func (r *InvoiceRepository) GetByID(id int) (*models.Invoice, error) {
	var inv models.Invoice
	err := r.db.QueryRow(`
		SELECT id, cufe, invoice_number, issue_date, supplier_name, supplier_nit,
		customer_name, customer_nit, base_amount, taxable_amount,
		discount_amount, charge_amount, tax_amount,
		iva_amount, inc_amount, ica_amount, retention_amount,
		rete_iva_amount, rete_fuente_amount, rete_ica_amount, total_amount,
		currency, xml_content, original_filename, created_at
		FROM invoices WHERE id = ?
	`, id).Scan(
		&inv.ID, &inv.CUFE, &inv.InvoiceNumber, &inv.IssueDate,
		&inv.SupplierName, &inv.SupplierNIT, &inv.CustomerName,
		&inv.CustomerNIT, &inv.BaseAmount, &inv.TaxableAmount,
		&inv.DiscountAmount, &inv.ChargeAmount, &inv.TaxAmount,
		&inv.IVAAmount, &inv.INCAmount, &inv.ICAAmount, &inv.RetentionAmount,
		&inv.ReteIVAAmount, &inv.ReteFuenteAmount, &inv.ReteICAAmount, &inv.TotalAmount,
		&inv.Currency, &inv.XMLContent, &inv.OriginalFilename, &inv.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &inv, nil
}

func (r *InvoiceRepository) Exists(cufe string) (bool, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM invoices WHERE cufe = ?", cufe).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
