package repository

import (
	"context"
	"database/sql"
	"errors"

	"devtool/internal/db"
	"devtool/internal/domain"
)

func toDomainNotification(row db.Notification) domain.Notification {
	return domain.Notification{
		ID:            row.ID,
		Title:         row.Title,
		Message:       row.Message,
		Level:         row.Level,
		Category:      row.Category,
		ActionType:    row.ActionType,
		ActionPayload: row.ActionPayload,
		IsRead:        row.IsRead != 0,
		CreatedAt:     row.CreatedAt,
	}
}

func (r *SQLiteRepository) ListNotifications(ctx context.Context, limit int, unreadOnly bool) ([]domain.Notification, error) {
	if limit <= 0 {
		limit = 50
	}
	var (
		rows []db.Notification
		err  error
	)
	if unreadOnly {
		rows, err = r.q.ListUnreadNotifications(ctx, int64(limit))
	} else {
		rows, err = r.q.ListNotifications(ctx, int64(limit))
	}
	if err != nil {
		return nil, err
	}
	result := make([]domain.Notification, len(rows))
	for i, row := range rows {
		result[i] = toDomainNotification(row)
	}
	return result, nil
}

func (r *SQLiteRepository) GetNotificationByID(ctx context.Context, id string) (*domain.Notification, error) {
	row, err := r.q.GetNotificationByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	n := toDomainNotification(row)
	return &n, nil
}

func (r *SQLiteRepository) CreateNotification(ctx context.Context, n domain.Notification) (*domain.Notification, error) {
	var isReadInt int64
	if n.IsRead {
		isReadInt = 1
	}
	row, err := r.q.CreateNotification(ctx, db.CreateNotificationParams{
		ID:            n.ID,
		Title:         n.Title,
		Message:       n.Message,
		Level:         n.Level,
		Category:      n.Category,
		ActionType:    n.ActionType,
		ActionPayload: n.ActionPayload,
		IsRead:        isReadInt,
	})
	if err != nil {
		return nil, err
	}
	created := toDomainNotification(row)
	return &created, nil
}

func (r *SQLiteRepository) MarkAsRead(ctx context.Context, id string) error {
	return r.q.MarkNotificationAsRead(ctx, id)
}

func (r *SQLiteRepository) MarkAllAsRead(ctx context.Context) error {
	return r.q.MarkAllNotificationsAsRead(ctx)
}

func (r *SQLiteRepository) DeleteNotification(ctx context.Context, id string) error {
	return r.q.DeleteNotification(ctx, id)
}

func (r *SQLiteRepository) ClearAll(ctx context.Context) error {
	return r.q.ClearAllNotifications(ctx)
}

func (r *SQLiteRepository) GetUnreadCount(ctx context.Context) (int, error) {
	count, err := r.q.GetUnreadNotificationCount(ctx)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}
