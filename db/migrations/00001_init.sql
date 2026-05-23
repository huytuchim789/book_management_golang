-- +goose Up
CREATE TABLE books (
    id          TEXT PRIMARY KEY,
    title       TEXT NOT NULL,
    author_id   TEXT NOT NULL,
    author_name TEXT NOT NULL,
    status      TEXT NOT NULL CHECK (status IN ('read', 'reading', 'not_read')),
    year        INTEGER NOT NULL,
    score       INTEGER NOT NULL CHECK (score >= 0 AND score <= 5)
);

CREATE TABLE users (
    id TEXT PRIMARY KEY
);

CREATE TABLE loans (
    book_id     TEXT NOT NULL,
    user_id     TEXT NOT NULL,
    loan_date   TEXT NOT NULL,
    return_date TEXT NOT NULL,
    status      TEXT NOT NULL CHECK (status IN ('pending', 'borrowed', 'returned')),
    PRIMARY KEY (book_id, user_id),
    FOREIGN KEY (book_id) REFERENCES books(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_loans_book_status ON loans(book_id, status);

-- +goose Down
DROP INDEX IF EXISTS idx_loans_book_status;
DROP TABLE IF EXISTS loans;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS books;
