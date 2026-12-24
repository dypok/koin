import { create } from 'zustand';
import {
  TransactionDTO,
  CategoryWithUsageDTO,
  ExchangeRateDTO,
  CreateTransactionInput,
  CreateTransferInput,
  CreateCategoryInput,
  UpdateCategoryInput,
} from '@koin/shared';
import { apiRequest } from '../lib/api';
import { generateClientTxId } from '../lib/offlineQueue';
import { useAccountStore } from './accountStore';
import { useBudgetStore } from './budgetStore';
import { useOfflineStore } from './offlineStore';

export interface RecentToastInfo {
  id: string;
  txId: string;
  type: 'expense' | 'income' | 'transfer';
  amount: string;
  currency: string;
  categoryName?: string;
  accountName?: string;
  toAccountName?: string;
  budgetAlert?: {
    status: 'warning' | 'exceeded';
    percent: number;
    categoryName: string;
  };
}

export interface TransactionFilterParams {
  accountId?: string;
  categoryId?: string;
  type?: string;
  search?: string;
  startDate?: string;
  endDate?: string;
  limit?: number;
  offset?: number;
}

interface TransactionState {
  transactions: TransactionDTO[];
  categories: CategoryWithUsageDTO[];
  exchangeRates: ExchangeRateDTO[];
  liveConversionEnabled: boolean;
  displayCurrency: string | null;
  isSyncingRates: boolean;
  totalCount: number;
  hasMore: boolean;
  isLoading: boolean;
  isLoadingCategories: boolean;
  error: string | null;
  recentToast: RecentToastInfo | null;
  toastTimer: any | null;

  setLiveConversionEnabled: (enabled: boolean) => void;
  setDisplayCurrency: (currency: string | null) => void;
  fetchCategories: (profileId?: string) => Promise<CategoryWithUsageDTO[]>;
  createCategory: (data: CreateCategoryInput, profileId?: string) => Promise<CategoryWithUsageDTO>;
  updateCategory: (id: string, data: UpdateCategoryInput, profileId?: string) => Promise<CategoryWithUsageDTO>;
  deleteCategory: (id: string, profileId?: string) => Promise<void>;
  fetchExchangeRates: () => Promise<ExchangeRateDTO[]>;
  syncDailyRates: () => Promise<ExchangeRateDTO[]>;
  updateManualRate: (fromCurrency: string, toCurrency: string, rate: number) => Promise<void>;
  fetchTransactions: (filters?: TransactionFilterParams, profileId?: string) => Promise<void>;
  createTransaction: (data: CreateTransactionInput, profileId?: string) => Promise<TransactionDTO>;
  updateTransaction: (
    id: string,
    data: { amount?: string; categoryId?: string; date?: string; note?: string },
    profileId?: string
  ) => Promise<TransactionDTO>;
  createTransfer: (data: CreateTransferInput, profileId?: string) => Promise<TransactionDTO>;
  deleteTransaction: (id: string, profileId?: string) => Promise<void>;
  undoLastTransaction: () => Promise<void>;
  dismissToast: () => void;
  clearError: () => void;
}

