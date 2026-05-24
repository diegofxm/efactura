package handlers

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/diegofxm/efactura/internal/parser"
	"github.com/diegofxm/efactura/internal/repository"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	repo *repository.InvoiceRepository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		repo: repository.NewInvoiceRepository(db),
	}
}

func (h *Handler) Index(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{
		"Title": "Control Facturación Electrónica",
	})
}

func (h *Handler) UploadPage(c *fiber.Ctx) error {
	return c.Render("upload", fiber.Map{
		"Title": "Subir Facturas",
	})
}

func (h *Handler) UploadFiles(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Error al procesar formulario"})
	}

	files := form.File["files"]
	if len(files) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "No se enviaron archivos"})
	}

	results := make([]map[string]interface{}, 0)

	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file.Filename))

		if ext == ".xml" {
			result := h.processXMLFile(file)
			results = append(results, result)
		} else if ext == ".zip" {
			zipResults := h.processZIPFile(file)
			results = append(results, zipResults...)
		} else {
			results = append(results, map[string]interface{}{
				"filename": file.Filename,
				"success":  false,
				"error":    "Formato no soportado. Solo XML o ZIP",
			})
		}
	}

	successCount := 0
	for _, r := range results {
		if r["success"].(bool) {
			successCount++
		}
	}

	return c.JSON(fiber.Map{
		"total":   len(results),
		"success": successCount,
		"failed":  len(results) - successCount,
		"results": results,
	})
}

func (h *Handler) processXMLFile(file *multipart.FileHeader) map[string]interface{} {
	f, err := file.Open()
	if err != nil {
		return map[string]interface{}{
			"filename": file.Filename,
			"success":  false,
			"error":    "Error al abrir archivo",
		}
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return map[string]interface{}{
			"filename": file.Filename,
			"success":  false,
			"error":    "Error al leer archivo",
		}
	}

	invoice, lines, taxDetails, err := parser.ParseXML(content)
	if err != nil {
		return map[string]interface{}{
			"filename": file.Filename,
			"success":  false,
			"error":    fmt.Sprintf("Error al parsear XML: %v", err),
		}
	}

	exists, err := h.repo.Exists(invoice.CUFE)
	if err != nil {
		return map[string]interface{}{
			"filename": file.Filename,
			"success":  false,
			"error":    "Error al verificar duplicados",
		}
	}

	if exists {
		return map[string]interface{}{
			"filename": file.Filename,
			"success":  false,
			"error":    "Factura ya existe (CUFE duplicado)",
		}
	}

	invoice.OriginalFilename = file.Filename

	if err := h.repo.Create(invoice, lines, taxDetails); err != nil {
		return map[string]interface{}{
			"filename": file.Filename,
			"success":  false,
			"error":    fmt.Sprintf("Error al guardar en BD: %v", err),
		}
	}

	return map[string]interface{}{
		"filename":       file.Filename,
		"success":        true,
		"invoice_number": invoice.InvoiceNumber,
		"cufe":           invoice.CUFE,
	}
}

func (h *Handler) processZIPFile(file *multipart.FileHeader) []map[string]interface{} {
	results := make([]map[string]interface{}, 0)

	f, err := file.Open()
	if err != nil {
		return []map[string]interface{}{{
			"filename": file.Filename,
			"success":  false,
			"error":    "Error al abrir archivo ZIP",
		}}
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return []map[string]interface{}{{
			"filename": file.Filename,
			"success":  false,
			"error":    "Error al leer archivo ZIP",
		}}
	}

	zipReader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return []map[string]interface{}{{
			"filename": file.Filename,
			"success":  false,
			"error":    "Error al abrir ZIP",
		}}
	}

	for _, zipFile := range zipReader.File {
		if strings.ToLower(filepath.Ext(zipFile.Name)) != ".xml" {
			continue
		}

		zf, err := zipFile.Open()
		if err != nil {
			results = append(results, map[string]interface{}{
				"filename": zipFile.Name,
				"success":  false,
				"error":    "Error al abrir archivo en ZIP",
			})
			continue
		}

		xmlContent, err := io.ReadAll(zf)
		zf.Close()

		if err != nil {
			results = append(results, map[string]interface{}{
				"filename": zipFile.Name,
				"success":  false,
				"error":    "Error al leer XML del ZIP",
			})
			continue
		}

		invoice, lines, taxDetails, err := parser.ParseXML(xmlContent)
		if err != nil {
			results = append(results, map[string]interface{}{
				"filename": zipFile.Name,
				"success":  false,
				"error":    fmt.Sprintf("Error al parsear XML: %v", err),
			})
			continue
		}

		exists, _ := h.repo.Exists(invoice.CUFE)
		if exists {
			results = append(results, map[string]interface{}{
				"filename": zipFile.Name,
				"success":  false,
				"error":    "Factura ya existe (CUFE duplicado)",
			})
			continue
		}

		invoice.OriginalFilename = zipFile.Name

		if err := h.repo.Create(invoice, lines, taxDetails); err != nil {
			results = append(results, map[string]interface{}{
				"filename": zipFile.Name,
				"success":  false,
				"error":    fmt.Sprintf("Error al guardar: %v", err),
			})
			continue
		}

		results = append(results, map[string]interface{}{
			"filename":       zipFile.Name,
			"success":        true,
			"invoice_number": invoice.InvoiceNumber,
			"cufe":           invoice.CUFE,
		})
	}

	return results
}

func (h *Handler) InvoicesPage(c *fiber.Ctx) error {
	return c.Render("invoices", fiber.Map{
		"Title": "Listado de Facturas",
	})
}

func (h *Handler) GetInvoices(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	filters := map[string]string{
		"supplier_nit": c.Query("supplier_nit"),
		"customer_nit": c.Query("customer_nit"),
		"date_from":    c.Query("date_from"),
		"date_to":      c.Query("date_to"),
	}

	invoices, total, err := h.repo.GetAll(limit, offset, filters)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error al obtener facturas"})
	}

	totalPages := (total + limit - 1) / limit

	return c.JSON(fiber.Map{
		"invoices":    invoices,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
	})
}

func (h *Handler) DownloadXML(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID inválido"})
	}

	invoice, err := h.repo.GetByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Factura no encontrada"})
	}

	c.Set("Content-Type", "application/xml")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", invoice.OriginalFilename))

	return c.SendString(invoice.XMLContent)
}
