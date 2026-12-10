package configs

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Config struct {
	AppName          string
	AppEnv           string
	AppURL           string
	AppMode          string
	DBHost           string
	DBPort           string
	DBDatabase       string
	DBUsername       string
	DBPassword       string
	SecretKey        string
	WhatsAppEndpoint string
	StorageURLPath   string
	ReceiptProfile   string
	ReceiptFormat    string
	ReceiptOutputDir string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}

	outputDir := os.Getenv("RECEIPT_OUTPUT_DIR")
	if outputDir == "" {
		outputDir = "storages/public"
	}

	cfg := &Config{
		AppName:          os.Getenv("APP_NAME"),
		AppEnv:           os.Getenv("APP_ENV"),
		AppURL:           os.Getenv("APP_URL"),
		AppMode:          os.Getenv("APP_MODE"),
		DBHost:           os.Getenv("DB_HOST"),
		DBPort:           os.Getenv("DB_PORT"),
		DBDatabase:       os.Getenv("DB_DATABASE"),
		DBUsername:       os.Getenv("DB_USERNAME"),
		DBPassword:       os.Getenv("DB_PASSWORD"),
		SecretKey:        os.Getenv("SECRET_KEY"),
		WhatsAppEndpoint: strings.TrimRight(os.Getenv("WHATSAPP_ENDPOINT"), "/"),
		StorageURLPath:   strings.TrimRight(os.Getenv("STORAGE_URL_PATH"), "/"),
		ReceiptProfile:   os.Getenv("RECEIPT_PROFILE"),
		ReceiptFormat:    os.Getenv("RECEIPT_FORMAT"),
		ReceiptOutputDir: outputDir,
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	if cfg.AppMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	return cfg
}

func (c *Config) Validate() error {
	var missing []string
	if c.DBHost == "" {
		missing = append(missing, "DB_HOST")
	}
	if c.DBPort == "" {
		missing = append(missing, "DB_PORT")
	}
	if c.DBDatabase == "" {
		missing = append(missing, "DB_DATABASE")
	}
	if c.DBUsername == "" {
		missing = append(missing, "DB_USERNAME")
	}
	if c.SecretKey == "" {
		missing = append(missing, "SECRET_KEY")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}