export const useTransactionStore = create<TransactionState>((set, get) => ({
  transactions: [],
  categories: [],
  exchangeRates: [],
  liveConversionEnabled:
    typeof window !== 'undefined'
      ? localStorage.getItem('koin_live_fx_enabled') !== 'false'
      : true,
  displayCurrency:
    typeof window !== 'undefined'
      ? localStorage.getItem('koin_display_currency') || null
      : null,
  isSyncingRates: false,
  totalCount: 0,
  hasMore: false,
  isLoading: false,
  isLoadingCategories: false,
  error: null,
  recentToast: null,
  toastTimer: null,

  setLiveConversionEnabled: (enabled: boolean) => {
    if (typeof window !== 'undefined') {
      localStorage.setItem('koin_live_fx_enabled', enabled ? 'true' : 'false');
    }
    set({ liveConversionEnabled: enabled });
  },

  setDisplayCurrency: (currency: string | null) => {
    const clean = currency ? currency.toUpperCase().trim() : null;
    if (typeof window !== 'undefined') {
      if (clean) {
        localStorage.setItem('koin_display_currency', clean);
      } else {
        localStorage.removeItem('koin_display_currency');
      }
    }
    set({ displayCurrency: clean });
  },

  fetchCategories: async (profileId?: string) => {
    set({ isLoadingCategories: true, error: null });
    try {
      const endpoint = profileId ? `/categories?profileId=${profileId}` : '/categories';
      const res = await apiRequest<any>(endpoint);
      const items: CategoryWithUsageDTO[] = Array.isArray(res) ? res : res?.data || [];
      set({ categories: items, isLoadingCategories: false });
      return items;
    } catch (err: any) {
      set({ error: err.message || 'Error al obtener categorías', isLoadingCategories: false });
      return [];
    }
  },

  createCategory: async (data: CreateCategoryInput, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<any>('/categories', {
      method: 'POST',
      body: JSON.stringify(data),
      headers,
    });
    const newCat = (res?.data || res) as CategoryWithUsageDTO;
    await get().fetchCategories(profileId);
    return newCat;
  },

  updateCategory: async (id: string, data: UpdateCategoryInput, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<any>(`/categories/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
      headers,
    });
    const updatedCat = (res?.data || res) as CategoryWithUsageDTO;
    await get().fetchCategories(profileId);
    return updatedCat;
  },

  deleteCategory: async (id: string, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    await apiRequest(`/categories/${id}`, {
      method: 'DELETE',
      headers,
    });
    await get().fetchCategories(profileId);
  },

  fetchExchangeRates: async () => {
    try {
      const res = await apiRequest<any>('/currencies/rates');
      const items: ExchangeRateDTO[] = Array.isArray(res) ? res : res?.data || [];
      set({ exchangeRates: items });
      return items;
    } catch (err: any) {
      console.warn('Could not fetch exchange rates:', err);
      return [];
    }
  },

  syncDailyRates: async () => {
    set({ isSyncingRates: true, error: null });
    try {
      const res = await apiRequest<any>('/currencies/rates/sync', {
        method: 'POST',
      });
      const items: ExchangeRateDTO[] = Array.isArray(res) ? res : res?.data || [];
      set({ exchangeRates: items, isSyncingRates: false });
      return items;
    } catch (err: any) {
      set({ isSyncingRates: false });
      throw new Error(err.message || 'No se pudo actualizar las tasas del día');
    }
  },

  updateManualRate: async (fromCurrency: string, toCurrency: string, rate: number) => {
    await apiRequest<any>('/currencies/rates', {
      method: 'PUT',
      body: JSON.stringify({
        fromCurrency,
        toCurrency,
        rate,
      }),
    });
    await get().fetchExchangeRates();
  },

  fetchTransactions: async (filters: TransactionFilterParams = {}, profileId?: string) => {
    set({ isLoading: true, error: null });
    try {
      const params = new URLSearchParams();
      if (profileId) params.append('profileId', profileId);
      if (filters.accountId) params.append('accountId', filters.accountId);
      if (filters.categoryId) params.append('categoryId', filters.categoryId);
      if (filters.type) params.append('type', filters.type);
      if (filters.search) params.append('search', filters.search);
      if (filters.startDate) params.append('startDate', filters.startDate);
      if (filters.endDate) params.append('endDate', filters.endDate);
      if (filters.limit) params.append('limit', String(filters.limit));
      if (filters.offset !== undefined) params.append('offset', String(filters.offset));

      const queryStr = params.toString();
      const endpoint = queryStr ? `/transactions?${queryStr}` : '/transactions';
      const res = await apiRequest<any>(endpoint);

      const items: TransactionDTO[] = res?.items || (Array.isArray(res) ? res : res?.data || []);
      const totalCount = res?.totalCount ?? items.length;
      const hasMore = res?.hasMore ?? false;

      set({
        transactions: items,
        totalCount,
        hasMore,
        isLoading: false,
      });
    } catch (err: any) {
      set({ error: err.message || 'Error al obtener transacciones', isLoading: false });
    }
  },

  createTransaction: async (data: CreateTransactionInput, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const clientTxId = (data as any).clientTxId || generateClientTxId();
    const payload = { ...data, clientTxId };

    const enqueueLocally = (): TransactionDTO => {
      useOfflineStore.getState().enqueue({
        clientTxId,
        profileId,
        data: payload,
        createdAt: new Date().toISOString(),
        attempts: 0,
      });
      const acc = useAccountStore.getState().accounts.find((a) => a.id === data.accountId);
      const cat = get().categories.find((c) => c.id === data.categoryId);
      const optimisticTx: TransactionDTO = {
        id: clientTxId,
        profileId: profileId || '',
        accountId: data.accountId,
        categoryId: data.categoryId,
        type: data.type,
        amount: String(data.amount),
        currency: data.currency || acc?.currency || 'USD',
        exchangeRateToBase: '1',
        baseAmount: String(data.amount),
        date: data.date || new Date().toISOString().split('T')[0],
        note: data.note ? `${data.note} (Pendiente sync)` : 'Pendiente de sincronización',
        tags: [...(data.tags || []), 'offline-pending'],
        isRecurring: Boolean(data.isRecurring),
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        accountName: acc?.name,
        categoryName: cat?.name,
      } as TransactionDTO;
      set((state) => ({
        transactions: [optimisticTx, ...state.transactions],
        totalCount: state.totalCount + 1,
      }));
      return optimisticTx;
    };

    if (typeof navigator !== 'undefined' && !navigator.onLine) {
      return enqueueLocally();
    }

    let res: any;
    try {
      res = await apiRequest<any>('/transactions', {
        method: 'POST',
        headers,
        body: JSON.stringify(payload),
      });
    } catch (err: any) {
      if (err instanceof TypeError || err?.message?.includes('Failed to fetch') || err?.message?.includes('NetworkError')) {
        return enqueueLocally();
      }
      throw err;
    }

    const newTx: TransactionDTO = res.data || res;

    // Prepend to current list
    set((state) => ({
      transactions: [newTx, ...state.transactions],
      totalCount: state.totalCount + 1,
    }));

    // Trigger real-time balance update in accounts store
    useAccountStore.getState().fetchAccounts(profileId);

    // Refresh categories usage counts
    get().fetchCategories(profileId);

    // Refresh budgets to check real-time health and thresholds
    let budgetAlert: RecentToastInfo['budgetAlert'] = undefined;
    try {
      const updatedBudgets = await useBudgetStore.getState().fetchBudgets(profileId);
      if (newTx.type === 'expense' && newTx.categoryId) {
        const catBudget = updatedBudgets.find((b) => b.categoryId === newTx.categoryId);
        if (catBudget && (catBudget.status === 'warning' || catBudget.status === 'exceeded')) {
          budgetAlert = {
            status: catBudget.status,
            percent: catBudget.percentageUsed || 0,
            categoryName: catBudget.categoryName || newTx.categoryName || 'Categoría',
          };
        }
      }
    } catch (_) {}

    // Setup 5-second Undo Toast
    if (get().toastTimer) {
      clearTimeout(get().toastTimer);
    }
    const timer = setTimeout(() => {
      set({ recentToast: null, toastTimer: null });
    }, 6000);

    set({
      recentToast: {
        id: Math.random().toString(36).substring(7),
        txId: newTx.id,
        type: newTx.type as 'expense' | 'income' | 'transfer',
        amount: newTx.amount,
        currency: newTx.currency,
        categoryName: newTx.categoryName || 'General',
        accountName: newTx.accountName || 'Cuenta',
        budgetAlert,
      },
      toastTimer: timer,
    });

    return newTx;
  },

  createTransfer: async (data: CreateTransferInput, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;

    const res = await apiRequest<any>('/transfers', {
      method: 'POST',
      headers,
      body: JSON.stringify(data),
    });

    const newTransfer: TransactionDTO = res.data || res;

    set((state) => ({
      transactions: [newTransfer, ...state.transactions],
      totalCount: state.totalCount + 1,
    }));

    useAccountStore.getState().fetchAccounts(profileId);

    if (get().toastTimer) {
      clearTimeout(get().toastTimer);
    }
    const timer = setTimeout(() => {
      set({ recentToast: null, toastTimer: null });
    }, 5000);

    set({
      recentToast: {
        id: Math.random().toString(36).substring(7),
        txId: newTransfer.id,
        type: 'transfer',
        amount: newTransfer.amount,
        currency: newTransfer.currency,
        accountName: newTransfer.accountName,
        toAccountName: newTransfer.toAccountName,
      },
      toastTimer: timer,
    });

    return newTransfer;
  },

  updateTransaction: async (id, data, profileId) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;
    const res = await apiRequest<any>(`/transactions/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
      headers,
    });
    const updatedTx = (res?.data || res) as TransactionDTO;
    set((state) => ({
      transactions: state.transactions.map((t) => (t.id === id ? updatedTx : t)),
    }));
    useAccountStore.getState().fetchAccounts(profileId);
    get().fetchCategories(profileId);
    return updatedTx;
  },

  deleteTransaction: async (id: string, profileId?: string) => {
    set({ error: null });
    const headers = profileId ? { 'X-Profile-ID': profileId } : undefined;

    await apiRequest(`/transactions/${id}`, {
      method: 'DELETE',
      headers,
    });

    set((state) => ({
      transactions: state.transactions.filter((t) => t.id !== id),
      totalCount: Math.max(0, state.totalCount - 1),
    }));

    useAccountStore.getState().fetchAccounts(profileId);
    get().fetchCategories(profileId);
  },

  undoLastTransaction: async () => {
    const toast = get().recentToast;
    if (!toast || !toast.txId) return;

    if (get().toastTimer) {
      clearTimeout(get().toastTimer);
    }
    set({ recentToast: null, toastTimer: null });

    try {
      await get().deleteTransaction(toast.txId);
    } catch (err: any) {
      console.error('Failed to undo transaction:', err);
    }
  },

  dismissToast: () => {
    if (get().toastTimer) {
      clearTimeout(get().toastTimer);
    }
    set({ recentToast: null, toastTimer: null });
  },

  clearError: () => set({ error: null }),
}));
