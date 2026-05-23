package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"go-workshop/go_prj/internal/adapter/persistence/sqlite/sqlcgen"
	"go-workshop/go_prj/internal/domain"
)

type UserRepo struct {
	q *sqlcgen.Queries
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{q: sqlcgen.New(db)}
}

func (r *UserRepo) Save(user domain.User) error {
	err := r.q.CreateUser(context.Background(), user.UUID())
	if isUniqueViolation(err) {
		return domain.ErrUserAlreadyExists
	}
	return err
}

func (r *UserRepo) FindByID(id string) (domain.User, error) {
	userID, err := r.q.GetUser(context.Background(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return domain.NewUserWithID(userID)
}
