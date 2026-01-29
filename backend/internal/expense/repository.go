package expense

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type CategoryRepository struct {
	db *sqlx.DB
}

func NewCategoryRepository(db *sqlx.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List() ([]Category, error) {
	var categories []Category
	err := r.db.Select(&categories, "SELECT * FROM categories ORDER BY name")
	return categories, err
}

func (r *CategoryRepository) GetByID(id int64) (*Category, error) {
	var category Category
	err := r.db.Get(&category, "SELECT * FROM categories WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepository) GetByName(name string) (*Category, error) {
	var category Category
	err := r.db.Get(&category, "SELECT * FROM categories WHERE LOWER(name) = LOWER(?)", name)
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepository) Create(req *CreateCategoryRequest) (*Category, error) {
	result, err := r.db.Exec("INSERT INTO categories (name, color) VALUES (?, ?)", req.Name, req.Color)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return r.GetByID(id)
}

func (r *CategoryRepository) Update(id int64, req *UpdateCategoryRequest) (*Category, error) {
	var updates []string
	var args []interface{}

	if req.Name != "" {
		updates = append(updates, "name = ?")
		args = append(args, req.Name)
	}
	if req.Color != "" {
		updates = append(updates, "color = ?")
		args = append(args, req.Color)
	}

	if len(updates) == 0 {
		return r.GetByID(id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE categories SET %s WHERE id = ?", strings.Join(updates, ", "))
	_, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *CategoryRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM categories WHERE id = ?", id)
	return err
}

func (r *CategoryRepository) HasExpenses(id int64) (bool, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM expenses WHERE category_id = ?", id)
	return count > 0, err
}

// ExpenseRepository
type ExpenseRepository struct {
	db *sqlx.DB
}

func NewExpenseRepository(db *sqlx.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) List(filter *ExpenseFilter) ([]Expense, int, error) {
	var whereClause []string
	var args []interface{}

	if filter.StartDate != "" {
		whereClause = append(whereClause, "e.date >= ?")
		args = append(args, filter.StartDate)
	}
	if filter.EndDate != "" {
		whereClause = append(whereClause, "e.date <= ?")
		args = append(args, filter.EndDate)
	}
	if filter.CategoryID > 0 {
		whereClause = append(whereClause, "e.category_id = ?")
		args = append(args, filter.CategoryID)
	}

	where := ""
	if len(whereClause) > 0 {
		where = "WHERE " + strings.Join(whereClause, " AND ")
	}

	// Get total count
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM expenses e %s", where)
	if err := r.db.Get(&total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (filter.Page - 1) * filter.Limit
	query := fmt.Sprintf(`
		SELECT e.*, c.name as category_name, c.color as category_color
		FROM expenses e
		JOIN categories c ON e.category_id = c.id
		%s
		ORDER BY e.date DESC, e.id DESC
		LIMIT ? OFFSET ?
	`, where)
	args = append(args, filter.Limit, offset)

	var expenses []Expense
	if err := r.db.Select(&expenses, query, args...); err != nil {
		return nil, 0, err
	}

	return expenses, total, nil
}

func (r *ExpenseRepository) GetByID(id int64) (*Expense, error) {
	var expense Expense
	err := r.db.Get(&expense, `
		SELECT e.*, c.name as category_name, c.color as category_color
		FROM expenses e
		JOIN categories c ON e.category_id = c.id
		WHERE e.id = ?
	`, id)
	if err != nil {
		return nil, err
	}
	return &expense, nil
}

func (r *ExpenseRepository) Create(req *CreateExpenseRequest) (*Expense, error) {
	result, err := r.db.Exec(
		"INSERT INTO expenses (date, description, amount, category_id) VALUES (?, ?, ?, ?)",
		req.Date, req.Description, req.Amount, req.CategoryID,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return r.GetByID(id)
}

func (r *ExpenseRepository) CreateBatch(expenses []CreateExpenseRequest, batchID int64) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, exp := range expenses {
		_, err := tx.Exec(
			"INSERT INTO expenses (date, description, amount, category_id, import_batch_id) VALUES (?, ?, ?, ?, ?)",
			exp.Date, exp.Description, exp.Amount, exp.CategoryID, batchID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ExpenseRepository) Update(id int64, req *UpdateExpenseRequest) (*Expense, error) {
	var updates []string
	var args []interface{}

	if req.Date != "" {
		updates = append(updates, "date = ?")
		args = append(args, req.Date)
	}
	if req.Description != "" {
		updates = append(updates, "description = ?")
		args = append(args, req.Description)
	}
	if req.Amount > 0 {
		updates = append(updates, "amount = ?")
		args = append(args, req.Amount)
	}
	if req.CategoryID > 0 {
		updates = append(updates, "category_id = ?")
		args = append(args, req.CategoryID)
	}

	if len(updates) == 0 {
		return r.GetByID(id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE expenses SET %s WHERE id = ?", strings.Join(updates, ", "))
	_, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *ExpenseRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM expenses WHERE id = ?", id)
	return err
}

func (r *ExpenseRepository) GetByDateRange(startDate, endDate string) ([]Expense, error) {
	var expenses []Expense
	err := r.db.Select(&expenses, `
		SELECT e.*, c.name as category_name, c.color as category_color
		FROM expenses e
		JOIN categories c ON e.category_id = c.id
		WHERE e.date >= ? AND e.date <= ?
		ORDER BY e.date ASC
	`, startDate, endDate)
	return expenses, err
}

func (r *ExpenseRepository) GetByDateRangeAndCategory(startDate, endDate string, categoryID int64) ([]Expense, error) {
	var expenses []Expense
	err := r.db.Select(&expenses, `
		SELECT e.*, c.name as category_name, c.color as category_color
		FROM expenses e
		JOIN categories c ON e.category_id = c.id
		WHERE e.date >= ? AND e.date <= ? AND e.category_id = ?
		ORDER BY e.date ASC
	`, startDate, endDate, categoryID)
	return expenses, err
}

func (r *ExpenseRepository) SumByDateRange(startDate, endDate string) (float64, error) {
	var sum *float64
	err := r.db.Get(&sum, "SELECT SUM(amount) FROM expenses WHERE date >= ? AND date <= ?", startDate, endDate)
	if sum == nil {
		return 0, err
	}
	return *sum, err
}

func (r *ExpenseRepository) SumByDateRangeAndCategory(startDate, endDate string, categoryID int64) (float64, error) {
	var sum *float64
	err := r.db.Get(&sum, "SELECT SUM(amount) FROM expenses WHERE date >= ? AND date <= ? AND category_id = ?", startDate, endDate, categoryID)
	if sum == nil {
		return 0, err
	}
	return *sum, err
}

// Import batch repository functions
func (r *ExpenseRepository) CreateImportBatch(filename string) (int64, error) {
	result, err := r.db.Exec("INSERT INTO import_batches (filename) VALUES (?)", filename)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ExpenseRepository) UpdateImportBatch(id int64, imported, skipped int) error {
	_, err := r.db.Exec("UPDATE import_batches SET records_imported = ?, records_skipped = ? WHERE id = ?", imported, skipped, id)
	return err
}
