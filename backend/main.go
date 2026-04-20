package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go-observe4/backend/handlers"

	"go-observe4/backend/middleware"

)

func main() {
	ctx := context.Background()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))


	m := middleware.NewMetrics("go_observe4")
	router.Use(m.Instrument())
	router.GET("/metrics", m.Handler())

	mp, err := middleware.InitOTelMetrics(ctx, "go-observe4")
	if err != nil {
		log.Printf("Warning: failed to initialize OTel metrics: %v", err)
	} else {
		m.RegisterOTelMetrics()
		defer func() {
			if err := mp.Shutdown(context.Background()); err != nil {
				log.Printf("OTel shutdown error: %v", err)
			}
		}()
	}


	router.GET("/health", handlers.Health("go-observe4"))
	router.GET("/ready", handlers.Ready("go-observe4"))
	router.GET("/api/v1/health", handlers.Health("go-observe4"))

	v1 := router.Group("/api/v1")
	{
		v1.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"service": "go-observe4", "version": "1.0.0"})
		})
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.Printf("go-observe4 starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown:", err)
	}
	log.Println("server exited")
}
