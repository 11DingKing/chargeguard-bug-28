package httpapi

import (
	"chargeguard/internal/charging"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTaskBehavior(t *testing.T) {
	pool := charging.NewRowPool(3)
	if err := GenerateMonthlyReports(pool, 8); err != nil {
		t.Fatal(err)
	}
	if pool.Open() != 0 {
		t.Fatalf("open=%d", pool.Open())
	}
	rr := httptest.NewRecorder()
	TaskHTTPHandler(rr, httptest.NewRequest("GET", "/task", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
}
