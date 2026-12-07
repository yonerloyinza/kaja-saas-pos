package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kaja-backend/internal/config"
	"kaja-backend/internal/database"
	"kaja-backend/internal/routing"
)

func main() {
	cfg := config.Load()

	db, err := database.Initialize(cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("Fallo al conectar a la base de datos: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Fallo al obtener sql.DB: %v", err)
	}
	defer sqlDB.Close()

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Fallo al ejecutar migraciones: %v", err)
	}

	router := routing.Setup(db, cfg)

	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		fmt.Printf("🚀 Servidor Kaja Backend iniciando en el puerto %s\n", cfg.ServerPort)
		fmt.Printf("🌐 Disponible en: http://kaja.xprad.com\n")
		fmt.Printf("📚 Documentación Swagger: http://kaja.xprad.com/swagger/index.html\n")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error al iniciar el servidor: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("\n🛑 Recibida señal de shutdown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error durante el shutdown del servidor: %v", err)
	}

	fmt.Println("✅ Servidor Gracefully shutdown completado")
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("🔧 Inicializando aplicación Kaja Backend...")
}
