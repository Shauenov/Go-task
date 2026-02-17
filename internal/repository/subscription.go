package repository

import (
	"context"
	"fmt"
	"time"

	"subscription-service/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SubscriptionRepository struct {
	*Postgres
}

func NewSubscriptionRepository(pg *Postgres) *SubscriptionRepository {
	return &SubscriptionRepository{pg}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *model.Subscription) error {
	query := `INSERT INTO subscriptions (id, user_id, service_name, price, start_date, end_date)
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.Pool.Exec(ctx, query, sub.ID, sub.UserID, sub.ServiceName, sub.Price, sub.StartDate, sub.EndDate)
	if err != nil {
		return fmt.Errorf("SubscriptionRepository - Create - r.Pool.Exec: %w", err)
	}
	return nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `SELECT id, user_id, service_name, price, start_date, end_date FROM subscriptions WHERE id = $1`
	var sub model.Subscription
	err := r.Pool.QueryRow(ctx, query, id).Scan(&sub.ID, &sub.UserID, &sub.ServiceName, &sub.Price, &sub.StartDate, &sub.EndDate)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("SubscriptionRepository - GetByID - not found")
		}
		return nil, fmt.Errorf("SubscriptionRepository - GetByID - r.Pool.QueryRow: %w", err)
	}
	return &sub, nil
}

func (r *SubscriptionRepository) List(ctx context.Context, limit, offset int) ([]model.Subscription, error) {
	query := `SELECT id, user_id, service_name, price, start_date, end_date FROM subscriptions LIMIT $1 OFFSET $2`
	rows, err := r.Pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("SubscriptionRepository - List - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		err = rows.Scan(&sub.ID, &sub.UserID, &sub.ServiceName, &sub.Price, &sub.StartDate, &sub.EndDate)
		if err != nil {
			return nil, fmt.Errorf("SubscriptionRepository - List - rows.Scan: %w", err)
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *model.Subscription) error {
	query := `UPDATE subscriptions SET service_name = $1, price = $2, start_date = $3, end_date = $4 WHERE id = $5`
	tag, err := r.Pool.Exec(ctx, query, sub.ServiceName, sub.Price, sub.StartDate, sub.EndDate, sub.ID)
	if err != nil {
		return fmt.Errorf("SubscriptionRepository - Update - r.Pool.Exec: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("SubscriptionRepository - Update - not found")
	}
	return nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	tag, err := r.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("SubscriptionRepository - Delete - r.Pool.Exec: %w", err)
    }
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("SubscriptionRepository - Delete - not found")
	}
	return nil
}

func (r *SubscriptionRepository) GetTotalCost(ctx context.Context, userID uuid.UUID, periodStart, periodEnd time.Time, serviceName *string) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions 
              WHERE user_id = $1 
              AND start_date <= $2 
              AND (end_date IS NULL OR end_date >= $3)`
	
	args := []interface{}{userID, periodEnd, periodStart}
	
	if serviceName != nil {
		query += ` AND service_name = $4`
		args = append(args, *serviceName)
	}

	var total int
	err := r.Pool.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("SubscriptionRepository - GetTotalCost - r.Pool.QueryRow: %w", err)
	}
	return total, nil
}

// GetTotalCostProRated calculates the total cost for subscriptions within a period
// using pro-rating based on actual days used
func (r *SubscriptionRepository) GetTotalCostProRated(ctx context.Context, userID uuid.UUID, periodStart, periodEnd time.Time, serviceName *string) (int, error) {
	query := `
	SELECT COALESCE(SUM(
		price * (
			EXTRACT(DAY FROM (
				LEAST(COALESCE(end_date, $2), $2) - GREATEST(start_date, $3)
			)) + 1
		) / EXTRACT(DAY FROM (
			DATE_TRUNC('month', start_date) + INTERVAL '1 month' - DATE_TRUNC('month', start_date)
		))
	), 0)::INTEGER
	FROM subscriptions
	WHERE user_id = $1
	AND start_date <= $2
	AND (end_date IS NULL OR end_date >= $3)
	`
	
	args := []interface{}{userID, periodEnd, periodStart}
	
	if serviceName != nil {
		query += ` AND service_name = $4`
		args = append(args, *serviceName)
	}
	
	var total int
	err := r.Pool.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("SubscriptionRepository - GetTotalCostProRated - r.Pool.QueryRow: %w", err)
	}
	return total, nil
}
