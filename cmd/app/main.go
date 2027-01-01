package main

import (
	"flag"
	"log"

	"github.com/Leonid-Yakovlev63/cozy-chat/internal/app"
	"github.com/Leonid-Yakovlev63/cozy-chat/internal/infrastructure/yamlconfig"
)

func main() {
	configPath := flag.String("config", "config.yaml", "путь к файлу конфигурации YAML")
	flag.Parse()

	cfg, err := yamlconfig.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	app.Run(cfg)
}
