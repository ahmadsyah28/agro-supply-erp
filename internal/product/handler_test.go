package product

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testEnvelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func setupTestMux() (*http.ServeMux, *mockRepository) {
	repo := newMockRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux, repo
}

func TestProductHandler_Create(t *testing.T) {
	mux, _ := setupTestMux()

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "Positive - create valid product",
			body:           `{"sku":"UREA-001","name":"Pupuk Urea","unit":"zak"}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Negative - duplicate SKU returns 409",
			body:           `{"sku":"UREA-001","name":"Pupuk Urea Duplikat","unit":"zak"}`,
			expectedStatus: http.StatusConflict,
			expectedCode:   "SKU_EXISTS",
		},
		{
			name:           "Negative - invalid JSON returns 400",
			body:           `{"sku":`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "INVALID_JSON",
		},
		{
			name:           "Negative - empty fields returns 400 validation error",
			body:           `{"sku":"","name":"","unit":""}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "VALIDATION_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tc.expectedStatus, rec.Code, rec.Body.String())
			}

			var env testEnvelope
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatalf("failed to unmarshal response: %v", err)
			}

			if tc.expectedCode != "" {
				if env.Status != "error" || env.Error == nil || env.Error.Code != tc.expectedCode {
					t.Errorf("expected error code %s, got %+v", tc.expectedCode, env)
				}
			} else if env.Status != "success" {
				t.Errorf("expected status success, got %s", env.Status)
			}
		})
	}
}

func TestProductHandler_List_EmptyReturnsArrayNotNull(t *testing.T) {
	mux, _ := setupTestMux()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var env testEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if string(env.Data) != "[]" {
		t.Errorf("expected empty JSON array [], got %s", string(env.Data))
	}
}

func TestProductHandler_GetUpdateDelete(t *testing.T) {
	mux, _ := setupTestMux()

	// Seed 1 produk lewat POST
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(`{"sku":"NPK-001","name":"Pupuk NPK","unit":"kg"}`))
	createRec := httptest.NewRecorder()
	mux.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("seed create failed: %d", createRec.Code)
	}

	// 1. GET /api/v1/products/1 -> 200
	t.Run("GetByID positive", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/products/1", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	// 2. GET /api/v1/products/abc -> 400 INVALID_ID
	t.Run("GetByID invalid ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/products/abc", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	// 3. GET /api/v1/products/999 -> 404 NOT_FOUND
	t.Run("GetByID not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/products/999", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})

	// 4. PUT /api/v1/products/1 -> 200
	t.Run("Update positive", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/products/1", bytes.NewBufferString(`{"name":"Pupuk NPK Phonska","unit":"zak"}`))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (body: %s)", rec.Code, rec.Body.String())
		}
		var env testEnvelope
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		var p Product
		_ = json.Unmarshal(env.Data, &p)
		if p.Name != "Pupuk NPK Phonska" || p.Unit != "zak" || !p.IsActive {
			t.Errorf("unexpected updated product: %+v", p)
		}
	})

	// 5. DELETE /api/v1/products/1 -> 200 (Soft Delete)
	t.Run("Delete positive soft delete", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/1", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}

		// Verifikasi produk masih ada tapi is_active = false
		getReq := httptest.NewRequest(http.MethodGet, "/api/v1/products/1", nil)
		getRec := httptest.NewRecorder()
		mux.ServeHTTP(getRec, getReq)
		var env testEnvelope
		_ = json.Unmarshal(getRec.Body.Bytes(), &env)
		var p Product
		_ = json.Unmarshal(env.Data, &p)
		if p.IsActive {
			t.Errorf("expected is_active=false after DELETE, got true")
		}
	})

	// 6. DELETE /api/v1/products/999 -> 404 NOT_FOUND
	t.Run("Delete not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/999", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})
}
