import axios from 'axios';
import type {
  Category,
  ExpenseListResponse,
  Expense,
  Budget,
  BudgetStatusResponse,
  CategoryBreakdownResponse,
  DailySpendingResponse,
  SummaryResponse,
  ImportResult,
} from '../types';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Categories
export const categoryApi = {
  list: () => api.get<Category[]>('/categories').then((res) => res.data),
  create: (data: { name: string; color: string }) =>
    api.post<Category>('/categories', data).then((res) => res.data),
  update: (id: number, data: { name?: string; color?: string }) =>
    api.put<Category>(`/categories/${id}`, data).then((res) => res.data),
  delete: (id: number) => api.delete(`/categories/${id}`),
};

// Expenses
export const expenseApi = {
  list: (params?: {
    start_date?: string;
    end_date?: string;
    category_id?: number;
    page?: number;
    limit?: number;
  }) =>
    api
      .get<ExpenseListResponse>('/expenses', { params })
      .then((res) => res.data),
  get: (id: number) =>
    api.get<Expense>(`/expenses/${id}`).then((res) => res.data),
  create: (data: {
    date: string;
    description: string;
    amount: number;
    category_id: number;
  }) => api.post<Expense>('/expenses', data).then((res) => res.data),
  update: (
    id: number,
    data: {
      date?: string;
      description?: string;
      amount?: number;
      category_id?: number;
    }
  ) => api.put<Expense>(`/expenses/${id}`, data).then((res) => res.data),
  delete: (id: number) => api.delete(`/expenses/${id}`),
  import: (file: File) => {
    const formData = new FormData();
    formData.append('file', file);
    return api
      .post<ImportResult>('/expenses/import', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
      })
      .then((res) => res.data);
  },
};

// Budgets
export const budgetApi = {
  list: () => api.get<Budget[]>('/budgets').then((res) => res.data),
  create: (data: {
    category_id: number;
    amount: number;
    period_type: 'monthly' | 'weekly';
  }) => api.post<Budget>('/budgets', data).then((res) => res.data),
  update: (id: number, data: { amount?: number; is_active?: boolean }) =>
    api.put<Budget>(`/budgets/${id}`, data).then((res) => res.data),
  delete: (id: number) => api.delete(`/budgets/${id}`),
  status: (period: 'monthly' | 'weekly' = 'monthly') =>
    api
      .get<BudgetStatusResponse>('/budgets/status', { params: { period } })
      .then((res) => res.data),
};

// Analytics
export const analyticsApi = {
  summary: (start_date?: string, end_date?: string) =>
    api
      .get<SummaryResponse>('/analytics/summary', {
        params: { start_date, end_date },
      })
      .then((res) => res.data),
  byCategory: (start_date?: string, end_date?: string) =>
    api
      .get<CategoryBreakdownResponse>('/analytics/by-category', {
        params: { start_date, end_date },
      })
      .then((res) => res.data),
  daily: (start_date?: string, end_date?: string) =>
    api
      .get<DailySpendingResponse>('/analytics/daily', {
        params: { start_date, end_date },
      })
      .then((res) => res.data),
};
