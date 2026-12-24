import { create } from 'zustand';
import {
  QueuedTransaction,
  loadOfflineQueue,
  enqueueOfflineTransaction,
  removeOfflineTransaction,
  saveOfflineQueue,
} from '../lib/offlineQueue';
import { apiRequest } from '../lib/api';

interface OfflineState {
  isOnline: boolean;
  queue: QueuedTransaction[];
  isSyncing: boolean;
  lastSyncedCount: number;

  setOnline: (online: boolean) => void;
  enqueue: (item: QueuedTransaction) => void;
  flushQueue: (onSynced?: () => void) => Promise<number>;
  clearQueue: () => void;
}

export const useOfflineStore = create<OfflineState>((set, get) => ({
  isOnline: typeof navigator !== 'undefined' ? navigator.onLine : true,
  queue: loadOfflineQueue(),
  isSyncing: false,
  lastSyncedCount: 0,

  setOnline: (online: boolean) => set({ isOnline: online }),

  enqueue: (item: QueuedTransaction) => {
    const next = enqueueOfflineTransaction(item);
    set({ queue: next });
  },

  flushQueue: async (onSynced?: () => void) => {
    const { isSyncing } = get();
    if (isSyncing) return 0;
    const current = loadOfflineQueue();
    if (current.length === 0) return 0;
    if (typeof navigator !== 'undefined' && !navigator.onLine) return 0;

    set({ isSyncing: true });
    let synced = 0;

    for (const item of current) {
      try {
        const headers = item.profileId ? { 'X-Profile-ID': item.profileId } : undefined;
        await apiRequest('/transactions', {
          method: 'POST',
          headers,
          body: JSON.stringify(item.data),
        });
        removeOfflineTransaction(item.clientTxId);
        synced++;
      } catch (err: any) {
        // Stop flushing on network failure; keep remaining items queued
        if (err instanceof TypeError || err?.message?.includes('Failed to fetch')) {
          break;
        }
        // Record error and increment attempts; drop invalid entries after 5 retries
        const updated = loadOfflineQueue()
          .map((q) =>
            q.clientTxId === item.clientTxId
              ? { ...q, attempts: q.attempts + 1, lastError: err?.message || 'Error de sincronización' }
              : q
          )
          .filter((q) => q.attempts < 5);
        saveOfflineQueue(updated);
      }
    }

    const remaining = loadOfflineQueue();
    set({ queue: remaining, isSyncing: false, lastSyncedCount: synced });
    if (synced > 0 && onSynced) {
      onSynced();
    }
    return synced;
  },

  clearQueue: () => {
    saveOfflineQueue([]);
    set({ queue: [] });
  },
}));
