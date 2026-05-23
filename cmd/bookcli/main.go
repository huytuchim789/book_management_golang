package main

import (
	"log"
	"os"

	"go-workshop/go_prj/internal/adapter/cli"
	"go-workshop/go_prj/internal/adapter/persistence/memory"
	"go-workshop/go_prj/internal/adapter/tui"
	"go-workshop/go_prj/internal/domain"
	"go-workshop/go_prj/internal/usecase"
)

func main() {
	repo := memory.NewBookRepo()
	books := usecase.NewBookService(repo)
	seedDemo(books)

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--cli" {
		handler := cli.NewHandler(books)
		if err := handler.Run(args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	if err := tui.Run(books); err != nil {
		log.Fatal(err)
	}
}

func seedDemo(books *usecase.BookService) {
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
}
