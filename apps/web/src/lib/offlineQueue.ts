import type { CreateTransactionInput } from '@koin/shared';

/**
 * MOB-05: Persistent offline transaction queue with idempotent clientTxId.
 */
export interface QueuedTransaction {
  clientTxId: string;
  profileId?: string;
  data: CreateTransactionInput & { clientTxId: string };
  createdAt: string;
  attempts: number;
  lastError?: string;
}

const QUEUE_KEY = 'koin_offline_tx_queue_v1';

export function generateClientTxId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return `ktx_${crypto.randomUUID()}`;
  }
  return `ktx_${Date.now()}_${Math.random().toString(36).slice(2, 12)}`;
}

export function loadOfflineQueue(): QueuedTransaction[] {
  if (typeof window === 'undefined') return [];
  try {
    const raw = localStorage.getItem(QUEUE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export function saveOfflineQueue(items: QueuedTransaction[]): void {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem(QUEUE_KEY, JSON.stringify(items));
  } catch {
    // storage quota exceeded — ignore safely
  }
}

export function enqueueOfflineTransaction(item: QueuedTransaction): QueuedTransaction[] {
  const current = loadOfflineQueue();
  if (current.some((q) => q.clientTxId === item.clientTxId)) {
    return current;
  }
  const next = [...current, item];
  saveOfflineQueue(next);
  return next;
}

export function removeOfflineTransaction(clientTxId: string): QueuedTransaction[] {
  const next = loadOfflineQueue().filter((q) => q.clientTxId !== clientTxId);
  saveOfflineQueue(next);
  return next;
}
