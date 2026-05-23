package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"go-workshop/go_prj/internal/adapter/persistence/sqlite/sqlcgen"
	"go-workshop/go_prj/internal/domain"
)

type BookRepo struct {
	q *sqlcgen.Queries
}

func NewBookRepo(db *sql.DB) *BookRepo {
	return &BookRepo{q: sqlcgen.New(db)}
}

func (r *BookRepo) Save(book domain.Book) error {
	err := r.q.CreateBook(context.Background(), sqlcgen.CreateBookParams{
		ID:         book.ID(),
		Title:      book.Title(),
		AuthorID:   book.Author().ID(),
		AuthorName: book.Author().Name(),
		Status:     string(book.Status()),
		Year:       int64(book.Year()),
		Score:      int64(book.Score()),
	})
	if isUniqueViolation(err) {
		return domain.ErrBookAlreadyExists
	}
	return err
}

func (r *BookRepo) FindByID(id string) (domain.Book, error) {
	row, err := r.q.GetBook(context.Background(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Book{}, domain.ErrBookNotFound
	}
	if err != nil {
		return domain.Book{}, err
	}
	return toDomainBook(row)
}

func (r *BookRepo) FindAll() ([]domain.Book, error) {
	rows, err := r.q.ListBooks(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]domain.Book, 0, len(rows))
	for _, row := range rows {
		book, err := toDomainBook(row)
		if err != nil {
			return nil, err
		}
		out = append(out, book)
	}
	return out, nil
}

func (r *BookRepo) Update(id string, book domain.Book) error {
	if _, err := r.FindByID(id); err != nil {
		return err
	}
	return r.q.UpdateBook(context.Background(), sqlcgen.UpdateBookParams{
		ID:         id,
		Title:      book.Title(),
		AuthorID:   book.Author().ID(),
		AuthorName: book.Author().Name(),
		Status:     string(book.Status()),
		Year:       int64(book.Year()),
		Score:      int64(book.Score()),
	})
}

func (r *BookRepo) Delete(id string) error {
	if _, err := r.FindByID(id); err != nil {
		return err
	}
	return r.q.DeleteBook(context.Background(), id)
}

func toDomainBook(row sqlcgen.Book) (domain.Book, error) {
	author, err := domain.NewAuthor(row.AuthorID, row.AuthorName)
	if err != nil {
		return domain.Book{}, err
	}
	status, err := domain.ParseStatus(row.Status)
	if err != nil {
		return domain.Book{}, err
	}
	return domain.NewBook(row.ID, row.Title, status, author, int(row.Year), int(row.Score))
}
