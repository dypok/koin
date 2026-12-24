import { create } from 'zustand';
import {
  RecurringRuleDTO,
  RecurringProjectionDTO,
  CreateRecurringRuleInput,
  UpdateRecurringRuleInput,
  TransactionDTO,
} from '@koin/shared';
import { apiRequest } from '../lib/api';

interface RecurringState {
  rules: RecurringRuleDTO[];
  projection: RecurringProjectionDTO | null;
  isLoading: boolean;
  isLoadingProjection: boolean;
  error: string | null;

  fetchRules: (profileId?: string, status?: string) => Promise<void>;
  fetchProjection: (days?: number, profileId?: string) => Promise<RecurringProjectionDTO | null>;
  createRule: (data: CreateRecurringRuleInput, profileId?: string) => Promise<RecurringRuleDTO>;
  updateRule: (id: string, data: UpdateRecurringRuleInput) => Promise<RecurringRuleDTO>;
  deleteRule: (id: string) => Promise<void>;
  applyRuleNow: (id: string) => Promise<{ transaction: TransactionDTO; recurringRule: RecurringRuleDTO }>;
  processDueRules: () => Promise<number>;
  clearError: () => void;
}

export const useRecurringStore = create<RecurringState>((set, get) => ({
  rules: [],
  projection: null,
  isLoading: false,
  isLoadingProjection: false,
  error: null,

  fetchRules: async (profileId?: string, status?: string) => {
    set({ isLoading: true, error: null });
    try {
      let endpoint = '/recurring';
      const params = new URLSearchParams();
      if (profileId) params.append('profileId', profileId);
      if (status) params.append('status', status);
      const queryStr = params.toString();
      if (queryStr) endpoint += `?${queryStr}`;

      const res = await apiRequest<{ data: RecurringRuleDTO[] }>(endpoint);
      set({ rules: res.data || [], isLoading: false });
    } catch (err: any) {
      set({ error: err.message || 'Error al obtener compromisos recurrentes', isLoading: false });
    }
  },

  fetchProjection: async (days = 30, profileId?: string) => {
    set({ isLoadingProjection: true });
    try {
      const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
      const res = await apiRequest<any>(`/recurring/projection?days=${days}`, { headers });
      const proj = (res?.data || res) as RecurringProjectionDTO;
      set({ projection: proj, isLoadingProjection: false });
      return proj;
    } catch (err: any) {
      set({ isLoadingProjection: false });
      return null;
    }
  },

  createRule: async (data: CreateRecurringRuleInput, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<{ data: RecurringRuleDTO }>('/recurring', {
      method: 'POST',
      headers,
      body: JSON.stringify(data),
    });
    const newRule = res.data;
    set((state) => ({ rules: [newRule, ...state.rules] }));
    await get().fetchProjection(undefined, profileId);
    return newRule;
  },

  updateRule: async (id: string, data: UpdateRecurringRuleInput) => {
    set({ error: null });
    const res = await apiRequest<{ data: RecurringRuleDTO }>(`/recurring/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    });
    const updated = res.data;
    set((state) => ({
      rules: state.rules.map((r) => (r.id === id ? updated : r)),
    }));
    await get().fetchProjection();
    return updated;
  },

  deleteRule: async (id: string) => {
    set({ error: null });
    await apiRequest(`/recurring/${id}`, { method: 'DELETE' });
    set((state) => ({ rules: state.rules.filter((r) => r.id !== id) }));
    await get().fetchProjection();
  },

  applyRuleNow: async (id: string) => {
    set({ error: null });
    const res = await apiRequest<{
      data: { transaction: TransactionDTO; recurringRule: RecurringRuleDTO };
    }>(`/recurring/${id}/apply`, {
      method: 'POST',
    });
    const { recurringRule } = res.data;
    set((state) => ({
      rules: state.rules.map((r) => (r.id === id ? recurringRule : r)),
    }));
    await get().fetchProjection();
    return res.data;
  },

  processDueRules: async () => {
    const res = await apiRequest<{ data: { appliedCount: number } }>('/recurring/process-due', {
      method: 'POST',
    });
    // Refresh rules and projection to reflect advanced dates
    await Promise.all([get().fetchRules(), get().fetchProjection()]);
    return res.data?.appliedCount || 0;
  },

  clearError: () => set({ error: null }),
}));
