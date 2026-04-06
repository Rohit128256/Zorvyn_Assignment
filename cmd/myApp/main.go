package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"

	"zorvyn_assesment/internals/auth"
	"zorvyn_assesment/internals/database"
	"zorvyn_assesment/internals/handlers"
	"zorvyn_assesment/internals/middlewares"
	cache "zorvyn_assesment/internals/redis"
	"zorvyn_assesment/internals/routes"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	// load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found (continuing with environment variables)")
	}

	dbUser := os.Getenv("POSTGRES_USER")
	dbPass := os.Getenv("POSTGRES_PASSWORD")
	dbHost := os.Getenv("POSTGRES_HOST")
	dbName := os.Getenv("POSTGRES_DB")

	redisUrl := os.Getenv("REDIS_URL")
	jwtSecret := os.Getenv("JWT_SECRET")

	adminCode := os.Getenv("ADMIN_CODE")
	analystCode := os.Getenv("ANALYST_CODE")

	// postgres Database Configuration
	dbCredentials := url.UserPassword(dbUser, dbPass)
	dbUrl := fmt.Sprintf("postgres://%s@%s/%s", dbCredentials.String(), dbHost, dbName)

	dbPool, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()

	// verify database connection
	if err := dbPool.Ping(context.Background()); err != nil {
		log.Fatalf("Database ping failed: %v\n", err)
	}
	log.Println("Connected to PostgreSQL successfully")

	// redis Configuration
	redisOpts, err := redis.ParseURL(redisUrl)
	if err != nil {
		log.Fatalf("Failed to parse Redis URL: %v\n", err)
	}

	redisClient := redis.NewClient(redisOpts)
	defer redisClient.Close()

	// verify redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Redis ping failed: %v\n", err)
	}
	log.Println("Connected to Redis successfully")

	// initialize internal services
	dbStore := database.NewDbStore(dbPool)
	redisStore := cache.NewRedisDB(redisClient)
	jwtService := auth.NewJwt(jwtSecret)

	// initialize handlers
	authHandler := handlers.NewAuthHandler(dbStore, jwtService, redisStore, adminCode, analystCode)
	financeHandler := handlers.NewFinanceHandler(dbStore)
	userHandler := handlers.NewUserHandler(dbStore, redisStore)

	// initialize middlewares
	authMiddleware := middlewares.AuthMiddleware(dbStore, redisStore, jwtService)

	// setup gin router
	router := gin.Default()

	// wire up the routes
	routes.SetupRoutes(
		router,
		financeHandler,
		authHandler,
		userHandler,
		authMiddleware,
	)

	// start the server
	port := "8080"
	log.Printf("Starting server on port %s...\n", port)
	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}
