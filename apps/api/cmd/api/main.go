package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/domain-watcher/api/internal/database"
	"github.com/domain-watcher/api/internal/handler"
	"github.com/domain-watcher/api/internal/repo"

	_ "modernc.org/sqlite"
)

func main() {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "7080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "domain-watcher.db")
	}

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := database.Seed(db); err != nil {
		log.Fatalf("seed database: %v", err)
	}

	domainRepo := repo.NewDomainRepo(db)
	subdomainRepo := repo.NewSubdomainRepo(db)

	domainH := handler.NewDomainHandler(domainRepo, subdomainRepo)
	pingH := handler.NewPingHandler(subdomainRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /domains", domainH.List)
	mux.HandleFunc("GET /domains/{id}/records", domainH.Records)
	mux.HandleFunc("POST /records/{id}/ping", pingH.Ping)

	addr := ":" + port
	log.Printf("API listening on %s", addr)
	if err := http.ListenAndServe(addr, handler.CORS(mux)); err != nil {
		log.Fatal(err)
	}
}
