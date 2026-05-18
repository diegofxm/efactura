package handlers

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xuri/excelize/v2"
)

func (h *Handler) ExportToExcel(c *fiber.Ctx) error {
	// Obtener filtros de la query string
	filters := make(map[string]string)
	if supplierNIT := c.Query("supplier_nit"); supplierNIT != "" {
		filters["supplier_nit"] = supplierNIT
	}
	if customerNIT := c.Query("customer_nit"); customerNIT != "" {
		filters["customer_nit"] = customerNIT
	}
	if startDate := c.Query("start_date"); startDate != "" {
		filters["start_date"] = startDate
	}
	if endDate := c.Query("end_date"); endDate != "" {
		filters["end_date"] = endDate
	}

	// Obtener todas las facturas con los filtros aplicados (sin límite)
	invoices, _, err := h.repo.GetAll(999999, 0, filters)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Crear archivo Excel
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Facturas"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1")

	// Estilo para encabezados
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  11,
			Color: "#FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#4f46e5"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})

	// Estilo para montos
	amountStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 4, // Formato de número con separador de miles
		Alignment: &excelize.Alignment{
			Horizontal: "right",
		},
	})

	// Escribir encabezados
	headers := []string{"Número", "Fecha", "Proveedor", "NIT Proveedor", "Cliente", "NIT Cliente",
		"Base", "IVA", "INC", "ICA", "Retención IVA", "Retención Fuente", "Retención ICA", "Total"}

	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// Escribir datos
	for i, inv := range invoices {
		row := i + 2

		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), inv.InvoiceNumber)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), inv.IssueDate.Format("02/01/2006"))
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), inv.SupplierName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), inv.SupplierNIT)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), inv.CustomerName)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), inv.CustomerNIT)

		// Montos con estilo
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), inv.BaseAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), inv.IVAAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), inv.INCAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), inv.ICAAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), inv.ReteIVAAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("L%d", row), inv.ReteFuenteAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("L%d", row), fmt.Sprintf("L%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("M%d", row), inv.ReteICAAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), amountStyle)

		f.SetCellValue(sheetName, fmt.Sprintf("N%d", row), inv.TotalAmount)
		f.SetCellStyle(sheetName, fmt.Sprintf("N%d", row), fmt.Sprintf("N%d", row), amountStyle)
	}

	// Ajustar ancho de columnas
	f.SetColWidth(sheetName, "A", "A", 15)
	f.SetColWidth(sheetName, "B", "B", 12)
	f.SetColWidth(sheetName, "C", "C", 30)
	f.SetColWidth(sheetName, "D", "D", 15)
	f.SetColWidth(sheetName, "E", "E", 30)
	f.SetColWidth(sheetName, "F", "F", 15)
	f.SetColWidth(sheetName, "G", "N", 15)

	// Generar nombre de archivo
	filename := fmt.Sprintf("facturas_%s.xlsx", time.Now().Format("20060102_150405"))

	// Configurar headers de respuesta
	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	// Escribir el archivo en la respuesta
	return f.Write(c.Response().BodyWriter())
}
