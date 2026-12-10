package configs

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

func Logging() func() {
	gin.DisableConsoleColor()

	path, err := os.Getwd()
	if err != nil {
		log.Printf("Warning: gagal membaca working directory untuk log: %v", err)
		return func() {}
	}

	logDir := filepath.Join(path, "storages", "logs")
	if err := os.MkdirAll(logDir, os.ModePerm); err != nil {
		log.Printf("Warning: gagal membuat direktori log: %v", err)
		return func() {}
	}

	logPath := filepath.Join(logDir, "gin-"+time.Now().Format("20060102150405")+".log")
	f, err := os.Create(logPath)
	if err != nil {
		log.Printf("Warning: gagal membuat file log: %v", err)
		return func() {}
	}

	gin.DefaultWriter = io.MultiWriter(f, os.Stdout)
	return func() {
		_ = f.Close()
	}
}
