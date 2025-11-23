package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/untrik/Avito-tech-internship/config"
	"github.com/untrik/Avito-tech-internship/internal/handlers"
	"github.com/untrik/Avito-tech-internship/internal/repository/postgres"
	"github.com/untrik/Avito-tech-internship/internal/repository/postgres/transaction"
	"github.com/untrik/Avito-tech-internship/internal/services"
)

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:8083")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	ctx := context.Background()

	cfg := config.MustLoad()

	dbConn, err := postgres.NewPostgresDB(ctx, *cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer dbConn.Close()

	txManager := transaction.NewTxManager(dbConn)

	prRepo := postgres.NewPullRequestRepo(dbConn)
	userRepo := postgres.NewUserRepo(dbConn)
	teamRepo := postgres.NewTeamRepo(dbConn)

	prService := services.NewPullRequestService(prRepo, userRepo, teamRepo)
	userService := services.NewUserService(userRepo)
	teamService := services.NewTeamService(teamRepo, userRepo, txManager)

	prHandler := handlers.NewPullRequestHandler(prService)
	teamHandler := handlers.NewTeamHandler(teamService)
	userHandler := handlers.NewUserHandler(userService)

	mux := http.NewServeMux()

	mux.HandleFunc("/pullRequest/create", prHandler.Create)
	mux.HandleFunc("/pullRequest/merge", prHandler.Merge)
	mux.HandleFunc("/pullRequest/reassign", prHandler.Reassign)

	mux.HandleFunc("/team/add", teamHandler.Add)
	mux.HandleFunc("/team/get", teamHandler.Get)

	mux.HandleFunc("/users/setIsActive", userHandler.SetIsActive)
	mux.HandleFunc("/users/getReview", userHandler.GetReviews)
	handler := cors(mux)
	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("listening on %s", cfg.HTTPServer.Address)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
