package budget

import (
	"errors"
	"fmt"
	"time"

	"expenses-tracker/internal/expense"
)

var (
	ErrBudgetNotFound = errors.New("budget not found")
)

type BudgetService struct {
	budgetRepo  *BudgetRepository
	expenseRepo *expense.ExpenseRepository
}

func NewBudgetService(budgetRepo *BudgetRepository, expenseRepo *expense.ExpenseRepository) *BudgetService {
	return &BudgetService{
		budgetRepo:  budgetRepo,
		expenseRepo: expenseRepo,
	}
}

func (s *BudgetService) List() ([]Budget, error) {
	return s.budgetRepo.List()
}

func (s *BudgetService) GetByID(id int64) (*Budget, error) {
	budget, err := s.budgetRepo.GetByID(id)
	if err != nil {
		return nil, ErrBudgetNotFound
	}
	return budget, nil
}

func (s *BudgetService) Create(req *CreateBudgetRequest) (*Budget, error) {
	return s.budgetRepo.Create(req)
}

func (s *BudgetService) Update(id int64, req *UpdateBudgetRequest) (*Budget, error) {
	_, err := s.budgetRepo.GetByID(id)
	if err != nil {
		return nil, ErrBudgetNotFound
	}
	return s.budgetRepo.Update(id, req)
}

func (s *BudgetService) Delete(id int64) error {
	_, err := s.budgetRepo.GetByID(id)
	if err != nil {
		return ErrBudgetNotFound
	}
	return s.budgetRepo.Delete(id)
}

func (s *BudgetService) GetStatus(periodType string) (*BudgetStatusResponse, error) {
	now := time.Now()
	periodStart, periodEnd := s.getPeriodBounds(periodType, now)

	startStr := periodStart.Format("2006-01-02")
	endStr := periodEnd.Format("2006-01-02")
	todayStr := now.Format("2006-01-02")

	daysElapsed := int(now.Sub(periodStart).Hours()/24) + 1
	totalDays := int(periodEnd.Sub(periodStart).Hours()/24) + 1
	daysRemaining := totalDays - daysElapsed
	if daysRemaining < 0 {
		daysRemaining = 0
	}

	// Get all active budgets
	budgets, err := s.budgetRepo.GetActiveBudgetsWithCategories()
	if err != nil {
		return nil, err
	}

	var budgetStatuses []BudgetStatus
	var totalBudget, totalSpent float64

	for _, b := range budgets {
		if b.PeriodType != periodType {
			continue
		}

		// Get spent amount for this category in the current period
		spent, err := s.expenseRepo.SumByDateRangeAndCategory(startStr, todayStr, b.CategoryID)
		if err != nil {
			return nil, err
		}

		status := s.calculateProjection(b, spent, daysElapsed, daysRemaining)
		budgetStatuses = append(budgetStatuses, status)

		totalBudget += b.Amount
		totalSpent += spent
	}

	return &BudgetStatusResponse{
		PeriodStart:   startStr,
		PeriodEnd:     endStr,
		DaysElapsed:   daysElapsed,
		DaysRemaining: daysRemaining,
		TotalBudget:   totalBudget,
		TotalSpent:    totalSpent,
		Budgets:       budgetStatuses,
	}, nil
}

func (s *BudgetService) calculateProjection(budget CategoryBudgetInfo, spent float64, daysElapsed, daysRemaining int) BudgetStatus {
	remaining := budget.Amount - spent
	if remaining < 0 {
		remaining = 0
	}

	percentUsed := 0.0
	if budget.Amount > 0 {
		percentUsed = (spent / budget.Amount) * 100
	}

	dailyAverage := 0.0
	if daysElapsed > 0 {
		dailyAverage = spent / float64(daysElapsed)
	}

	projectedTotal := spent + (dailyAverage * float64(daysRemaining))

	var status, alert string
	switch {
	case spent > budget.Amount:
		status = "danger"
		alert = fmt.Sprintf("Exceeded by $%.2f", spent-budget.Amount)
	case percentUsed > 90:
		status = "danger"
		alert = fmt.Sprintf("%.1f%% of budget used with %d days remaining", percentUsed, daysRemaining)
	case projectedTotal > budget.Amount:
		status = "warning"
		overBy := projectedTotal - budget.Amount
		alert = fmt.Sprintf("Projected to exceed by $%.2f", overBy)
	case percentUsed > 70:
		status = "warning"
		alert = "Spending pace is high"
	default:
		status = "safe"
		alert = ""
	}

	return BudgetStatus{
		ID:              budget.ID,
		CategoryID:      budget.CategoryID,
		CategoryName:    budget.CategoryName,
		CategoryColor:   budget.CategoryColor,
		PeriodType:      budget.PeriodType,
		BudgetAmount:    budget.Amount,
		SpentAmount:     spent,
		RemainingAmount: remaining,
		PercentageUsed:  percentUsed,
		DailyAverage:    dailyAverage,
		ProjectedTotal:  projectedTotal,
		Status:          status,
		Alert:           alert,
	}
}

func (s *BudgetService) getPeriodBounds(periodType string, now time.Time) (time.Time, time.Time) {
	switch periodType {
	case "monthly":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 1, -1)
		return start, end
	case "weekly":
		// Week starts on Monday
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := now.AddDate(0, 0, -(weekday - 1))
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, now.Location())
		end := start.AddDate(0, 0, 6)
		return start, end
	default:
		return now, now
	}
}
