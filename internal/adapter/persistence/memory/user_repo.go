package memory

import "go-workshop/go_prj/internal/domain"

type UserRepo struct {
	users map[string]domain.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{
		users: make(map[string]domain.User),
	}
}

func (r *UserRepo) Save(user domain.User) error {
	r.users[user.UUID()] = user
	return nil
}

func (r *UserRepo) FindByID(id string) (domain.User, error) {
	user, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, nil
}
