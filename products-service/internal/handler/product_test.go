package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"products-service/internal/model"
)

type mockService struct {
	products map[uuid.UUID]*model.Product
}

func newMockService() *mockService {
	return &mockService{products: make(map[uuid.UUID]*model.Product)}
}

func (m *mockService) Create(_ context.Context, req model.CreateProductRequest) (*model.Product, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	p := &model.Product{ID: uuid.New(), Name: req.Name, Description: req.Description, Price: req.Price}
	m.products[p.ID] = p
	return p, nil
}

func (m *mockService) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.products[id]; !ok {
		return model.ErrNotFound
	}
	delete(m.products, id)
	return nil
}

func (m *mockService) List(_ context.Context, page, pageSize int) (*model.ProductList, error) {
	products := make([]model.Product, 0, len(m.products))
	for _, p := range m.products {
		products = append(products, *p)
	}
	return &model.ProductList{
		Products: products,
		Total:    len(products),
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func setupRouter() chi.Router {
	svc := newMockService()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	h := NewHandler(svc, logger)
	r := chi.NewRouter()
	r.Mount("/api/v1/products", h.Routes())
	return r
}

func TestCreateProduct_Success(t *testing.T) {
	r := setupRouter()

	body := `{"name":"Phone","description":"Smartphone","price":499.99}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var product model.Product
	err := json.NewDecoder(w.Body).Decode(&product)
	require.NoError(t, err)
	assert.Equal(t, "Phone", product.Name)
	assert.Equal(t, 499.99, product.Price)
}

func TestCreateProduct_BadRequest(t *testing.T) {
	r := setupRouter()

	tests := []struct {
		name string
		body string
	}{
		{"invalid json", `{invalid`},
		{"empty name", `{"name":"","price":10}`},
		{"negative price", `{"name":"X","price":-1}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(tc.body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestDeleteProduct_NotFound(t *testing.T) {
	r := setupRouter()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteProduct_InvalidID(t *testing.T) {
	r := setupRouter()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/not-a-uuid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListProducts_Empty(t *testing.T) {
	r := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result model.ProductList
	err := json.NewDecoder(w.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Total)
	assert.Empty(t, result.Products)
}
