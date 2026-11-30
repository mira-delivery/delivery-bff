package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func main() {

	srv := http.Server{
		Addr:              os.Getenv("HTTP_ADDR"),
		ReadHeaderTimeout: 5 * time.Second,
	}
	
	slog.Info("server started listening", "port",os.Getenv("HTTP_ADDR"))
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server didn't start", "err", err)
	}
}
