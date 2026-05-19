package services

import (
	"SubscriptionService/internal/api/dto"
	"SubscriptionService/internal/core/models"
	"SubscriptionService/internal/core/ports/filters"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type mockRepo struct {
	subs  []*models.Subscription
	total int64
	sum   int64
}

func (m *mockRepo) Create(ctx context.Context, sub *models.Subscription) (*models.Subscription, error) {
	m.subs = append(m.subs, sub)
	return sub, nil
}
func (m *mockRepo) Update(ctx context.Context, sub *models.Subscription) (*models.Subscription, error) {
	return sub, nil
}
func (m *mockRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockRepo) GetById(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	return nil, nil
}
func (m *mockRepo) GetAll(ctx context.Context, filter *filters.ListFilter) ([]*models.Subscription, int64, int64, error) {
	return m.subs, m.total, 1, nil
}
func (m *mockRepo) SumSubscriptionsCost(ctx context.Context, filter *filters.SubFilter) (int64, error) {
	return m.sum, nil
}

func TestCalculateTotalCost_DelegatesToRepo(t *testing.T) {
	log := zerolog.Nop()
	repo := &mockRepo{sum: 3000}
	svc := NewSubService(repo, &log)

	total, err := svc.CalculateTotalCost(context.Background(), dto.CostCalculationQueryRequest{
		From: "01-2024",
		To:   "03-2024",
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3000 {
		t.Fatalf("got %d, want 3000", total)
	}
}

func TestGetAll_WithListFilter(t *testing.T) {
	log := zerolog.Nop()
	uid := uuid.New()
	repo := &mockRepo{
		subs:  []*models.Subscription{{Id: uuid.New(), UserId: uid}},
		total: 1,
	}
	svc := NewSubService(repo, &log)

	res, err := svc.GetAll(context.Background(), dto.ListSubscriptionsQuery{
		Page:     1,
		PageSize: 10,
		UserID:   uid.String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Data) != 1 {
		t.Fatalf("got %d items", len(res.Data))
	}
}
