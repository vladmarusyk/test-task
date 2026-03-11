package service

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"products-service/internal/metrics"
	"products-service/internal/model"
)

type mockRepo struct {
	products map[uuid.UUID]*model.Product
}

func newMockRepo() *mockRepo { return &mockRepo{products: make(map[uuid.UUID]*model.Product)} }

func (m *mockRepo) Create(_ context.Context, p *model.Product) error {
	m.products[p.ID] = p
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.products[id]; !ok {
		return model.ErrNotFound
	}
	delete(m.products, id)
	return nil
}

func (m *mockRepo) List(_ context.Context, limit, offset int) ([]model.Product, int, error) {
	all := make([]model.Product, 0, len(m.products))
	for _, p := range m.products {
		all = append(all, *p)
	}
	total := len(all)
	if offset >= total {
		return []model.Product{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *mockRepo) GetByID(_ context.Context, id uuid.UUID) (*model.Product, error) {
	p, ok := m.products[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	return p, nil
}

type mockPublisher struct {
	events []model.ProductEvent
}

func (m *mockPublisher) Publish(_ context.Context, e model.ProductEvent) error {
	m.events = append(m.events, e)
	return nil
}

func newTestService() (*ProductService, *mockRepo, *mockPublisher) {
	repo := newMockRepo()
	pub := &mockPublisher{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	reg := prometheus.NewRegistry()
	return NewProductService(repo, pub, metrics.NewWithRegistry(reg), logger), repo, pub
}

func TestCreate_Success(t *testing.T) {
	svc, repo, pub := newTestService()

	product, err := svc.Create(context.Background(), model.CreateProductRequest{
		Name:        "Laptop",
		Description: "A nice laptop",
		Price:       999.99,
	})

	require.NoError(t, err)
	assert.Equal(t, "Laptop", product.Name)
	assert.Equal(t, 999.99, product.Price)
	assert.NotEqual(t, uuid.Nil, product.ID)

	// stored in repo
	assert.Len(t, repo.products, 1)

	// event published
	require.Len(t, pub.events, 1)
	assert.Equal(t, "product.created", pub.events[0].Event)
	assert.Equal(t, product.ID.String(), pub.events[0].ProductID)
}

func TestCreate_ValidationErrors(t *testing.T) {
	svc, _, _ := newTestService()

	tests := []struct {
		name string
		req  model.CreateProductRequest
		err  error
	}{
		{"empty name", model.CreateProductRequest{Price: 10}, model.ErrNameRequired},
		{"negative price", model.CreateProductRequest{Name: "X", Price: -1}, model.ErrInvalidPrice},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.req)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}

func TestDelete_Success(t *testing.T) {
	svc, _, pub := newTestService()
	ctx := context.Background()

	product, err := svc.Create(ctx, model.CreateProductRequest{Name: "To Delete", Price: 5})
	require.NoError(t, err)

	before := len(pub.events)
	err = svc.Delete(ctx, product.ID)
	require.NoError(t, err)

	assert.Len(t, pub.events, before+1)
	assert.Equal(t, "product.deleted", pub.events[len(pub.events)-1].Event)
}

func TestDelete_NotFound(t *testing.T) {
	svc, _, _ := newTestService()
	err := svc.Delete(context.Background(), uuid.New())
	assert.ErrorIs(t, err, model.ErrNotFound)
}

func TestList_Empty(t *testing.T) {
	svc, _, _ := newTestService()

	result, err := svc.List(context.Background(), 1, 10)
	require.NoError(t, err)
	assert.Empty(t, result.Products)
	assert.Equal(t, 0, result.Total)
}

func TestList_Pagination(t *testing.T) {
	svc, _, _ := newTestService()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		_, err := svc.Create(ctx, model.CreateProductRequest{
			Name:  fmt.Sprintf("Product %d", i),
			Price: float64(i * 10),
		})
		require.NoError(t, err)
	}

	result, err := svc.List(ctx, 1, 3)
	require.NoError(t, err)
	assert.Len(t, result.Products, 3)
	assert.Equal(t, 5, result.Total)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 3, result.PageSize)
}

func TestList_DefaultPageSize(t *testing.T) {
	svc, _, _ := newTestService()

	result, err := svc.List(context.Background(), 0, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)
}
