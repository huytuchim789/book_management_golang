package usecase

import (
	"fmt"
	"sort"

	"go-workshop/go_prj/internal/domain"
)

type CreateBookInput struct {
	ID, Title, AuthorID, AuthorName string
	Status                          domain.Status
	Year, Score                     int
}

type UpdateBookInput struct {
	ID     string
	Title  *string
	Score  *int
	Status *domain.Status
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) Create(in CreateBookInput) (domain.Book, error) {
	author, err := domain.NewAuthor(in.AuthorID, in.AuthorName)
	if err != nil {
		return domain.Book{}, fmt.Errorf("author: %w", err)
	}

	book, err := domain.NewBook(in.ID, in.Title, in.Status, author, in.Year, in.Score)
	if err != nil {
		return domain.Book{}, fmt.Errorf("book: %w", err)
	}

	if err := s.repo.Save(book); err != nil {
		return domain.Book{}, fmt.Errorf("save: %w", err)
	}
	return book, nil
}

func (s *BookService) Get(id string) (domain.Book, error) {
	book, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Book{}, fmt.Errorf("get: %w", err)
	}
	return book, nil
}

func (s *BookService) List() ([]domain.Book, error) {
	books, err := s.repo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	sort.Slice(books, func(i, j int) bool {
		return books[i].Title() < books[j].Title()
	})
	return books, nil
}

func (s *BookService) Update(in UpdateBookInput) (domain.Book, error) {
	book, err := s.repo.FindByID(in.ID)
	if err != nil {
		return domain.Book{}, fmt.Errorf("find: %w", err)
	}

	if in.Title != nil {
		book, err = book.WithTitle(*in.Title)
		if err != nil {
			return domain.Book{}, err
		}
	}
	if in.Score != nil {
		book, err = book.WithScore(*in.Score)
		if err != nil {
			return domain.Book{}, err
		}
	}
	if in.Status != nil {
		book, err = book.WithStatus(*in.Status)
		if err != nil {
			return domain.Book{}, err
		}
	}

	if err := s.repo.Update(in.ID, book); err != nil {
		return domain.Book{}, fmt.Errorf("update: %w", err)
	}
	return book, nil
}

func (s *BookService) Delete(id string) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}

func (s *BookService) IsAvailable(id string) (bool, error) {
	book, err := s.repo.FindByID(id)
	if err != nil {
		return false, fmt.Errorf("find: %w", err)
	}
	status, err := domain.ParseStatus(string(book.Status()))
	if err != nil {
		return false, fmt.Errorf("parse status: %w", err)
	}
	if status == domain.StatusReading {
		return false, nil
	}
	return true, nil
}
