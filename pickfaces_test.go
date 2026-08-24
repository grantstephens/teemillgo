package teemillgo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// boolPtr returns a pointer to b, since Go doesn't allow taking the address
// of a bool literal directly (e.g. &false).
func boolPtr(b bool) *bool { return &b }

// --- CreatePickface ---

func TestCreatePickface_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/pickfaces" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["location"] != "1 Wf 49" {
			t.Errorf("location = %v, want '1 Wf 49'", body["location"])
		}
		if body["containerTypeId"] != "ct-1" {
			t.Errorf("containerTypeId = %v, want ct-1", body["containerTypeId"])
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"pf-1","code":"1 Wf 49","enabled":true}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.CreatePickface(context.Background(), CreatePickfaceRequest{
		Location:        "1 Wf 49",
		ContainerTypeID: "ct-1",
	})
	if err != nil {
		t.Fatalf("CreatePickface() error = %v", err)
	}
	if pf.ID != "pf-1" || pf.Code != "1 Wf 49" {
		t.Errorf("pickface = %+v, want id=pf-1 code='1 Wf 49'", pf)
	}
}

func TestCreatePickface_ValidationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"location is required"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreatePickface(context.Background(), CreatePickfaceRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- ListPickfaces ---

func TestListPickfaces_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("search") != "1 Wf" {
			t.Errorf("search = %q, want '1 Wf'", q.Get("search"))
		}
		if got := q["sortBy"]; len(got) != 1 || got[0] != "-available" {
			t.Errorf("sortBy = %v, want [-available]", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"pickfaces":[{"id":"pf-1"},{"id":"pf-2"}],"nextPageToken":2,"total":10}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListPickfaces(context.Background(), ListPickfacesRequest{
		Search: "1 Wf",
		SortBy: []string{"-available"},
	})
	if err != nil {
		t.Fatalf("ListPickfaces() error = %v", err)
	}
	if len(result.Pickfaces) != 2 {
		t.Fatalf("len(Pickfaces) = %d, want 2", len(result.Pickfaces))
	}
	if result.NextPageToken == nil || *result.NextPageToken != 2 {
		t.Errorf("NextPageToken = %v, want 2", result.NextPageToken)
	}
	if result.Total != 10 {
		t.Errorf("Total = %d, want 10", result.Total)
	}
}

func TestListPickfaces_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListPickfaces(context.Background(), ListPickfacesRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- BulkUpdatePickfaces ---

func TestBulkUpdatePickfaces_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/pickfaces" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		pickfaces := body["pickfaces"].([]interface{})
		if len(pickfaces) != 1 {
			t.Fatalf("len(pickfaces) = %d, want 1", len(pickfaces))
		}
		first := pickfaces[0].(map[string]interface{})
		if first["id"] != "pf-1" {
			t.Errorf("id = %v, want pf-1", first["id"])
		}
		// Enabled, MixedContents, and Bulk are *bool specifically so that an
		// explicit false is sent on the wire rather than silently dropped by
		// omitempty — assert all three actually appear in the request body.
		enabled, ok := first["enabled"]
		if !ok || enabled != false {
			t.Errorf("enabled = %v (present=%v), want false present", enabled, ok)
		}
		mixedContents, ok := first["mixedContents"]
		if !ok || mixedContents != false {
			t.Errorf("mixedContents = %v (present=%v), want false present", mixedContents, ok)
		}
		bulk, ok := first["bulk"]
		if !ok || bulk != false {
			t.Errorf("bulk = %v (present=%v), want false present", bulk, ok)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"pickfaces":[{"id":"pf-1","enabled":false}],"total":1}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.BulkUpdatePickfaces(context.Background(), BulkUpdatePickfacesRequest{
		Pickfaces: []BulkPickfaceUpdate{{
			ID:            "pf-1",
			Enabled:       boolPtr(false),
			MixedContents: boolPtr(false),
			Bulk:          boolPtr(false),
		}},
	})
	if err != nil {
		t.Fatalf("BulkUpdatePickfaces() error = %v", err)
	}
	if len(result.Pickfaces) != 1 || result.Pickfaces[0].ID != "pf-1" {
		t.Errorf("Pickfaces = %+v, want [pf-1]", result.Pickfaces)
	}
}

// TestBulkUpdatePickfaces_OmitsUnsetBooleans verifies that leaving Enabled,
// MixedContents, and Bulk unset (nil) omits them from the request body
// entirely, distinguishing "not set" from an explicit false.
func TestBulkUpdatePickfaces_OmitsUnsetBooleans(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		pickfaces := body["pickfaces"].([]interface{})
		first := pickfaces[0].(map[string]interface{})
		for _, key := range []string{"enabled", "mixedContents", "bulk"} {
			if _, ok := first[key]; ok {
				t.Errorf("%s present in body = %v, want omitted", key, first)
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"pickfaces":[{"id":"pf-1"}],"total":1}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.BulkUpdatePickfaces(context.Background(), BulkUpdatePickfacesRequest{
		Pickfaces: []BulkPickfaceUpdate{{ID: "pf-1", Name: "New name"}},
	})
	if err != nil {
		t.Fatalf("BulkUpdatePickfaces() error = %v", err)
	}
}

func TestBulkUpdatePickfaces_ValidationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.BulkUpdatePickfaces(context.Background(), BulkUpdatePickfacesRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- GetPickface ---

func TestGetPickface_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/pf-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1","code":"A1-01","enabled":true}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.GetPickface(context.Background(), "pf-1")
	if err != nil {
		t.Fatalf("GetPickface() error = %v", err)
	}
	if pf.ID != "pf-1" || pf.Code != "A1-01" {
		t.Errorf("pickface = %+v, want id=pf-1 code=A1-01", pf)
	}
}

func TestGetPickface_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetPickface(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- UpdatePickface ---

func TestUpdatePickface_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/pickfaces/pf-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["enabled"] != false {
			t.Errorf("enabled = %v, want false", body["enabled"])
		}
		// MixedContents and Bulk are *bool specifically so that an explicit
		// false is sent on the wire rather than silently dropped by
		// omitempty — assert both actually appear in the request body.
		mixedContents, ok := body["mixedContents"]
		if !ok || mixedContents != false {
			t.Errorf("mixedContents = %v (present=%v), want false present", mixedContents, ok)
		}
		bulk, ok := body["bulk"]
		if !ok || bulk != false {
			t.Errorf("bulk = %v (present=%v), want false present", bulk, ok)
		}
		contents := body["contents"].([]interface{})
		first := contents[0].(map[string]interface{})
		quantity := first["quantity"].(map[string]interface{})
		available := quantity["available"].(map[string]interface{})
		if available["operation"] != "add" || available["value"] != float64(5) {
			t.Errorf("available = %v, want operation=add value=5", available)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1","enabled":false}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.UpdatePickface(context.Background(), "pf-1", UpdatePickfaceRequest{
		Enabled:       false,
		MixedContents: boolPtr(false),
		Bulk:          boolPtr(false),
		Contents: []PickfaceContentUpdate{{
			VariantRef: "https://api.podos.io/v1/warehouse/catalog/variants/v1",
			Quantity: PickfaceContentQuantityUpdate{
				Available: PickfaceQuantityOperation{Operation: "add", Value: 5},
			},
		}},
	})
	if err != nil {
		t.Fatalf("UpdatePickface() error = %v", err)
	}
	if pf.ID != "pf-1" || pf.Enabled != false {
		t.Errorf("pickface = %+v, want id=pf-1 enabled=false", pf)
	}
}

func TestUpdatePickface_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdatePickface(context.Background(), "missing", UpdatePickfaceRequest{Enabled: true})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// TestUpdatePickface_OmitsUnsetBooleans verifies that leaving MixedContents
// and Bulk unset (nil) omits them from the request body entirely,
// distinguishing "not set" from an explicit false.
func TestUpdatePickface_OmitsUnsetBooleans(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		for _, key := range []string{"mixedContents", "bulk"} {
			if _, ok := body[key]; ok {
				t.Errorf("%s present in body = %v, want omitted", key, body)
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1","enabled":true}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdatePickface(context.Background(), "pf-1", UpdatePickfaceRequest{Enabled: true})
	if err != nil {
		t.Fatalf("UpdatePickface() error = %v", err)
	}
}

// --- DeletePickface ---

func TestDeletePickface_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/pickfaces/pf-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeletePickface(context.Background(), "pf-1"); err != nil {
		t.Fatalf("DeletePickface() error = %v", err)
	}
}

func TestDeletePickface_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.DeletePickface(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListPickfaceLogs ---

func TestListPickfaceLogs_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/pf-1/logs" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("pageSize"); got != "50" {
			t.Errorf("pageSize = %q, want 50", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"logs":[{"id":"log-1","action":"pick","createdAt":"2022-01-01T00:00:00Z"}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListPickfaceLogs(context.Background(), "pf-1", ListPickfaceLogsRequest{PageSize: 50})
	if err != nil {
		t.Fatalf("ListPickfaceLogs() error = %v", err)
	}
	if len(result.Logs) != 1 || result.Logs[0].Action != "pick" {
		t.Errorf("Logs = %+v, want one log with action=pick", result.Logs)
	}
	if result.NextPageToken != nil {
		t.Errorf("NextPageToken = %v, want nil", result.NextPageToken)
	}
}

func TestListPickfaceLogs_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListPickfaceLogs(context.Background(), "missing", ListPickfaceLogsRequest{})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- MovePickfaceStock ---

func TestMovePickfaceStock_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/pickfaces/pf-1/stock/move" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["toPickfaceRef"] != "https://api.podos.io/v1/pickfaces/pf-2" {
			t.Errorf("toPickfaceRef = %v, want pf-2 ref", body["toPickfaceRef"])
		}
		if body["quantity"] != float64(3) {
			t.Errorf("quantity = %v, want 3", body["quantity"])
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1","code":"A1-01"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.MovePickfaceStock(context.Background(), "pf-1", MovePickfaceStockRequest{
		VariantRef:    "https://api.podos.io/v1/warehouse/catalog/variants/v1",
		Quantity:      3,
		ToPickfaceRef: "https://api.podos.io/v1/pickfaces/pf-2",
	})
	if err != nil {
		t.Fatalf("MovePickfaceStock() error = %v", err)
	}
	if pf.ID != "pf-1" {
		t.Errorf("pickface = %+v, want id=pf-1", pf)
	}
}

func TestMovePickfaceStock_ValidationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.MovePickfaceStock(context.Background(), "pf-1", MovePickfaceStockRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- CheckPickfaceStock ---

func TestCheckPickfaceStock_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/pickfaces/pf-1/stock/checked" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.CheckPickfaceStock(context.Background(), "pf-1"); err != nil {
		t.Fatalf("CheckPickfaceStock() error = %v", err)
	}
}

