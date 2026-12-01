-- name: GetAlphabets :one
SELECT * FROM sqids_config;

-- name: SqidsConfigSet :exec
INSERT INTO sqids_config (alphabets)
SELECT $1
WHERE (SELECT COUNT(*) FROM sqids_config) = 0;