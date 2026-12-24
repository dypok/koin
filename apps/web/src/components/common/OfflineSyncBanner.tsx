import React, { useEffect } from 'react';
import { WifiOff, RefreshCw, CloudUpload } from 'lucide-react';
import { useOfflineStore } from '../../stores/offlineStore';
import { useAccountStore } from '../../stores/accountStore';
import { useTransactionStore } from '../../stores/transactionStore';
import { useAuthStore } from '../../stores/authStore';

export const OfflineSyncBanner: React.FC = () => {
  const { isOnline, queue, isSyncing, setOnline, flushQueue } = useOfflineStore();
  const { activeProfile } = useAuthStore();
  const { fetchAccounts } = useAccountStore();
  const { fetchTransactions } = useTransactionStore();

  useEffect(() => {
    if (typeof window === 'undefined') return;

    const handleOnline = () => {
      setOnline(true);
      flushQueue(() => {
        if (activeProfile?.id) {
          fetchAccounts(activeProfile.id);
          fetchTransactions({}, activeProfile.id);
        }
      });
    };
    const handleOffline = () => setOnline(false);

    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);

    // Attempt syncing leftover items on mount if online
    if (navigator.onLine && queue.length > 0) {
      handleOnline();
    }

    return () => {
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
    };
  }, [activeProfile?.id]);

  if (isOnline && queue.length === 0 && !isSyncing) {
    return null;
  }

  return (
    <div
      className={`px-4 py-2 border-b text-xs flex items-center justify-between gap-3 ${
        !isOnline
          ? 'bg-amber-500/10 border-amber-500/30 text-amber-300'
          : 'bg-sky-500/10 border-sky-500/30 text-sky-300'
      }`}
    >
      <div className="flex items-center gap-2 min-w-0">
        {!isOnline ? (
          <WifiOff className="w-3.5 h-3.5 shrink-0" />
        ) : (
          <CloudUpload className="w-3.5 h-3.5 shrink-0" />
        )}
        <span className="truncate">
          {!isOnline
            ? `Sin conexión. ${queue.length > 0 ? `${queue.length} movimiento(s) en cola para sincronizar.` : 'Los nuevos movimientos se guardarán localmente.'}`
            : isSyncing
              ? `Sincronizando ${queue.length} movimiento(s) pendiente(s)...`
              : `${queue.length} movimiento(s) pendientes de sincronizar.`}
        </span>
      </div>
      {isOnline && queue.length > 0 && !isSyncing && (
        <button
          type="button"
          onClick={() =>
            flushQueue(() => {
              if (activeProfile?.id) {
                fetchAccounts(activeProfile.id);
                fetchTransactions({}, activeProfile.id);
              }
            })
          }
          className="inline-flex items-center gap-1 px-2.5 py-1 border border-current text-[11px] font-semibold shrink-0 hover:opacity-80"
        >
          <RefreshCw className="w-3 h-3" />
          <span>Sincronizar</span>
        </button>
      )}
    </div>
  );
};