func TestCheckPickfaceStock_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.CheckPickfaceStock(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ExportPickfaces ---

func TestExportPickfaces_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/export" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("costMode"); got != "split" {
			t.Errorf("costMode = %q, want split", got)
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("id,code\npf-1,A1-01\n"))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	body, err := c.ExportPickfaces(context.Background(), ExportPickfacesRequest{CostMode: "split"})
	if err != nil {
		t.Fatalf("ExportPickfaces() error = %v", err)
	}
	if string(body) != "id,code\npf-1,A1-01\n" {
		t.Errorf("body = %q, want CSV content", body)
	}
}

func TestExportPickfaces_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ExportPickfaces(context.Background(), ExportPickfacesRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- PrintPickfaceLabel ---

func TestPrintPickfaceLabel_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/pf-1/print" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("deviceRef"); got != "https://api.podos.io/v1/devices/dev-1" {
			t.Errorf("deviceRef = %q, want device ref", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.PrintPickfaceLabel(context.Background(), "pf-1", PrintPickfaceLabelRequest{
		DeviceRef: "https://api.podos.io/v1/devices/dev-1",
	})
	if err != nil {
		t.Fatalf("PrintPickfaceLabel() error = %v", err)
	}
}

func TestPrintPickfaceLabel_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.PrintPickfaceLabel(context.Background(), "missing", PrintPickfaceLabelRequest{DeviceRef: "dev-1"})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- SuggestPickfaces ---

func TestSuggestPickfaces_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/suggest" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("variantRef") != "https://api.podos.io/v1/warehouse/catalog/variants/v1" {
			t.Errorf("variantRef = %q, want variant ref", q.Get("variantRef"))
		}
		if q.Get("quantity") != "10" {
			t.Errorf("quantity = %q, want 10", q.Get("quantity"))
		}
		if q.Get("bulk") != "true" {
			t.Errorf("bulk = %q, want true", q.Get("bulk"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"pickfaces":[{"id":"pf-1"}],"total":1}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.SuggestPickfaces(context.Background(), SuggestPickfacesRequest{
		VariantRef: "https://api.podos.io/v1/warehouse/catalog/variants/v1",
		Quantity:   10,
		Bulk:       true,
	})
	if err != nil {
		t.Fatalf("SuggestPickfaces() error = %v", err)
	}
	if len(result.Pickfaces) != 1 || result.Pickfaces[0].ID != "pf-1" {
		t.Errorf("Pickfaces = %+v, want [pf-1]", result.Pickfaces)
	}
}

func TestSuggestPickfaces_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.SuggestPickfaces(context.Background(), SuggestPickfacesRequest{VariantRef: "v1", Quantity: 1})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ReportPickfaceEmpty ---

func TestReportPickfaceEmpty_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/pickfaces/pf-1/issue/empty" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["issueRef"] != "https://api.podos.io/v1/warehouse/issues/issue-1" {
			t.Errorf("issueRef = %v, want issue ref", body["issueRef"])
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.ReportPickfaceEmpty(context.Background(), "pf-1", ReportPickfaceEmptyRequest{
		IssueRef: "https://api.podos.io/v1/warehouse/issues/issue-1",
	})
	if err != nil {
		t.Fatalf("ReportPickfaceEmpty() error = %v", err)
	}
	if pf.ID != "pf-1" {
		t.Errorf("pickface = %+v, want id=pf-1", pf)
	}
}

