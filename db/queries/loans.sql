-- name: CreateLoan :exec
INSERT INTO loans (book_id, user_id, loan_date, return_date, status)
VALUES (?, ?, ?, ?, ?);

-- name: GetLoan :one
SELECT book_id, user_id, loan_date, return_date, status
FROM loans
WHERE book_id = ? AND user_id = ?;

-- name: GetActiveLoanByBookID :one
SELECT book_id, user_id, loan_date, return_date, status
FROM loans
WHERE book_id = ? AND status = 'borrowed'
LIMIT 1;

-- name: ListLoans :many
SELECT book_id, user_id, loan_date, return_date, status
FROM loans
ORDER BY book_id, user_id;

-- name: UpdateLoan :exec
UPDATE loans
SET loan_date = ?, return_date = ?, status = ?
WHERE book_id = ? AND user_id = ?;

-- name: DeleteLoan :exec
DELETE FROM loans WHERE book_id = ? AND user_id = ?;
