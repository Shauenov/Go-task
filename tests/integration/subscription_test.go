package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"subscription-service/internal/config"
	"subscription-service/internal/model"
	"subscription-service/internal/repository"
	"subscription-service/internal/service"
)

type SubscriptionTestSuite struct {
	suite.Suite
	container *postgres.PostgresContainer
	repo      *repository.SubscriptionRepository
	svc       *service.SubscriptionService
	ctx       context.Context
}

func (s *SubscriptionTestSuite) SetupSuite() {
	s.ctx = context.Background()

	// Start PostgreSQL container
	pgContainer, err := postgres.Run(
		s.ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	s.Require().NoError(err)
	s.container = pgContainer

	// Get connection string
	connStr, err := pgContainer.ConnectionString(s.ctx, "sslmode=disable")
	s.Require().NoError(err)

	// Initialize repository with test database
	pgConfig := config.Postgres{
		URL: connStr,
	}

	pg, err := repository.NewPostgres(s.ctx, pgConfig)
	s.Require().NoError(err)

	// Run migrations
	err = s.runMigrations(pg)
	s.Require().NoError(err)

	// Setup repository and service
	s.repo = repository.NewSubscriptionRepository(pg)
	s.svc = service.NewSubscriptionService(s.repo)
}

func (s *SubscriptionTestSuite) TearDownSuite() {
	if s.container != nil {
		s.container.Terminate(s.ctx)
	}
}

func (s *SubscriptionTestSuite) SetupTest() {
	// Clean up data before each test
	_, err := s.repo.Pool.Exec(s.ctx, "TRUNCATE TABLE subscriptions")
	s.Require().NoError(err)
}

func (s *SubscriptionTestSuite) runMigrations(pg *repository.Postgres) error {
	// Create subscriptions table
	_, err := pg.Pool.Exec(s.ctx, `
		CREATE TABLE IF NOT EXISTS subscriptions (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL,
			service_name VARCHAR(255) NOT NULL,
			price INTEGER NOT NULL CHECK (price >= 0),
			start_date DATE NOT NULL,
			end_date DATE
		);
		CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id);
		CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name ON subscriptions(service_name);
	`)
	return err
}

func (s *SubscriptionTestSuite) TestCreateSubscription() {
	userID := uuid.New()
	req := model.CreateSubscriptionRequest{
		UserID:      userID.String(),
		ServiceName: "Netflix",
		Price:       990,
		StartDate:   "01-2025",
	}

	id, err := s.svc.Create(s.ctx, req)
	s.Require().NoError(err)
	s.Require().NotEqual(uuid.Nil, id)

	// Verify subscription was created
	sub, err := s.svc.Get(s.ctx, id)
	s.Require().NoError(err)
	s.Equal("Netflix", sub.ServiceName)
	s.Equal(990, sub.Price)
	s.Equal(userID, sub.UserID)
}

func (s *SubscriptionTestSuite) TestGetSubscription() {
	userID := uuid.New()
	req := model.CreateSubscriptionRequest{
		UserID:      userID.String(),
		ServiceName: "Spotify",
		Price:       169,
		StartDate:   "02-2025",
	}

	id, err := s.svc.Create(s.ctx, req)
	s.Require().NoError(err)

	sub, err := s.svc.Get(s.ctx, id)
	s.Require().NoError(err)
	s.Equal(id, sub.ID)
	s.Equal("Spotify", sub.ServiceName)
}

func (s *SubscriptionTestSuite) TestListSubscriptions() {
	userID := uuid.New()

	// Create multiple subscriptions
	services := []string{"Netflix", "Spotify", "YouTube Premium"}
	for _, svc := range services {
		req := model.CreateSubscriptionRequest{
			UserID:      userID.String(),
			ServiceName: svc,
			Price:       500,
			StartDate:   "01-2025",
		}
		_, err := s.svc.Create(s.ctx, req)
		s.Require().NoError(err)
	}

	// List with pagination
	subs, err := s.svc.List(s.ctx, 10, 0)
	s.Require().NoError(err)
	s.Len(subs, 3)
}

func (s *SubscriptionTestSuite) TestUpdateSubscription() {
	userID := uuid.New()
	req := model.CreateSubscriptionRequest{
		UserID:      userID.String(),
		ServiceName: "Netflix",
		Price:       990,
		StartDate:   "01-2025",
	}

	id, err := s.svc.Create(s.ctx, req)
	s.Require().NoError(err)

	// Update price and service name
	newPrice := 1200
	newService := "Netflix Premium"
	updateReq := model.UpdateSubscriptionRequest{
		ServiceName: &newService,
		Price:       &newPrice,
	}

	err = s.svc.Update(s.ctx, id, updateReq)
	s.Require().NoError(err)

	// Verify update
	sub, err := s.svc.Get(s.ctx, id)
	s.Require().NoError(err)
	s.Equal("Netflix Premium", sub.ServiceName)
	s.Equal(1200, sub.Price)
}

func (s *SubscriptionTestSuite) TestDeleteSubscription() {
	userID := uuid.New()
	req := model.CreateSubscriptionRequest{
		UserID:      userID.String(),
		ServiceName: "Netflix",
		Price:       990,
		StartDate:   "01-2025",
	}

	id, err := s.svc.Create(s.ctx, req)
	s.Require().NoError(err)

	err = s.svc.Delete(s.ctx, id)
	s.Require().NoError(err)

	// Verify deletion
	_, err = s.svc.Get(s.ctx, id)
	s.Error(err)
}

func (s *SubscriptionTestSuite) TestGetTotalCost_SingleSubscription() {
	userID := uuid.New()
	req := model.CreateSubscriptionRequest{
		UserID:      userID.String(),
		ServiceName: "Netflix",
		Price:       990,
		StartDate:   "01-2025",
	}

	_, err := s.svc.Create(s.ctx, req)
	s.Require().NoError(err)

	// Query for period covering the subscription
	resp, err := s.svc.GetTotalCost(s.ctx, userID.String(), "2025-01-01", "2025-12-31", nil, false)
	s.Require().NoError(err)
	s.Equal(990, resp.TotalSpent)
	s.Equal("RUB", resp.Currency)
}

func (s *SubscriptionTestSuite) TestGetTotalCost_MultipleSubscriptions() {
	userID := uuid.New()

	services := []struct {
		name  string
		price int
		start string
	}{
		{"Netflix", 990, "01-2025"},
		{"Spotify", 169, "02-2025"},
		{"YouTube Premium", 399, "03-2025"},
	}

	for _, svc := range services {
		req := model.CreateSubscriptionRequest{
			UserID:      userID.String(),
			ServiceName: svc.name,
			Price:       svc.price,
			StartDate:   svc.start,
		}
		_, err := s.svc.Create(s.ctx, req)
		s.Require().NoError(err)
	}

	// Query for full year
	resp, err := s.svc.GetTotalCost(s.ctx, userID.String(), "2025-01-01", "2025-12-31", nil, false)
	s.Require().NoError(err)
	s.Equal(990+169+399, resp.TotalSpent)
}

func (s *SubscriptionTestSuite) TestGetTotalCost_WithServiceFilter() {
	userID := uuid.New()

	services := []struct {
		name  string
		price int
	}{
		{"Netflix", 990},
		{"Spotify", 169},
	}

	for _, svc := range services {
		req := model.CreateSubscriptionRequest{
			UserID:      userID.String(),
			ServiceName: svc.name,
			Price:       svc.price,
			StartDate:   "01-2025",
		}
		_, err := s.svc.Create(s.ctx, req)
		s.Require().NoError(err)
	}

	// Query only for Netflix
	serviceName := "Netflix"
	resp, err := s.svc.GetTotalCost(s.ctx, userID.String(), "2025-01-01", "2025-12-31", &serviceName, false)
	s.Require().NoError(err)
	s.Equal(990, resp.TotalSpent)
}

func (s *SubscriptionTestSuite) TestGetTotalCost_OutsidePeriod() {
	userID := uuid.New()
	req := model.CreateSubscriptionRequest{
		UserID:      userID.String(),
		ServiceName: "Netflix",
		Price:       990,
		StartDate:   "01-2025",
	}

	_, err := s.svc.Create(s.ctx, req)
	s.Require().NoError(err)

	// Query for period before subscription starts
	resp, err := s.svc.GetTotalCost(s.ctx, userID.String(), "2024-01-01", "2024-12-31", nil, false)
	s.Require().NoError(err)
	s.Equal(0, resp.TotalSpent)
}

func (s *SubscriptionTestSuite) TestConcurrentCreates() {
	userID := uuid.New()
	done := make(chan bool)

	// Create 10 subscriptions concurrently
	for i := 0; i < 10; i++ {
		go func(idx int) {
			req := model.CreateSubscriptionRequest{
				UserID:      userID.String(),
				ServiceName: fmt.Sprintf("Service-%d", idx),
				Price:       100 * idx,
				StartDate:   "01-2025",
			}
			_, err := s.svc.Create(s.ctx, req)
			s.Require().NoError(err)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all were created
	subs, err := s.svc.List(s.ctx, 20, 0)
	s.Require().NoError(err)
	s.Len(subs, 10)
}

func TestSubscriptionSuite(t *testing.T) {
	suite.Run(t, new(SubscriptionTestSuite))
}
