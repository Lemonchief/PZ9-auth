package main

import (
	"example.com/pz9-auth/internal/http/handlers"
	"example.com/pz9-auth/internal/platform/config"
	"example.com/pz9-auth/internal/repo"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"time"
)

func main() {
	cfg, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	db, e := repo.Open(cfg.DBDSN)
	if e != nil {
		log.Fatal(e)
	}
	sqlDB, e := db.DB()
	if e != nil {
		log.Fatal(e)
	}
	defer sqlDB.Close()
	users := repo.NewUserRepo(db)
	if e = users.AutoMigrate(); e != nil {
		log.Fatal(e)
	}
	h := &handlers.AuthHandler{Users: users, BcryptCost: cfg.BcryptCost}
	r := chi.NewRouter()
	r.Post("/auth/register", h.Register)
	r.With(handlers.LoginLimit(5, 5*time.Minute)).Post("/auth/login", h.Login)
	log.Println("listening on", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, r))
}
