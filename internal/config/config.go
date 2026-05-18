package config

import "os"

type Config struct {
	Port         string
	DatabasePath string
	UploadDir    string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/efactura.db"
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}

	return &Config{
		Port:         port,
		DatabasePath: dbPath,
		UploadDir:    uploadDir,
	}
}
