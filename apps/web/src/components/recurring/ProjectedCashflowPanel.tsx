import React, { useEffect, useState } from 'react';
import { CalendarClock, RefreshCw, ArrowUpRight, ArrowDownLeft } from 'lucide-react';
import { useAuthStore } from '../../stores/authStore';
import { useRecurringStore } from '../../stores/recurringStore';
import { useAccountStore } from '../../stores/accountStore';
import { useTransactionStore } from '../../stores/transactionStore';
import { formatMoney } from '../../lib/currency';
import { hapticFeedback } from '../../lib/haptics';

export const ProjectedCashflowPanel: React.FC = () => {
  const { activeProfile } = useAuthStore();
  const { projection, isLoadingProjection, fetchProjection, processDueRules } = useRecurringStore();
  const { fetchAccounts } = useAccountStore();
  const { fetchTransactions } = useTransactionStore();

  const [days, setDays] = useState<number>(30);
  const [isProcessing, setIsProcessing] = useState(false);
  const [processMessage, setProcessMessage] = useState<string | null>(null);

  const baseCurrency = projection?.currency || activeProfile?.baseCurrency || 'USD';

  useEffect(() => {
    if (activeProfile?.id) {
      fetchProjection(days, activeProfile.id);
    }
  }, [activeProfile?.id, days, fetchProjection]);

  const handleProcessDue = async () => {
    setIsProcessing(true);
    setProcessMessage(null);
    hapticFeedback.light();
    try {
      const count = await processDueRules();
      if (activeProfile?.id) {
        await Promise.all([
          fetchProjection(days, activeProfile.id),
          fetchAccounts(activeProfile.id),
          fetchTransactions({ limit: 50 }, activeProfile.id),
        ]);
      }
      setProcessMessage(
        count > 0
          ? `${count} compromiso${count === 1 ? '' : 's'} vencido${count === 1 ? '' : 's'} aplicado${count === 1 ? '' : 's'}.`
          : 'No hay compromisos vencidos pendientes por aplicar.'
      );
    } finally {
      setIsProcessing(false);
    }
  };

  const freeBalanceNum = parseFloat(projection?.projectedFreeBalance || '0');
  const formatDateShort = (dateStr: string) => {
    const [y, m, d] = dateStr.split('-').map(Number);
    if (!y || !m || !d) return dateStr;
    return new Intl.DateTimeFormat('es-CO', { day: '2-digit', month: 'short' }).format(
      new Date(y, m - 1, d)
    );
  };

  return (
    <div className="border border-border/40 bg-background p-4 space-y-4">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border/30 pb-3">
        <div>
          <h3 className="text-xs font-bold uppercase tracking-wider text-foreground flex items-center gap-2">
            <CalendarClock className="w-4 h-4 text-primary" />
            <span>Flujo Proyectado a {days} Días</span>
          </h3>
          <p className="text-[11px] text-muted-foreground mt-0.5">
            Saldo libre estimado después de aplicar ingresos fijos, gastos recurrentes y cuotas próximas.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center border border-border/50 bg-muted/10 p-0.5 text-[11px] font-mono">
            {[15, 30, 60].map((d) => (
              <button
                key={d}
                type="button"
                onClick={() => setDays(d)}
                className={`px-2 py-0.5 transition-colors ${
                  days === d
                    ? 'bg-foreground text-background font-semibold'
                    : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                {d}d
              </button>
            ))}
          </div>

          <button
            type="button"
            onClick={handleProcessDue}
            disabled={isProcessing}
            className="px-2.5 py-1 border border-border/50 hover:border-primary/50 text-[11px] font-medium text-muted-foreground hover:text-primary flex items-center gap-1.5 transition-colors disabled:opacity-50"
          >
            <RefreshCw className={`w-3 h-3 ${isProcessing ? 'animate-spin' : ''}`} />
            <span>Procesar vencidos</span>
          </button>
        </div>
      </div>

      {processMessage && (
        <div className="p-2.5 border border-border/60 bg-muted/15 text-foreground text-[11px] font-mono">
          {processMessage}
        </div>
      )}

      {/* KPI Strip */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 text-xs">
        <div className="p-3 border border-border/30 bg-muted/5">
          <span className="text-[10px] font-mono uppercase text-muted-foreground block">Saldo Actual</span>
          <span className="text-sm font-mono font-bold text-foreground mt-0.5 block">
            {formatMoney(projection?.currentBalance || 0, baseCurrency)}
          </span>
        </div>
        <div className="p-3 border border-border/30 bg-muted/5">
          <span className="text-[10px] font-mono uppercase text-muted-foreground block">Ingresos (+{days}d)</span>
          <span className="text-sm font-mono font-bold text-emerald-500 mt-0.5 block">
            +{formatMoney(projection?.projectedIncome || 0, baseCurrency)}
          </span>
        </div>
        <div className="p-3 border border-border/30 bg-muted/5">
          <span className="text-[10px] font-mono uppercase text-muted-foreground block">Compromisos (-{days}d)</span>
          <span className="text-sm font-mono font-bold text-rose-500 mt-0.5 block">
            -{formatMoney(projection?.projectedExpense || 0, baseCurrency)}
          </span>
        </div>
        <div className="p-3 border border-border/30 bg-muted/5">
          <span className="text-[10px] font-mono uppercase text-muted-foreground block">Saldo Libre Estimado</span>
          <span
            className={`text-sm font-mono font-bold mt-0.5 block ${
              freeBalanceNum < 0 ? 'text-rose-500' : 'text-emerald-500'
            }`}
          >
            {formatMoney(projection?.projectedFreeBalance || 0, baseCurrency)}
          </span>
        </div>
      </div>

      {/* Upcoming list */}
      {isLoadingProjection ? (
        <div className="py-4 text-center text-[11px] font-mono text-muted-foreground">
          Calculando vencimientos próximos...
        </div>
      ) : !projection || projection.items.length === 0 ? (
        <div className="py-3 text-center text-[11px] font-mono text-muted-foreground border-t border-border/20">
          No hay ingresos fijos ni compromisos programados en los próximos {days} días.
        </div>
      ) : (
        <div className="border-t border-border/30 divide-y divide-border/20 max-h-56 overflow-y-auto">
          {projection.items.map((item, idx) => {
            const isIncome = item.type === 'income';
            return (
              <div
                key={`${item.ruleId}-${item.dueDate}-${idx}`}
                className="py-2 px-1 flex items-center justify-between gap-3 text-xs hover:bg-muted/10 transition-colors"
              >
                <div className="flex items-center gap-2.5 min-w-0">
                  <span className="text-[10px] font-mono text-muted-foreground w-14 shrink-0 uppercase">
                    {formatDateShort(item.dueDate)}
                  </span>
                  {isIncome ? (
                    <ArrowDownLeft className="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                  ) : (
                    <ArrowUpRight className="w-3.5 h-3.5 text-rose-500 shrink-0" />
                  )}
                  <div className="min-w-0">
                    <p className="font-semibold text-foreground truncate">
                      {item.name}
                      {item.isInstallment && item.nextInstallment && item.totalInstallments && (
                        <span className="ml-1.5 text-[10px] font-mono text-purple-400 font-normal">
                          Cuota {item.nextInstallment}/{item.totalInstallments}
                        </span>
                      )}
                    </p>
                    <p className="text-[10px] text-muted-foreground truncate font-mono">
                      {item.accountName || 'Cuenta'}
                    </p>
                  </div>
                </div>
                <span
                  className={`font-mono font-semibold shrink-0 ${
                    isIncome ? 'text-emerald-500' : 'text-foreground'
                  }`}
                >
                  {isIncome ? '+' : '-'}
                  {formatMoney(item.baseAmount, baseCurrency)}
                </span>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};
