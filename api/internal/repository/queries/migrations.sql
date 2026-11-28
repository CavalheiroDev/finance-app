-- name: FindAppliedMigration :one
SELECT version FROM schema_migrations
WHERE version = sqlc.arg(version);

-- name: RecordMigration :exec
INSERT INTO schema_migrations (version) VALUES (sqlc.arg(version));
