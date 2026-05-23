package main

import (
	"fmt"
	"log"
	"os"

	"go-workshop/go_prj/internal/adapter/cli"
	"go-workshop/go_prj/internal/adapter/persistence/memory"
	"go-workshop/go_prj/internal/adapter/tui"
	"go-workshop/go_prj/internal/domain"
	"go-workshop/go_prj/internal/usecase"
)

func main() {
	bookRepo := memory.NewBookRepo()
	loanRepo := memory.NewLoanRepo()
	userRepo := memory.NewUserRepo()

	books := usecase.NewBookService(bookRepo)
	users := usecase.NewUserService(userRepo, loanRepo, bookRepo, nil)

	seedDemo(books, users)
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

func seedDemo(books *usecase.BookService, users *usecase.UserService) {
	author, err := domain.NewAuthor("1", "George Orwell")
	if err != nil {
		return
	}
	_, _ = books.Create(usecase.CreateBookInput{
		ID:         "1",
		Title:      "1984",
		AuthorID:   author.ID(),
		AuthorName: author.Name(),
		Status:     domain.StatusRead,
		Year:       1949,
		Score:      5,
	})
	_, _ = books.Create(usecase.CreateBookInput{
		ID:         "2",
		Title:      "The Great Gatsby",
		AuthorID:   "2",
		AuthorName: "F. Scott Fitzgerald",
		Status:     domain.StatusReading,
		Year:       1925,
		Score:      4,
	})
	_, _ = books.Create(usecase.CreateBookInput{
		ID:         "3",
		Title:      "Clean Code",
		AuthorID:   "3",
		AuthorName: "Robert Martin",
		Status:     domain.StatusRead,
		Year:       2008,
		Score:      5,
	})
	_, _ = users.RegisterUser("alice")
	_, _ = users.RegisterUser("bob")
}
