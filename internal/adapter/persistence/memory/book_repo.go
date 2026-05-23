package memory

import "go-workshop/go_prj/internal/domain"

type BookRepo struct {
	books map[string]domain.Book
}

func NewBookRepo() *BookRepo {
	return &BookRepo{
		books: make(map[string]domain.Book),
	}
}

func (r *BookRepo) Save(book domain.Book) error {
	if _, ok := r.books[book.ID()]; ok {
		return domain.ErrBookAlreadyExists
	}
	r.books[book.ID()] = book
	return nil
}

func (r *BookRepo) FindByID(id string) (domain.Book, error) {
	book, ok := r.books[id]
	if !ok {
		return domain.Book{}, domain.ErrBookNotFound
	}
	return book, nil
}

func (r *BookRepo) FindAll() ([]domain.Book, error) {
	out := make([]domain.Book, 0, len(r.books))
	for _, book := range r.books {
		out = append(out, book)
	}
	return out, nil
}

func (r *BookRepo) Update(id string, book domain.Book) error {
	if _, ok := r.books[id]; !ok {
		return domain.ErrBookNotFound
	}
	r.books[id] = book
	return nil
}

func (r *BookRepo) Delete(id string) error {
	if _, ok := r.books[id]; !ok {
		return domain.ErrBookNotFound
	}
	delete(r.books, id)
	return nil
}