func TestReportPickfaceEmpty_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ReportPickfaceEmpty(context.Background(), "missing", ReportPickfaceEmptyRequest{})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ReportPickfaceWrongContents ---

func TestReportPickfaceWrongContents_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/pickfaces/pf-1/issue/wrong-contents" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["variantRef"] != "https://api.podos.io/v1/warehouse/catalog/variants/v1" {
			t.Errorf("variantRef = %v, want variant ref", body["variantRef"])
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.ReportPickfaceWrongContents(context.Background(), "pf-1", ReportPickfaceWrongContentsRequest{
		VariantRef: "https://api.podos.io/v1/warehouse/catalog/variants/v1",
	})
	if err != nil {
		t.Fatalf("ReportPickfaceWrongContents() error = %v", err)
	}
	if pf.ID != "pf-1" {
		t.Errorf("pickface = %+v, want id=pf-1", pf)
	}
}

func TestReportPickfaceWrongContents_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ReportPickfaceWrongContents(context.Background(), "missing", ReportPickfaceWrongContentsRequest{})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ResolvePickfaceIssue ---

func TestResolvePickfaceIssue_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/pickfaces/pf-1/issue/resolve" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"pf-1","issue":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	pf, err := c.ResolvePickfaceIssue(context.Background(), "pf-1")
	if err != nil {
		t.Fatalf("ResolvePickfaceIssue() error = %v", err)
	}
	if pf.ID != "pf-1" || pf.Issue != nil {
		t.Errorf("pickface = %+v, want id=pf-1 issue=nil", pf)
	}
}

