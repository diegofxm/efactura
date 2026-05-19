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

**Windows:**
1. Extract the `efactura.zip` file
2. Double-click `start.bat` to launch the application
3. Your browser will automatically open to `http://127.0.0.1:3000`

**Linux/Mac:**
1. Extract the `efactura.zip` file
2. Open terminal in the extracted folder
3. Run: `chmod +x start.sh && chmod +x core/efactura`
4. Run: `./start.sh`
5. Your browser will automatically open to `http://127.0.0.1:3000`

### For Developers

**Requirements:**
- Go 1.21+ ([download](https://go.dev/dl/))

**Installation:**
```bash
git clone https://github.com/diegofxm/efactura
cd efactura
go mod tidy
go run ./cmd/server
```

**Build for Production:**
```bash
# Windows
go build -o efactura.exe ./cmd/server

# Linux
GOOS=linux GOARCH=amd64 go build -o efactura ./cmd/server

# Mac (Intel)
GOOS=darwin GOARCH=amd64 go build -o efactura ./cmd/server

# Mac (Apple Silicon M1/M2)
GOOS=darwin GOARCH=arm64 go build -o efactura ./cmd/server
```

**Note:** Templates are embedded in the binary, no external files needed for distribution.