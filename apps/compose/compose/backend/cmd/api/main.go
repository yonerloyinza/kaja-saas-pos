package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kaja-backend/internal/config"
	"kaja-backend/internal/database"
	"kaja-backend/internal/routing"
)

// @title Kaja POS SaaS API
// @version 1.0.0
// @description Sistema Contable y POS SaaS Offline-First con P2P Local
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://kaja.xprad.com
// @contact.email support@kaja.xprad.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0

func main() {
	// Cargar configuración
	cfg := config.Load()

	// Conectar a base de datos
	db, err := database.Initialize(cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("Fallo al conectar a la base de datos: %v", err)
	}
	defer db.Close()

	// Configurar timeouts y contexto
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Ejecutar migraciones automáticas
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Fallo al ejecutar migraciones: %v", err)
	}

	// Configurar enrutamiento y handlers
	router := routing.Setup(db, cfg)

	// Crear servidor HTTP
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Iniciar servidor en goroutine
	go func() {
		fmt.Printf("🚀 Servidor Kaja Backend iniciando en el puerto %s\n", cfg.ServerPort)
		fmt.Printf("🌐 Disponible en: http://kaja.xprad.com\n")
		fmt.Printf("📚 Documentación Swagger: http://kaja.xprad.com/swagger/index.html\n")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error al iniciar el servidor: %v", err)
		}
	}()

	// Manejar señales de shutdown gracefully
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("\n🛑 Recibida señal de shutdown..."

	// Crear contexto con timeout para shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// Shutdown del servidor
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error durante el shutdown del servidor: %v", err)
	}

	fmt.Println("✅ Servidor Gracefully shutdown completado")
}

init() {
	// Inicializar logger
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("🔧 Inicializando aplicación Kaja Backend...")
}