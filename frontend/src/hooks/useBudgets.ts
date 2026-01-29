import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { budgetApi } from '../services/api';

export function useBudgets() {
  return useQuery({
    queryKey: ['budgets'],
    queryFn: budgetApi.list,
  });
}

export function useBudgetStatus(period: 'monthly' | 'weekly' = 'monthly') {
  return useQuery({
    queryKey: ['budgets', 'status', period],
    queryFn: () => budgetApi.status(period),
    refetchInterval: 30 * 1000, // Refresh every 30 seconds
  });
}

export function useCreateBudget() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: budgetApi.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['budgets'] });
    },
  });
}

export function useUpdateBudget() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: Parameters<typeof budgetApi.update>[1] }) =>
      budgetApi.update(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['budgets'] });
    },
  });
}

export function useDeleteBudget() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: budgetApi.delete,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['budgets'] });
    },
  });
}
