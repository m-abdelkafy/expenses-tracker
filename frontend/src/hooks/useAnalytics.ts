import { useQuery } from '@tanstack/react-query';
import { analyticsApi } from '../services/api';

export function useSummary(startDate?: string, endDate?: string) {
  return useQuery({
    queryKey: ['analytics', 'summary', startDate, endDate],
    queryFn: () => analyticsApi.summary(startDate, endDate),
  });
}

export function useCategoryBreakdown(startDate?: string, endDate?: string) {
  return useQuery({
    queryKey: ['analytics', 'categories', startDate, endDate],
    queryFn: () => analyticsApi.byCategory(startDate, endDate),
  });
}

export function useDailySpending(startDate?: string, endDate?: string) {
  return useQuery({
    queryKey: ['analytics', 'daily', startDate, endDate],
    queryFn: () => analyticsApi.daily(startDate, endDate),
  });
}
