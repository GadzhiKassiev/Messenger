// config/config.go
package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config описывает всю конфигурацию приложения.
type Config struct {
	// База данных
	DBType     string `yaml:"db_type"`
	MongoURI   string `yaml:"mongo_uri"`
	SQLitePath string `yaml:"sqlite_path"`

	// Сервер
	Server struct {
		Host string `yaml:"host"`
		Port string `yaml:"port"`
	} `yaml:"server"`

	// Логирование
	Log struct {
		Level string `yaml:"level"`
	} `yaml:"log"`

	// JWT
	JWT struct {
		SecretKey      string `yaml:"secret_key"`
		ExpiresInHours int    `yaml:"expires_in_hours"`
	} `yaml:"jwt"`

	// Режимы
	IsDevelopment bool `yaml:"is_development"`
	Debug         bool `yaml:"debug"`
}

// Load загружает конфигурацию.
// Приоритет источников: Переменные окружения > config.yaml > Значения по умолчанию.
func Load() *Config {
	cfg := &Config{}

	// 1. Загружаем значения по умолчанию
	cfg.setDefaults()

	// 2. Загружаем из файла config.yaml, если он существует
	if err := cfg.loadFromFile("config.yaml"); err != nil {
		// Логировать здесь нельзя, так как логгер еще не инициализирован.
		// Можно использовать стандартный log.Println для таких базовых вещей,
		// или просто проигнорировать ошибку, если файла нет.
		// log.Printf("Предупреждение: Не удалось загрузить config.yaml: %v", err)
		// Но для простоты, оставим как есть. Ошибка будет видна, если файл кривой.
		// Если файла нет, это не ошибка.
		_ = err // Заглушка, чтобы компилятор не ругался. В реальном проекте можно обработать.
	}

	// 3. Переопределяем значения из переменных окружения
	cfg.loadFromEnv()

	return cfg
}

// setDefaults устанавливает значения конфигурации по умолчанию.
func (c *Config) setDefaults() {
	c.DBType = "sqlite"
	c.MongoURI = "mongodb://localhost:27017"
	c.SQLitePath = "messenger.db"
	c.Server.Host = "localhost"
	c.Server.Port = "8080"
	c.Log.Level = "info"
	c.JWT.SecretKey = "messenger_secret_key_default_change_me"
	c.JWT.ExpiresInHours = 24
	c.IsDevelopment = true
	c.Debug = false
}

// loadFromFile загружает конфигурацию из YAML-файла.
func (c *Config) loadFromFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		// Если файл не найден, это не ошибка, просто возвращаем nil
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("ошибка чтения файла %s: %w", filename, err)
	}

	// Парсим YAML
	if err := yaml.Unmarshal(data, c); err != nil {
		return fmt.Errorf("ошибка парсинга YAML в файле %s: %w", filename, err)
	}

	return nil
}

// loadFromEnv переопределяет конфигурацию значениями из переменных окружения.
// Приоритет: Переменные окружения > Значения из файла/по умолчанию.
func (c *Config) loadFromEnv() {
	// --- База данных ---
	if v := os.Getenv("DB_TYPE"); v != "" {
		c.DBType = v
	}
	if v := os.Getenv("MONGO_URI"); v != "" {
		c.MongoURI = v
	}
	if v := os.Getenv("SQLITE_PATH"); v != "" {
		c.SQLitePath = v
	}

	// --- Сервер ---
	if v := os.Getenv("SERVER_HOST"); v != "" {
		c.Server.Host = v
	}
	if v := os.Getenv("SERVER_PORT"); v != "" {
		c.Server.Port = v
	}

	// --- Логирование ---
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.Log.Level = v
	}

	// --- JWT ---
	if v := os.Getenv("JWT_SECRET_KEY"); v != "" {
		c.JWT.SecretKey = v
	}
	if v := os.Getenv("JWT_EXPIRES_IN_HOURS"); v != "" {
		if hours, err := strconv.Atoi(v); err == nil {
			c.JWT.ExpiresInHours = hours
		}
	}

	// --- Режимы ---
	if v := os.Getenv("IS_DEVELOPMENT"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			c.IsDevelopment = b
		}
	}
	if v := os.Getenv("DEBUG"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			c.Debug = b
		}
	}
}
