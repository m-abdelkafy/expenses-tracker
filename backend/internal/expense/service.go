package expense

import (
	"errors"
)

var (
	ErrCategoryNotFound   = errors.New("category not found")
	ErrCategoryHasExpenses = errors.New("category has expenses and cannot be deleted")
	ErrExpenseNotFound    = errors.New("expense not found")
)

type CategoryService struct {
	repo *CategoryRepository
}

func NewCategoryService(repo *CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) List() ([]Category, error) {
	return s.repo.List()
}

func (s *CategoryService) GetByID(id int64) (*Category, error) {
	category, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrCategoryNotFound
	}
	return category, nil
}

func (s *CategoryService) Create(req *CreateCategoryRequest) (*Category, error) {
	return s.repo.Create(req)
}

func (s *CategoryService) Update(id int64, req *UpdateCategoryRequest) (*Category, error) {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrCategoryNotFound
	}
	return s.repo.Update(id, req)
}

func (s *CategoryService) Delete(id int64) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return ErrCategoryNotFound
	}

	hasExpenses, err := s.repo.HasExpenses(id)
	if err != nil {
		return err
	}
	if hasExpenses {
		return ErrCategoryHasExpenses
	}

	return s.repo.Delete(id)
}

// ExpenseService
type ExpenseService struct {
	expenseRepo  *ExpenseRepository
	categoryRepo *CategoryRepository
}

func NewExpenseService(expenseRepo *ExpenseRepository, categoryRepo *CategoryRepository) *ExpenseService {
	return &ExpenseService{
		expenseRepo:  expenseRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *ExpenseService) List(filter *ExpenseFilter) (*ExpenseListResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}

	expenses, total, err := s.expenseRepo.List(filter)
	if err != nil {
		return nil, err
	}

	totalPages := (total + filter.Limit - 1) / filter.Limit

	return &ExpenseListResponse{
		Expenses:   expenses,
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *ExpenseService) GetByID(id int64) (*Expense, error) {
	expense, err := s.expenseRepo.GetByID(id)
	if err != nil {
		return nil, ErrExpenseNotFound
	}
	return expense, nil
}

func (s *ExpenseService) Create(req *CreateExpenseRequest) (*Expense, error) {
	// Validate category exists
	_, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, ErrCategoryNotFound
	}
	return s.expenseRepo.Create(req)
}

func (s *ExpenseService) Update(id int64, req *UpdateExpenseRequest) (*Expense, error) {
	_, err := s.expenseRepo.GetByID(id)
	if err != nil {
		return nil, ErrExpenseNotFound
	}

	if req.CategoryID > 0 {
		_, err := s.categoryRepo.GetByID(req.CategoryID)
		if err != nil {
			return nil, ErrCategoryNotFound
		}
	}

	return s.expenseRepo.Update(id, req)
}

func (s *ExpenseService) Delete(id int64) error {
	_, err := s.expenseRepo.GetByID(id)
	if err != nil {
		return ErrExpenseNotFound
	}
	return s.expenseRepo.Delete(id)
}
