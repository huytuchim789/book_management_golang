package domain

type Book struct {
	id     string
	title  string
	status Status
	author Author
	year   int
	score  int
}

func NewBook(id, title string, status Status, author Author, year, score int) (Book, error) {
	if id == "" {
		return Book{}, ErrEmptyID
	}
	if title == "" {
		return Book{}, ErrEmptyTitle
	}
	if score < 0 || score > 5 {
		return Book{}, ErrInvalidScore
	}
	return Book{
		id:     id,
		title:  title,
		status: status,
		author: author,
		year:   year,
		score:  score,
	}, nil
}

func (b Book) ID() string     { return b.id }
func (b Book) Title() string  { return b.title }
func (b Book) Status() Status { return b.status }
func (b Book) Author() Author { return b.author }
func (b Book) Year() int      { return b.year }
func (b Book) Score() int     { return b.score }

func (b Book) WithTitle(title string) (Book, error) {
	if title == "" {
		return Book{}, ErrEmptyTitle
	}
	b.title = title
	return b, nil
}

func (b Book) WithScore(score int) (Book, error) {
	if score < 0 || score > 5 {
		return Book{}, ErrInvalidScore
	}
	b.score = score
	return b, nil
}

func (b Book) WithStatus(status Status) (Book, error) {
	if _, err := ParseStatus(string(status)); err != nil {
		return Book{}, err
	}
	b.status = status
	return b, nil
}

func (b Book) CanLend() bool {
	return b.status == StatusRead
}
