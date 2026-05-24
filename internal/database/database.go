package database

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS invoices (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cufe TEXT NOT NULL UNIQUE,
		invoice_number TEXT NOT NULL,
		issue_date DATETIME NOT NULL,
		supplier_name TEXT NOT NULL,
		supplier_nit TEXT NOT NULL,
		customer_name TEXT NOT NULL,
		customer_nit TEXT NOT NULL,
		base_amount REAL DEFAULT 0,
		taxable_amount REAL DEFAULT 0,
		discount_amount REAL DEFAULT 0,
		charge_amount REAL DEFAULT 0,
		tax_amount REAL DEFAULT 0,
		iva_amount REAL DEFAULT 0,
		inc_amount REAL DEFAULT 0,
		ica_amount REAL DEFAULT 0,
		retention_amount REAL DEFAULT 0,
		rete_iva_amount REAL DEFAULT 0,
		rete_fuente_amount REAL DEFAULT 0,
		rete_ica_amount REAL DEFAULT 0,
		total_amount REAL DEFAULT 0,
		currency TEXT NOT NULL DEFAULT 'COP',
		xml_content TEXT NOT NULL,
		original_filename TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_invoices_issue_date ON invoices(issue_date);
	CREATE INDEX IF NOT EXISTS idx_invoices_cufe ON invoices(cufe);
	CREATE INDEX IF NOT EXISTS idx_invoices_supplier_nit ON invoices(supplier_nit);
	CREATE INDEX IF NOT EXISTS idx_invoices_customer_nit ON invoices(customer_nit);

	CREATE TABLE IF NOT EXISTS invoice_lines (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_id INTEGER NOT NULL,
		line_number INTEGER NOT NULL,
		item_description TEXT NOT NULL,
		quantity REAL NOT NULL,
		unit_price REAL NOT NULL,
		line_total REAL NOT NULL,
		tax_amount REAL NOT NULL,
		FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_invoice_lines_invoice_id ON invoice_lines(invoice_id);

	CREATE TABLE IF NOT EXISTS tax_details (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		invoice_id INTEGER NOT NULL,
		tax_type TEXT NOT NULL,
		tax_name TEXT,
		taxable_base REAL DEFAULT 0,
		tax_rate REAL DEFAULT 0,
		tax_amount REAL DEFAULT 0,
		per_unit_amount REAL DEFAULT 0,
		FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_tax_details_invoice_id ON tax_details(invoice_id);
	`

	_, err := db.Exec(schema)
	return err
}
