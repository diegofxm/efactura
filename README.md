# E-Factura - Colombian Electronic Invoice Manager

A modern web-based system for managing Colombian electronic invoices (DIAN UBL 2.1 format). Upload, parse, and organize XML invoices with an intuitive interface and powerful filtering capabilities.

## Features

- **XML Parser**: Automatically extracts data from DIAN electronic invoices (Invoice and AttachedDocument formats)
- **Multi-file Upload**: Support for individual XML files or ZIP archives
- **Smart Filtering**: Search by supplier, customer, NIT, date range, and invoice number
- **Excel Export**: Export filtered invoices with CUFE and totals summary
- **Real-time Statistics**: Dashboard with invoice count, total amounts, and tax summaries
- **Responsive Design**: Professional UI with Font Awesome icons, optimized for desktop and mobile

## Quick Start

### For End Users (Compiled Version)

1. Extract the `efactura.zip` file
2. Double-click `start.bat` to launch the application
3. Your browser will automatically open to `http://localhost:3000`

### For Developers

**Requirements:**
- Go 1.21+ ([download](https://go.dev/dl/))

**Installation:**
```bash
git clone https://github.com/diegofxm/efactura
cd efactura
go mod tidy
go run cmd/server/main.go