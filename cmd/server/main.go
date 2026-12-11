package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/Wappromain/roux-photo-wall/internal/api"
	"github.com/Wappromain/roux-photo-wall/internal/photos"
	"github.com/Wappromain/roux-photo-wall/web"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var store photos.Store
	if os.Getenv("STORE") == "dynamo" {
		cfg, err := config.LoadDefaultConfig(context.Background())
		if err != nil {
			logger.Error("aws config failed", "error", err)
			os.Exit(1)
		}
		table := env("DYNAMO_TABLE", "roux-photos")
		store = photos.NewDynamoStore(dynamodb.NewFromConfig(cfg), table)
		logger.Info("using DynamoDB store", "table", table)
		if os.Getenv("SEED") == "true" {
			seedLocal(store, logger)
		}
	} else {
		store = photos.NewMemoryStore()
		seedLocal(store, logger)
	}

	theme := api.ThemeConfig{
		Key:   env("THEME_KEY", "christmas"),
		Label: env("THEME_LABEL", "Christmas"),
	}
	apiServer := api.NewServer(store, theme, logger)

	mux := http.NewServeMux()
	mux.Handle("/api/", apiServer)
	mux.Handle("GET /healthz", apiServer)
	mux.Handle("GET /images/", imageHandler(os.Getenv("IMAGE_BASE_URL")))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(web.IndexHTML)
	})

	addr := ":" + env("PORT", "8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.LogRequests(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("server starting", "addr", addr, "theme", theme.Key)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// imageHandler serves images from ./images locally,
// or redirects to S3 when IMAGE_BASE_URL is set (Step 6).
func imageHandler(baseURL string) http.Handler {
	if baseURL == "" {
		return http.StripPrefix("/images/", http.FileServer(http.Dir("images")))
	}
	base := strings.TrimSuffix(baseURL, "/")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/images/")
		http.Redirect(w, r, base+"/"+key, http.StatusFound)
	})
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
