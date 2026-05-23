package cli

import (
	"flag"
	"fmt"

	"go-workshop/go_prj/internal/domain"
	"go-workshop/go_prj/internal/usecase"
)

type Handler struct {
	books *usecase.BookService
}

func NewHandler(books *usecase.BookService) *Handler {
	return &Handler{books: books}
}

func (h *Handler) Run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: bookcli <add|list|get|update|remove> [flags]")
	}

	switch args[0] {
	case "add":
		return h.runAdd(args[1:])
	case "list":
		return h.runList()
	case "get":
		return h.runGet(args[1:])
	case "update":
		return h.runUpdate(args[1:])
	case "remove":
		return h.runRemove(args[1:])
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func (h *Handler) runAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	id := fs.String("id", "", "book id")
	title := fs.String("title", "", "book title")
	authorID := fs.String("author-id", "1", "author id")
	authorName := fs.String("author", "", "author name")
	year := fs.Int("year", 0, "publication year")
	score := fs.Int("score", 0, "score 0-5")
	statusStr := fs.String("status", "not_read", "read|reading|not_read")
	if err := fs.Parse(args); err != nil {
		return err
	}

	status, err := domain.ParseStatus(*statusStr)
	if err != nil {
		return err
	}

	book, err := h.books.Create(usecase.CreateBookInput{
		ID:         *id,
		Title:      *title,
		AuthorID:   *authorID,
		AuthorName: *authorName,
		Status:     status,
		Year:       *year,
		Score:      *score,
	})
	if err != nil {
		return err
	}

	fmt.Println(FormatBook(book))
	return nil
}

func (h *Handler) runList() error {
	books, err := h.books.List()
	if err != nil {
		return err
	}
	fmt.Println(FormatBooks(books))
	return nil
}

func (h *Handler) runGet(args []string) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	id := fs.String("id", "", "book id")
	if err := fs.Parse(args); err != nil {
		return err
	}

	book, err := h.books.Get(*id)
	if err != nil {
		return err
	}
	fmt.Println(FormatBook(book))
	return nil
}

func (h *Handler) runUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	id := fs.String("id", "", "book id")
	title := fs.String("title", "", "new title")
	score := fs.Int("score", -1, "new score 0-5")
	statusStr := fs.String("status", "", "read|reading|not_read")
	if err := fs.Parse(args); err != nil {
		return err
	}

	in := usecase.UpdateBookInput{ID: *id}
	if *title != "" {
		in.Title = title
	}
	if *score >= 0 {
		in.Score = score
	}
	if *statusStr != "" {
		status, err := domain.ParseStatus(*statusStr)
		if err != nil {
			return err
		}
		in.Status = &status
	}

	book, err := h.books.Update(in)
	if err != nil {
		return err
	}
	fmt.Println(FormatBook(book))
	return nil
}

func (h *Handler) runRemove(args []string) error {
	fs := flag.NewFlagSet("remove", flag.ContinueOnError)
	id := fs.String("id", "", "book id")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return h.books.Delete(*id)
}