func TestResolvePickfaceIssue_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ResolvePickfaceIssue(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListPickfaceContainerTypes ---

func TestListPickfaceContainerTypes_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/container-types" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"containerTypes":[{"id":"ct-1","name":"Standard","width":100,"depth":100,"height":100}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	types, err := c.ListPickfaceContainerTypes(context.Background())
	if err != nil {
		t.Fatalf("ListPickfaceContainerTypes() error = %v", err)
	}
	if len(types) != 1 || types[0].Name != "Standard" || types[0].Width != 100 {
		t.Errorf("types = %+v, want one Standard type with width=100", types)
	}
}

func TestListPickfaceContainerTypes_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListPickfaceContainerTypes(context.Background())
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- PrintPickfaces ---

func TestPrintPickfaces_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/pickfaces/print" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("deviceRef") != "https://api.podos.io/v1/devices/dev-1" {
			t.Errorf("deviceRef = %q, want device ref", q.Get("deviceRef"))
		}
		if got := q["ids"]; len(got) != 2 || got[0] != "pf-1" || got[1] != "pf-2" {
			t.Errorf("ids = %v, want [pf-1 pf-2]", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.PrintPickfaces(context.Background(), PrintPickfacesRequest{
		DeviceRef: "https://api.podos.io/v1/devices/dev-1",
		IDs:       []string{"pf-1", "pf-2"},
	})
	if err != nil {
		t.Fatalf("PrintPickfaces() error = %v", err)
	}
}

func TestPrintPickfaces_ValidationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.PrintPickfaces(context.Background(), PrintPickfacesRequest{DeviceRef: "dev-1"})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}
