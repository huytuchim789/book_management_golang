package domain

type Author struct {
	id   string
	name string
}

func NewAuthor(id, name string) (Author, error) {
	if id == "" {
		return Author{}, ErrEmptyID
	}
	if name == "" {
		return Author{}, ErrEmptyAuthorName
	}
	return Author{id: id, name: name}, nil
}

func (a Author) ID() string   { return a.id }
func (a Author) Name() string { return a.name }
