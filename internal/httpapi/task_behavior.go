package httpapi

import (
	"chargeguard/internal/charging"
	"errors"
	"net/http"
)

func GenerateMonthlyReports(pool *charging.RowPool, months int) error {
	for i := 0; i < months; i++ {
		if err := charging.WithReportRows(pool, func(*charging.ReportRows) error { return nil }); err != nil {
			return err
		}
	}
	return nil
}
func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	pool := charging.NewRowPool(3)
	if err := GenerateMonthlyReports(pool, 8); errors.Is(err, charging.ErrRowsExhausted) {
		http.Error(w, "pool exhausted", 503)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
