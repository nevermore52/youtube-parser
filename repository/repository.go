package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"youtube-parser/models"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) SaveChannel(ctx context.Context, channel *models.Channel) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO channels (channel_id, channel_name, channel_url, description, subscriber_count, video_count, country)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (channel_id) DO UPDATE SET
			channel_name = EXCLUDED.channel_name,
			description = EXCLUDED.description,
			subscriber_count = EXCLUDED.subscriber_count,
			video_count = EXCLUDED.video_count,
			country = EXCLUDED.country,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`, channel.ChannelID, channel.ChannelName, channel.ChannelURL, channel.Description,
		channel.SubscriberCount, channel.VideoCount, channel.Country).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("failed to save channel: %w", err)
	}
	return id, nil
}

func (r *Repository) SaveContact(ctx context.Context, contact *models.Contact) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO contacts (channel_id, email, website, twitter, instagram, facebook, telegram, other_links)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, contact.ChannelID, contact.Email, contact.Website, contact.Twitter,
		contact.Instagram, contact.Facebook, contact.Telegram, contact.OtherLinks)

	if err != nil {
		return fmt.Errorf("failed to save contact: %w", err)
	}
	return nil
}

func (r *Repository) SaveSearchQuery(ctx context.Context, query string, channelsFound, emailsFound int) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO search_queries (query, channels_found, emails_found)
		VALUES ($1, $2, $3)
	`, query, channelsFound, emailsFound)

	if err != nil {
		return fmt.Errorf("failed to save search query: %w", err)
	}
	return nil
}

func (r *Repository) GetAllChannelsWithContacts(ctx context.Context) ([]models.ChannelWithContacts, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.channel_id, c.channel_name, c.channel_url, c.description, 
			   c.subscriber_count, c.video_count, c.country, c.created_at, c.updated_at
		FROM channels c
		ORDER BY c.created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get channels: %w", err)
	}
	defer rows.Close()

	var result []models.ChannelWithContacts
	for rows.Next() {
		var ch models.Channel
		if err := rows.Scan(&ch.ID, &ch.ChannelID, &ch.ChannelName, &ch.ChannelURL,
			&ch.Description, &ch.SubscriberCount, &ch.VideoCount, &ch.Country,
			&ch.CreatedAt, &ch.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan channel: %w", err)
		}

		contacts, err := r.GetContactsByChannelID(ctx, ch.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, models.ChannelWithContacts{
			Channel:  ch,
			Contacts: contacts,
		})
	}

	return result, nil
}

func (r *Repository) GetContactsByChannelID(ctx context.Context, channelID int) ([]models.Contact, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, channel_id, email, website, twitter, instagram, facebook, telegram, other_links, created_at
		FROM contacts
		WHERE channel_id = $1
	`, channelID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts: %w", err)
	}
	defer rows.Close()

	var contacts []models.Contact
	for rows.Next() {
		var c models.Contact
		if err := rows.Scan(&c.ID, &c.ChannelID, &c.Email, &c.Website, &c.Twitter,
			&c.Instagram, &c.Facebook, &c.Telegram, &c.OtherLinks, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan contact: %w", err)
		}
		contacts = append(contacts, c)
	}

	return contacts, nil
}

func (r *Repository) GetChannelsWithEmails(ctx context.Context) ([]models.ChannelWithContacts, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT c.id, c.channel_id, c.channel_name, c.channel_url, c.description, 
			   c.subscriber_count, c.video_count, c.country, c.created_at, c.updated_at
		FROM channels c
		INNER JOIN contacts ct ON c.id = ct.channel_id
		WHERE ct.email IS NOT NULL AND ct.email != ''
		ORDER BY c.created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get channels with emails: %w", err)
	}
	defer rows.Close()

	var result []models.ChannelWithContacts
	for rows.Next() {
		var ch models.Channel
		if err := rows.Scan(&ch.ID, &ch.ChannelID, &ch.ChannelName, &ch.ChannelURL,
			&ch.Description, &ch.SubscriberCount, &ch.VideoCount, &ch.Country,
			&ch.CreatedAt, &ch.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan channel: %w", err)
		}

		contacts, err := r.GetContactsByChannelID(ctx, ch.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, models.ChannelWithContacts{
			Channel:  ch,
			Contacts: contacts,
		})
	}

	return result, nil
}
