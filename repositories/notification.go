package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/dgyurics/marketly/types"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification *types.Notification) error
	CreateMessage(ctx context.Context, message *types.Message) error
	GetNotificationByID(ctx context.Context, ID string) (types.Notification, error)
	GetNotificationByIDAndUser(ctx context.Context, ID string, userID string) (types.Notification, error)
	GetNotifications(ctx context.Context, userID string) ([]types.Notification, error)
	RemoveNotification(ctx context.Context, id, userID string) error
}

type notificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) CreateNotification(ctx context.Context, notification *types.Notification) error {
	query := `
		INSERT INTO notifications (id, type, subject, recipient_id)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.ExecContext(ctx, query,
		notification.ID,
		notification.Type,
		notification.Subject,
		notification.RecipientID,
	)
	return err
}

func (r *notificationRepository) CreateMessage(ctx context.Context, message *types.Message) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var createdAt time.Time
	query := `
		INSERT INTO messages (id, sender_id, notification_id, body)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`
	err = tx.QueryRowContext(ctx, query,
		message.ID,
		message.SenderID,
		message.NotificationID,
		message.Body).Scan(&createdAt)
	if err != nil {
		return err
	}

	query = `
		UPDATE notifications
		SET updated_at = $1
		WHERE id = $2
	`
	_, err = tx.ExecContext(ctx, query, createdAt, message.NotificationID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *notificationRepository) GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error) {
	var notification types.Notification

	// Get notification details
	query := `
		SELECT id, type, subject, recipient_id, recipient_last_read_at, updated_at, created_at
		FROM notifications
		WHERE id = $1
	`
	err := r.db.QueryRowContext(ctx, query, notificationID).Scan(
		&notification.ID, &notification.Type, &notification.Subject,
		&notification.RecipientID, &notification.RecipientLastReadAt, &notification.UpdatedAt, &notification.CreatedAt)
	if err == sql.ErrNoRows {
		return notification, types.ErrNotFound
	}
	if err != nil {
		return notification, err
	}

	// Get messages for notification
	query = `
		SELECT id, sender_id, notification_id, body, created_at
		FROM messages
		WHERE notification_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, notificationID)
	if err != nil {
		return notification, err
	}
	defer rows.Close()

	notification.Messages = []types.Message{}
	for rows.Next() {
		var msg types.Message
		if err = rows.Scan(&msg.ID, &msg.SenderID, &msg.NotificationID, &msg.Body, &msg.CreatedAt); err != nil {
			return notification, err
		}
		notification.Messages = append(notification.Messages, msg)
	}

	return notification, nil
}

func (r *notificationRepository) GetNotificationByIDAndUser(ctx context.Context, notificationID string, userID string) (types.Notification, error) {
	var notification types.Notification
	// Update recipient last read timestamp + return notification details
	query := `
		UPDATE notifications
		SET recipient_last_read_at = NOW()
		WHERE id = $1 AND recipient_id = $2
		RETURNING id, type, subject, recipient_id, recipient_last_read_at, updated_at, created_at
	`
	err := r.db.QueryRowContext(ctx, query, notificationID, userID).Scan(
		&notification.ID, &notification.Type, &notification.Subject,
		&notification.RecipientID, &notification.RecipientLastReadAt, &notification.UpdatedAt, &notification.CreatedAt)
	if err == sql.ErrNoRows {
		return notification, types.ErrNotFound
	}
	if err != nil {
		return notification, err
	}

	// Get messages for notification
	query = `
		SELECT id, sender_id, notification_id, body, created_at
		FROM messages
		WHERE notification_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, notificationID)
	if err != nil {
		return notification, err
	}
	defer rows.Close()

	notification.Messages = []types.Message{}
	for rows.Next() {
		var msg types.Message
		if err = rows.Scan(&msg.ID, &msg.SenderID, &msg.NotificationID, &msg.Body, &msg.CreatedAt); err != nil {
			return notification, err
		}
		notification.Messages = append(notification.Messages, msg)
	}

	return notification, nil
}

func (r *notificationRepository) GetNotifications(ctx context.Context, userID string) ([]types.Notification, error) {
	notifications := []types.Notification{}
	query := `
		SELECT id, type, subject, recipient_id, recipient_last_read_at, updated_at, created_at
		FROM notifications
		WHERE recipient_id = $1
		ORDER BY updated_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return notifications, err
	}
	defer rows.Close()

	for rows.Next() {
		var notification types.Notification
		if err := rows.Scan(
			&notification.ID,
			&notification.Type,
			&notification.Subject,
			&notification.RecipientID,
			&notification.RecipientLastReadAt,
			&notification.UpdatedAt,
			&notification.CreatedAt,
		); err != nil {
			return notifications, err
		}
		notifications = append(notifications, notification)
	}

	return notifications, nil
}

func (r *notificationRepository) RemoveNotification(ctx context.Context, id, userID string) error {
	query := `DELETE FROM notifications WHERE id = $1 AND recipient_id = $2`
	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}
	// lib/pq always returns nil error for RowsAffected()
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return types.ErrNotFound
	}
	return nil
}
