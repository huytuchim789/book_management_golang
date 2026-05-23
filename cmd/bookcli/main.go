package main

import (
	"fmt"
	"log"
	"os"

	"go-workshop/go_prj/internal/adapter/cli"
	"go-workshop/go_prj/internal/adapter/persistence/sqlite"
	"go-workshop/go_prj/internal/adapter/tui"
	"go-workshop/go_prj/internal/domain"
	"go-workshop/go_prj/internal/usecase"
)

func main() {
	dbPath := envOr("BOOKHUB_DB", "bookhub.db")

	db, err := sqlite.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	bookRepo := sqlite.NewBookRepo(db)
	loanRepo := sqlite.NewLoanRepo(db)
	userRepo := sqlite.NewUserRepo(db)

	books := usecase.NewBookService(bookRepo)
	users := usecase.NewUserService(userRepo, loanRepo, bookRepo, nil)

	sessionUserID := startSession(users)

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--cli" {
		handler := cli.NewHandler(books)
		if err := handler.Run(args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	if err := tui.Run(books, users, sessionUserID); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func startSession(users *usecase.UserService) string {
	user, err := domain.NewUser()
	if err != nil {
		log.Fatal(err)
	}
	if _, err := users.RegisterUser(user.UUID()); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Session user ID:", user.UUID())
	return user.UUID()
}
