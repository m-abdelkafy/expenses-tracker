package budget

import "time"

type Budget struct {
	ID           int64     `db:"id" json:"id"`
	CategoryID   int64     `db:"category_id" json:"category_id"`
	CategoryName string    `db:"category_name" json:"category_name,omitempty"`
	Amount       float64   `db:"amount" json:"amount"`
	PeriodType   string    `db:"period_type" json:"period_type"` // "monthly" or "weekly"
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type CreateBudgetRequest struct {
	CategoryID int64   `json:"category_id" validate:"required"`
	Amount     float64 `json:"amount" validate:"required,gt=0"`
	PeriodType string  `json:"period_type" validate:"required,oneof=monthly weekly"`
}

type UpdateBudgetRequest struct {
	Amount   float64 `json:"amount" validate:"omitempty,gt=0"`
	IsActive *bool   `json:"is_active"`
}

type BudgetStatus struct {
	ID              int64   `json:"id"`
	CategoryID      int64   `json:"category_id"`
	CategoryName    string  `json:"category_name"`
	CategoryColor   string  `json:"category_color"`
	PeriodType      string  `json:"period_type"`
	BudgetAmount    float64 `json:"budget_amount"`
	SpentAmount     float64 `json:"spent_amount"`
	RemainingAmount float64 `json:"remaining_amount"`
	PercentageUsed  float64 `json:"percentage_used"`
	DailyAverage    float64 `json:"daily_average"`
	ProjectedTotal  float64 `json:"projected_total"`
	Status          string  `json:"status"` // "safe", "warning", "danger"
	Alert           string  `json:"alert,omitempty"`
}

type BudgetStatusResponse struct {
	PeriodStart   string         `json:"period_start"`
	PeriodEnd     string         `json:"period_end"`
	DaysElapsed   int            `json:"days_elapsed"`
	DaysRemaining int            `json:"days_remaining"`
	TotalBudget   float64        `json:"total_budget"`
	TotalSpent    float64        `json:"total_spent"`
	Budgets       []BudgetStatus `json:"budgets"`
}
