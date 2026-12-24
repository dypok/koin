import { create } from 'zustand';
import type {
  SavingsGoalDTO,
  CreateSavingsGoalInput,
  UpdateSavingsGoalInput,
  GoalContributionInput,
} from '@koin/shared';
import { apiRequest } from '../lib/api';

interface GoalState {
  goals: SavingsGoalDTO[];
  isLoading: boolean;
  error: string | null;

  fetchGoals: (profileId?: string) => Promise<SavingsGoalDTO[]>;
  createGoal: (input: CreateSavingsGoalInput, profileId?: string) => Promise<SavingsGoalDTO>;
  updateGoal: (id: string, input: UpdateSavingsGoalInput, profileId?: string) => Promise<SavingsGoalDTO>;
  deleteGoal: (id: string, profileId?: string) => Promise<void>;
  contributeGoal: (id: string, input: GoalContributionInput, profileId?: string) => Promise<SavingsGoalDTO>;
  clearError: () => void;
}

export const useGoalStore = create<GoalState>((set, get) => ({
  goals: [],
  isLoading: false,
  error: null,

  fetchGoals: async (profileId?: string) => {
    set({ isLoading: true, error: null });
    try {
      const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
      const res = await apiRequest<any>('/goals', { headers });
      const items: SavingsGoalDTO[] = Array.isArray(res) ? res : res?.data || [];
      set({ goals: items, isLoading: false });
      return items;
    } catch (err: any) {
      set({ error: err.message || 'Error al cargar metas de ahorro', isLoading: false });
      return [];
    }
  },

  createGoal: async (input, profileId) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<any>('/goals', {
      method: 'POST',
      headers,
      body: JSON.stringify(input),
    });
    const goal = (res?.data || res) as SavingsGoalDTO;
    await get().fetchGoals(profileId);
    return goal;
  },

  updateGoal: async (id, input, profileId) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<any>(`/goals/${id}`, {
      method: 'PATCH',
      headers,
      body: JSON.stringify(input),
    });
    const goal = (res?.data || res) as SavingsGoalDTO;
    await get().fetchGoals(profileId);
    return goal;
  },

  deleteGoal: async (id, profileId) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    await apiRequest(`/goals/${id}`, { method: 'DELETE', headers });
    set((state) => ({ goals: state.goals.filter((g) => g.id !== id) }));
  },

  contributeGoal: async (id, input, profileId) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<any>(`/goals/${id}/contribute`, {
      method: 'POST',
      headers,
      body: JSON.stringify(input),
    });
    const payload = res?.data || res;
    const updatedGoal = (payload?.goal || payload) as SavingsGoalDTO;
    set((state) => ({
      goals: state.goals.map((g) => (g.id === id ? updatedGoal : g)),
    }));
    return updatedGoal;
  },

  clearError: () => set({ error: null }),
}));
