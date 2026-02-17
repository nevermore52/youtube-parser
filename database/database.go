package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func New(databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return &DB{Pool: pool}, nil
}

func (db *DB) Close() {
	db.Pool.Close()
}

func (db *DB) InitSchema(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS channels (
		id SERIAL PRIMARY KEY,
		channel_id VARCHAR(255) UNIQUE NOT NULL,
		channel_name VARCHAR(500) NOT NULL,
		channel_url VARCHAR(500) NOT NULL,
		description TEXT,
		subscriber_count BIGINT,
		video_count BIGINT,
		country VARCHAR(100),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS contacts (
		id SERIAL PRIMARY KEY,
		channel_id INTEGER REFERENCES channels(id) ON DELETE CASCADE,
		email VARCHAR(255),
		website VARCHAR(500),
		twitter VARCHAR(255),
		instagram VARCHAR(255),
		facebook VARCHAR(255),
		telegram VARCHAR(255),
		other_links TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS search_queries (
		id SERIAL PRIMARY KEY,
		query TEXT NOT NULL,
		channels_found INTEGER DEFAULT 0,
		emails_found INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_channels_channel_id ON channels(channel_id);
	CREATE INDEX IF NOT EXISTS idx_contacts_email ON contacts(email);
	CREATE INDEX IF NOT EXISTS idx_contacts_channel_id ON contacts(channel_id);
	`

	_, err := db.Pool.Exec(ctx, schema)
	return err
}
