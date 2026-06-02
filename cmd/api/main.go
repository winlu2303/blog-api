package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"blog-api/internal/handler"
	"blog-api/internal/middleware"
	"blog-api/internal/migration"
	"blog-api/internal/repository"
	"blog-api/internal/service"
	"blog-api/pkg/config"
	"blog-api/pkg/jwt"

	_ "github.com/lib/pq"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()
	log.Println("Конфигурация загружена")

	// Подключаемся к базе данных
	db, err := sql.Open("postgres", cfg.GetDBConnectionString())
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		log.Fatal("БД недоступна:", err)
	}
	log.Println("Подключение к PostgreSQL установлено")

	// Выполняем миграции
	if err := migration.RunMigrations(db); err != nil {
		log.Fatal("Ошибка выполнения миграций:", err)
	}

	// Инициализируем репозитории
	userRepo := repository.NewUserRepository(db)
	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	// Инициализируем JWT генератор
	jwtGenerator := jwt.NewGenerator(cfg.JWTSecret, cfg.JWTExpiry)

	// Инициализируем сервисы
	userService := service.NewUserService(userRepo, jwtGenerator)
	postService := service.NewPostService(postRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, postRepo, userRepo)

	// Инициализируем хендлеры
	authHandler := handler.NewAuthHandler(userService)
	postHandler := handler.NewPostHandler(postService)
	commentHandler := handler.NewCommentHandler(commentService)

	// Настраиваем маршруты
	router := mux.NewRouter()

	// Добавляем глобальные middleware
	router.Use(middleware.RecoveryMiddleware)
	router.Use(middleware.JSONContentTypeMiddleware)
	router.Use(middleware.LoggingMiddleware)

	// Публичные маршруты
	router.HandleFunc("/api/health", handler.HealthHandler).Methods("GET")
	router.HandleFunc("/api/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/api/login", authHandler.Login).Methods("POST")

	// Публичные маршруты для постов
	router.HandleFunc("/api/posts", postHandler.GetAllPosts).Methods("GET")
	router.HandleFunc("/api/posts/{id}", postHandler.GetPost).Methods("GET")

	// Публичные маршруты для комментариев
	router.HandleFunc("/api/posts/{postId}/comments", commentHandler.GetCommentsByPost).Methods("GET")

	// Защищённые маршруты для постов (требуют JWT)
	router.HandleFunc("/api/posts", jwtGenerator.AuthMiddleware(postHandler.CreatePost)).Methods("POST")
	router.HandleFunc("/api/posts/{id}", jwtGenerator.AuthMiddleware(postHandler.UpdatePost)).Methods("PUT")
	router.HandleFunc("/api/posts/{id}", jwtGenerator.AuthMiddleware(postHandler.DeletePost)).Methods("DELETE")

	// Защищённые маршруты для комментариев
	router.HandleFunc("/api/posts/{postId}/comments", jwtGenerator.AuthMiddleware(commentHandler.CreateComment)).Methods("POST")

	// Запускаем сервер
	addr := ":" + cfg.ServerPort
	log.Printf("Сервер запущен на http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, router))
}
