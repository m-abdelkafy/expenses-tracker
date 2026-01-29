export interface Category {
  id: number;
  name: string;
  color: string;
  icon?: string;
  created_at: string;
}

export interface Expense {
  id: number;
  date: string;
  description: string;
  amount: number;
  category_id: number;
  category_name?: string;
  category_color?: string;
  import_batch_id?: number;
  created_at: string;
}

export interface ExpenseListResponse {
  expenses: Expense[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

export interface Budget {
  id: number;
  category_id: number;
  category_name?: string;
  amount: number;
  period_type: 'monthly' | 'weekly';
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface BudgetStatus {
  id: number;
  category_id: number;
  category_name: string;
  category_color: string;
  period_type: string;
  budget_amount: number;
  spent_amount: number;
  remaining_amount: number;
  percentage_used: number;
  daily_average: number;
  projected_total: number;
  status: 'safe' | 'warning' | 'danger';
  alert?: string;
}

export interface BudgetStatusResponse {
  period_start: string;
  period_end: string;
  days_elapsed: number;
  days_remaining: number;
  total_budget: number;
  total_spent: number;
  budgets: BudgetStatus[];
}

export interface CategorySpending {
  id: number;
  name: string;
  color: string;
  amount: number;
  percentage: number;
}

export interface CategoryBreakdownResponse {
  total_spent: number;
  period: { start: string; end: string };
  categories: CategorySpending[];
}

export interface DailySpendingItem {
  date: string;
  total: number;
  by_category?: { category_id: number; amount: number }[];
}

export interface DailySpendingResponse {
  period: { start: string; end: string };
  daily_spending: DailySpendingItem[];
  average_daily: number;
  highest_day: { date: string; amount: number };
  lowest_day: { date: string; amount: number };
}

export interface SummaryResponse {
  period: { start: string; end: string };
  total_spent: number;
  transaction_count: number;
  average_daily: number;
  top_category: string;
  top_category_spent: number;
}

export interface ImportResult {
  success: boolean;
  batch_id: number;
  records_imported: number;
  records_skipped: number;
  errors?: { row: number; error: string }[];
}
