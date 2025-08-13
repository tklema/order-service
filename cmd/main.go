package main

import (
	"context"
	"fmt"
	"html/template"
	"order-service-go/internal/config"
	"order-service-go/internal/handler"
	"order-service-go/internal/kafka"
	"os"
	"os/signal"
	"time"

	"github.com/go-chi/chi/v5"

	"log"
	"net/http"

	"order-service-go/internal/cache"
	"order-service-go/internal/database"

	"order-service-go/internal/repository"

	_ "github.com/lib/pq"
)

// основные данные приложения
type Application struct {
	databaseField      *database.Database
	repositoryField    *repository.Repository
	serverField        *http.Server
	kafkaConsumerField *kafka.Consumer
}

// главная функция
func main() {

	app, err := setupApplication()
	if err != nil {
		log.Fatalf("Can not setup application: %v", err)
	}
	app.run()
	app.gracefulShutdown()

}

// запуск приложения
func (app *Application) run() {
	app.kafkaConsumerField.StartConsumer()

	go func() {
		log.Println("Starting server on port 8080")
		if err := app.serverField.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()
}

// завершение приложения
func (app *Application) gracefulShutdown() {
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt)
	<-done
	log.Println("Server is shutting down...")

	if err := app.kafkaConsumerField.Close(); err != nil {
		log.Printf("Kafka consumer close error: %v", err)
	}

	if err := app.databaseField.Close(); err != nil {
		log.Printf("Database close error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.serverField.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v\n", err)
	}

	log.Println("Server stopped")
}

// настройка приожения
func setupApplication() (*Application, error) {
	// загрузка конфига
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %v", err)
	}

	// инициализация бд
	db, err := initDb(cfg)
	if err != nil {
		return nil, fmt.Errorf("can not initialize database: %v", err)
	}
	// инициализация репозитория
	repositoryVar, err := initRepository(cfg, db)
	if err != nil {
		return nil, fmt.Errorf("can not initialize repository: %v", err)
	}
	// инициализация kafka (consumer)
	kafkaConsumer := initKafkaConsumer(cfg, repositoryVar)

	// настройка сервера
	serverVar := setupServer(cfg, repositoryVar)

	return &Application{
		databaseField:      db,
		repositoryField:    repositoryVar,
		kafkaConsumerField: kafkaConsumer,
		serverField:        serverVar,
	}, nil
}

// инициализация бд
func initDb(cfg *config.Config) (*database.Database, error) {
	db, err := database.InitDatabase(cfg.DatabaseHost, cfg.DatabasePort, cfg.DatabaseUser, cfg.DatabasePassword, cfg.DatabaseName, cfg.DatabaseSSLMode)
	if err != nil {
		return nil, err
	}
	log.Println("Successful connection with database")
	return db, nil
}

// инициализация репозитория
func initRepository(cfg *config.Config, db *database.Database) (*repository.Repository, error) {
	// создание кэша
	cacheVar := cache.NewCache(cfg.CacheCapacity)

	// создание репозитория (с кэшем и бд внутри)
	repositoryVar := repository.NewRepository(db, cacheVar, context.Background())
	if err := repositoryVar.RepairCache(); err != nil {
		return nil, fmt.Errorf("can not repair cache:  %v", err)
	}
	return repositoryVar, nil
}

// инициализация kafka (consumer)
func initKafkaConsumer(cfg *config.Config, repositoryVar *repository.Repository) *kafka.Consumer {
	return kafka.NewConsumer(
		[]string{cfg.KafkaBroker},
		cfg.KafkaTopic,
		cfg.KafkaGroupID,
		repositoryVar,
	)
}

// настройка сервера
func setupServer(cfg *config.Config, repositoryVar *repository.Repository) *http.Server {
	// создание роутера
	r := chi.NewRouter()

	// создание хэндлера
	handlerVar := handler.NewHandler(repositoryVar)

	// подключение к эндпоинту
	r.Get("/order/{order_uid}", handlerVar.GetOrder)

	// подгрузка html страницы
	var tpl = template.Must(template.ParseFiles("frontend/templates/index.html"))
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if err := tpl.Execute(w, nil); err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	})

	// подгрузка статических файлов страницы (css + js)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("frontend/static"))))

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: r,
	}

	return srv
}
