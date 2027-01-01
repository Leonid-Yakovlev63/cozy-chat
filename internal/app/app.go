package app

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/Leonid-Yakovlev63/cozy-chat/internal/config"
	"github.com/Leonid-Yakovlev63/cozy-chat/internal/infrastructure/crypto"
	jwtpkg "github.com/Leonid-Yakovlev63/cozy-chat/internal/infrastructure/jwt"
	"github.com/Leonid-Yakovlev63/cozy-chat/internal/infrastructure/validator"
	"github.com/Leonid-Yakovlev63/cozy-chat/internal/repository/mongorepository"
	"github.com/Leonid-Yakovlev63/cozy-chat/internal/service"
	"github.com/Leonid-Yakovlev63/cozy-chat/internal/transport/rest"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func Run(cfg config.Config) {
	messageEncryptor, err := crypto.NewMessageEncryptorFromSecret(cfg.MessageEncryptionKey)
	if err != nil {
		log.Fatalf("Ошибка инициализации шифрования сообщений: %v", err)
	}

	mongoDbUri := fmt.Sprintf("mongodb://%s@%s:%d/?authSource=chat",
		url.UserPassword(cfg.MongoDB.User, cfg.MongoDB.Password), cfg.MongoDB.Host, cfg.MongoDB.Port)

	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(mongoDbUri))
	if err != nil {
		log.Fatalf("Ошибка подключения к MongoDB: %v", err)
	}
	defer client.Disconnect(context.TODO())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("Неудачный пинг MongoDB: %v", err)
	}
	slog.Info("Успешное подключение к MongoDB")

	db := client.Database("chat")

	appValidator := validator.NewPlaygroundValidator()

	userRepository := mongorepository.NewUserRepository(db)
	messageRepository := mongorepository.NewMessageRepository(db, messageEncryptor)
	newsRepository := mongorepository.NewNewsRepository(db)

	passwordHasher := crypto.NewBcryptHasher()
	tokenProvider := jwtpkg.NewHMACTokenProvider(cfg.JWTSecret, 24*time.Hour)

	userService := service.NewUserService(userRepository, messageRepository, appValidator, passwordHasher)
	authService := service.NewAuthService(userService, tokenProvider, passwordHasher)
	messageService := service.NewMessageService(messageRepository, userRepository, userService)
	newsService := service.NewNewsService(newsRepository, userService, appValidator)

	mux := http.NewServeMux()

	authHandler := rest.NewAuthHandler(authService, userService, appValidator)
	authHandler.RegisterRoutes(mux)

	dataHandler := rest.NewDataHandler(authService)
	dataHandler.RegisterRoutes(mux)

	messageHandler := rest.NewMessageHandler(messageService, authService, appValidator)
	messageHandler.RegisterRoutes(mux)

	userHandler := rest.NewUserHandler(userService, authService, appValidator)
	userHandler.RegisterRoutes(mux)

	adminHandler := rest.NewAdminHandler(userService, authService, appValidator)
	adminHandler.RegisterRoutes(mux)

	newsHandler := rest.NewNewsHandler(newsService, userService, authService, appValidator)
	newsHandler.RegisterRoutes(mux)

	// Swagger
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "openapi.yaml")
	})
	mux.Handle("GET /swagger/", httpSwagger.Handler(httpSwagger.URL("/openapi.yaml")))
	mux.HandleFunc("GET /swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})

	slog.Info("Старт приложения")
	slog.Info("Swagger: http://localhost:8080/swagger/")

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}

}
