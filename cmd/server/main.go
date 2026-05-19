package main

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/diegofxm/efactura/internal/config"
	"github.com/diegofxm/efactura/internal/database"
	"github.com/diegofxm/efactura/internal/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
)

func main() {
	cfg := config.Load()

	db, err := database.InitDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Error al inicializar la base de datos: %v", err)
	}

	// Intentar usar templates embebidos (binario compilado)
	// Si no existen, usar archivos externos (go run en desarrollo)
	var engine *html.Engine
	templatesFS, err := fs.Sub(TemplatesFS, "web/templates")
	if err == nil && templatesFS != nil {
		// Templates embebidos (producción)
		engine = html.NewFileSystem(http.FS(templatesFS), ".html")
	} else {
		// Templates externos (desarrollo con go run)
		engine = html.New("./web/templates", ".html")
	}

	app := fiber.New(fiber.Config{
		Views:     engine,
		BodyLimit: 50 * 1024 * 1024,
	})

	app.Use(logger.New())
	app.Use(recover.New())

	app.Static("/static", "./web/static")

	h := handlers.NewHandler(db)

	app.Get("/", h.Index)
	app.Get("/upload", h.UploadPage)
	app.Post("/api/upload", h.UploadFiles)
	app.Get("/invoices", h.InvoicesPage)
	app.Get("/api/invoices", h.GetInvoices)
	app.Get("/api/invoices/:id/xml", h.DownloadXML)
	app.Get("/api/invoices/export/excel", h.ExportToExcel)
	app.Get("/api/stats", h.GetStats)

	log.Printf("Servidor iniciado en http://localhost:%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
