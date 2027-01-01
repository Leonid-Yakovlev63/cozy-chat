package yamlconfig

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Leonid-Yakovlev63/cozy-chat/internal/config"
	"gopkg.in/yaml.v3"
)

type fileConfig struct {
	JWTSecret            string `yaml:"jwt_secret"`
	MessageEncryptionKey string `yaml:"message_encryption_key"`
	MongoDB              struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
	} `yaml:"mongodb"`
}

func Load(path string) (config.Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return config.Config{}, fmt.Errorf("открытие файла конфигурации: %w", err)
	}
	defer file.Close()

	var raw fileConfig
	raw.MongoDB.Port = 27017
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&raw); err != nil {
		// Ошибки декодера могут содержать значения из файла конфигурации.
		return config.Config{}, fmt.Errorf("некорректная YAML-конфигурация в %q", path)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return config.Config{}, fmt.Errorf("файл конфигурации %q должен содержать один YAML-документ", path)
	}

	required := []struct {
		name  string
		value string
	}{
		{"jwt_secret", raw.JWTSecret},
		{"message_encryption_key", raw.MessageEncryptionKey},
		{"mongodb.host", raw.MongoDB.Host},
		{"mongodb.user", raw.MongoDB.User},
		{"mongodb.password", raw.MongoDB.Password},
	}
	for _, field := range required {
		if strings.TrimSpace(field.value) == "" {
			return config.Config{}, fmt.Errorf("в конфигурации %q не задано поле %s", path, field.name)
		}
	}
	if raw.MongoDB.Port < 1 || raw.MongoDB.Port > 65535 {
		return config.Config{}, fmt.Errorf("в конфигурации %q поле mongodb.port должно быть в диапазоне от 1 до 65535", path)
	}

	return config.Config{
		JWTSecret:            raw.JWTSecret,
		MessageEncryptionKey: raw.MessageEncryptionKey,
		MongoDB: config.MongoDB{
			Host:     raw.MongoDB.Host,
			Port:     raw.MongoDB.Port,
			User:     raw.MongoDB.User,
			Password: raw.MongoDB.Password,
		},
	}, nil
}
