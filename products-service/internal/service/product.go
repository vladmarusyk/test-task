package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"products-service/internal/metrics"
	"products-service/internal/model"
)

type Repository interface {
	Create(ctx context.Context, p *model.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]model.Product, int, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Product, error)
}

type Publisher interface {
	Publish(ctx context.Context, event model.ProductEvent) error
}

type ProductService struct {
	repo      Repository
	publisher Publisher
	metrics   *metrics.Metrics
	logger    *slog.Logger
}

func NewProductService(repo Repository, pub Publisher, m *metrics.Metrics, log *slog.Logger) *ProductService {
	return &ProductService{
		repo:      repo,
		publisher: pub,
		metrics:   m,
		logger:    log,
	}
}

func (s *ProductService) Create(ctx context.Context, req model.CreateProductRequest) (*model.Product, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	product := &model.Product{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, product); err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	s.metrics.ProductsCreated.Inc()

	s.publishEvent("product.created", product)

	return product, nil
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	s.metrics.ProductsDeleted.Inc()

	s.publishEvent("product.deleted", product)

	return nil
}

func (s *ProductService) List(ctx context.Context, page, pageSize int) (*model.ProductList, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	products, total, err := s.repo.List(ctx, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}

	if products == nil {
		products = []model.Product{}
	}

	return &model.ProductList{
		Products: products,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *ProductService) publishEvent(event string, p *model.Product) {
	e := model.ProductEvent{
		Event:       event,
		ProductID:   p.ID.String(),
		ProductName: p.Name,
		Timestamp:   time.Now().UTC(),
	}

	if err := s.publisher.Publish(context.Background(), e); err != nil {
		s.logger.Error("failed to publish event",
			"event", event,
			"product_id", p.ID,
			"error", err,
		)
	}
}
