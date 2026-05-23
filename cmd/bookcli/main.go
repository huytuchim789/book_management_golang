package main

import (
	"fmt"
	"log"

	"go-workshop/go_prj/internal/adapter/persistence/sqlite"
	"go-workshop/go_prj/internal/adapter/tui"
	"go-workshop/go_prj/internal/config"
	"go-workshop/go_prj/internal/domain"
	"go-workshop/go_prj/internal/usecase"
)

func main() {
	config.Load()

	db, err := sqlite.Open(config.DBPath())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	bookRepo := sqlite.NewBookRepo(db)
	loanRepo := sqlite.NewLoanRepo(db)
	userRepo := sqlite.NewUserRepo(db)
	loanBookTx := sqlite.NewLoanBookTx(db)
	clock := usecase.RealClock{}
	books := usecase.NewBookService(bookRepo)

	users := usecase.NewUserService(userRepo, loanRepo, loanBookTx, bookRepo, clock)

	sessionUserID := startSession(users)

	if err := tui.Run(books, users, sessionUserID); err != nil {
		log.Fatal(err)
	}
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
