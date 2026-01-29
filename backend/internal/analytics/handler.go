package analytics

import (
	"encoding/json"
	"net/http"
	"time"
)

type AnalyticsHandler struct {
	service *AnalyticsService
}

func NewAnalyticsHandler(service *AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{service: service}
}

func (h *AnalyticsHandler) ByCategory(w http.ResponseWriter, r *http.Request) {
	startDate, endDate := h.getDateRange(r)

	result, err := h.service.GetCategoryBreakdown(startDate, endDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *AnalyticsHandler) Daily(w http.ResponseWriter, r *http.Request) {
	startDate, endDate := h.getDateRange(r)

	result, err := h.service.GetDailySpending(startDate, endDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *AnalyticsHandler) Summary(w http.ResponseWriter, r *http.Request) {
	startDate, endDate := h.getDateRange(r)

	result, err := h.service.GetSummary(startDate, endDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *AnalyticsHandler) getDateRange(r *http.Request) (string, string) {
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	// Default to current month if not specified
	if startDate == "" {
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	return startDate, endDate
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
