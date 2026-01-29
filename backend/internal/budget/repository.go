package budget

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type BudgetRepository struct {
	db *sqlx.DB
}

func NewBudgetRepository(db *sqlx.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) List() ([]Budget, error) {
	var budgets []Budget
	err := r.db.Select(&budgets, `
		SELECT b.*, c.name as category_name
		FROM budgets b
		JOIN categories c ON b.category_id = c.id
		WHERE b.is_active = 1
		ORDER BY c.name
	`)
	return budgets, err
}

func (r *BudgetRepository) GetByID(id int64) (*Budget, error) {
	var budget Budget
	err := r.db.Get(&budget, `
		SELECT b.*, c.name as category_name
		FROM budgets b
		JOIN categories c ON b.category_id = c.id
		WHERE b.id = ?
	`, id)
	if err != nil {
		return nil, err
	}
	return &budget, nil
}

func (r *BudgetRepository) GetByCategoryAndPeriod(categoryID int64, periodType string) (*Budget, error) {
	var budget Budget
	err := r.db.Get(&budget, `
		SELECT b.*, c.name as category_name
		FROM budgets b
		JOIN categories c ON b.category_id = c.id
		WHERE b.category_id = ? AND b.period_type = ?
	`, categoryID, periodType)
	if err != nil {
		return nil, err
	}
	return &budget, nil
}

func (r *BudgetRepository) Create(req *CreateBudgetRequest) (*Budget, error) {
	result, err := r.db.Exec(`
		INSERT INTO budgets (category_id, amount, period_type)
		VALUES (?, ?, ?)
		ON CONFLICT(category_id, period_type) DO UPDATE SET
			amount = excluded.amount,
			is_active = 1,
			updated_at = CURRENT_TIMESTAMP
	`, req.CategoryID, req.Amount, req.PeriodType)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	if id == 0 {
		// Was an update, get the existing budget
		return r.GetByCategoryAndPeriod(req.CategoryID, req.PeriodType)
	}
	return r.GetByID(id)
}

func (r *BudgetRepository) Update(id int64, req *UpdateBudgetRequest) (*Budget, error) {
	var updates []string
	var args []interface{}

	if req.Amount > 0 {
		updates = append(updates, "amount = ?")
		args = append(args, req.Amount)
	}
	if req.IsActive != nil {
		updates = append(updates, "is_active = ?")
		args = append(args, *req.IsActive)
	}

	if len(updates) == 0 {
		return r.GetByID(id)
	}

	updates = append(updates, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)
	query := fmt.Sprintf("UPDATE budgets SET %s WHERE id = ?", strings.Join(updates, ", "))
	_, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *BudgetRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM budgets WHERE id = ?", id)
	return err
}

type CategoryBudgetInfo struct {
	ID            int64   `db:"id"`
	CategoryID    int64   `db:"category_id"`
	CategoryName  string  `db:"category_name"`
	CategoryColor string  `db:"category_color"`
	Amount        float64 `db:"amount"`
	PeriodType    string  `db:"period_type"`
}

func (r *BudgetRepository) GetActiveBudgetsWithCategories() ([]CategoryBudgetInfo, error) {
	var budgets []CategoryBudgetInfo
	err := r.db.Select(&budgets, `
		SELECT b.id, b.category_id, c.name as category_name, c.color as category_color, b.amount, b.period_type
		FROM budgets b
		JOIN categories c ON b.category_id = c.id
		WHERE b.is_active = 1
		ORDER BY c.name
	`)
	return budgets, err
}
