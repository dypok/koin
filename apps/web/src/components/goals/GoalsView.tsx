import React, { useEffect, useState, useMemo } from 'react';
import { Plus, Edit2, Trash2, ArrowUpCircle, ArrowDownCircle, PiggyBank, CheckCircle2, AlertTriangle } from 'lucide-react';
import type { SavingsGoalDTO } from '@koin/shared';
import { useAuthStore } from '../../stores/authStore';
import { useAccountStore } from '../../stores/accountStore';
import { useGoalStore } from '../../stores/goalStore';
import { useTransactionStore } from '../../stores/transactionStore';
import { KoinIcon } from '../../lib/icons';
import { formatMoney, convertMoney } from '../../lib/currency';
import { hapticFeedback } from '../../lib/haptics';
import { GoalModal } from './GoalModal';
import { ConfirmModal } from '../common/ConfirmModal';
import { CurrencyInput } from '../common/CurrencyInput';

export const GoalsView: React.FC = () => {
  const { activeProfile } = useAuthStore();
  const { fetchAccounts } = useAccountStore();
  const { exchangeRates, fetchExchangeRates } = useTransactionStore();
  const { goals, isLoading, error, fetchGoals, createGoal, updateGoal, deleteGoal, contributeGoal } = useGoalStore();

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [goalToEdit, setGoalToEdit] = useState<SavingsGoalDTO | null>(null);
  const [goalToDelete, setGoalToDelete] = useState<SavingsGoalDTO | null>(null);
  const [contribGoalId, setContribGoalId] = useState<string | null>(null);
  const [contribType, setContribType] = useState<'deposit' | 'withdraw'>('deposit');
  const [contribAmount, setContribAmount] = useState('');
  const [contribNote, setContribNote] = useState('');
  const [actionError, setActionError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const baseCurrency = activeProfile?.baseCurrency || 'USD';

  useEffect(() => {
    fetchExchangeRates();
    if (activeProfile?.id) {
      fetchGoals(activeProfile.id);
      fetchAccounts(activeProfile.id);
    }
  }, [activeProfile?.id, fetchGoals, fetchAccounts, fetchExchangeRates]);

  const totals = useMemo(() => {
    let saved = 0;
    let target = 0;
    goals.forEach((g) => {
      saved += convertMoney(g.currentAmount, g.currency, baseCurrency, exchangeRates);
      target += convertMoney(g.targetAmount, g.currency, baseCurrency, exchangeRates);
    });
    const remaining = Math.max(0, target - saved);
    const pct = target > 0 ? Math.min(100, Math.round((saved / target) * 100)) : 0;
    return { saved, target, remaining, pct };
  }, [goals, baseCurrency, exchangeRates]);

  const handleOpenContrib = (goalId: string, type: 'deposit' | 'withdraw') => {
    setActionError(null);
    setContribGoalId(goalId);
    setContribType(type);
    setContribAmount('');
    setContribNote('');
  };

  const handleSubmitContrib = async (goal: SavingsGoalDTO) => {
    const num = parseFloat(contribAmount);
    if (isNaN(num) || num <= 0) {
      setActionError('Ingresa un monto válido mayor a cero.');
      return;
    }
    setIsSubmitting(true);
    setActionError(null);
    try {
      await contributeGoal(
        goal.id,
        {
          amount: num.toFixed(2),
          type: contribType,
          note: contribNote.trim() || undefined,
        },
        activeProfile?.id
      );
      hapticFeedback.success();
      setContribGoalId(null);
      setContribAmount('');
      setContribNote('');
    } catch (err: any) {
      hapticFeedback.error();
      setActionError(err.message || 'No se pudo registrar el movimiento en la meta.');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-200 max-w-full overflow-hidden">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border/40 pb-4">
        <div>
          <h2 className="text-base font-semibold tracking-tight">Bolsillos y Metas de Ahorro</h2>
          <p className="text-xs text-muted-foreground">
            Separa fondos por objetivo con cálculo automático de aporte mensual sugerido.
          </p>
        </div>

        <button
          type="button"
          onClick={() => {
            setGoalToEdit(null);
            setIsModalOpen(true);
          }}
          className="flex items-center gap-1.5 px-3 py-1.5 bg-primary text-primary-foreground text-xs font-semibold hover:opacity-90 transition-opacity self-start sm:self-auto"
        >
          <Plus className="w-3.5 h-3.5" />
          <span>Nuevo Bolsillo</span>
        </button>
      </div>

      {(error || actionError) && (
        <div className="p-3 bg-rose-500/10 border border-rose-500/20 text-rose-500 text-xs flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 shrink-0" />
          <span>{actionError || error}</span>
        </div>
      )}

      {/* Global KPI Overview */}
      <div className="bg-card border border-border/40 p-4 space-y-4">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div>
            <span className="text-[11px] text-muted-foreground uppercase tracking-wider block">
              Total Ahorrado
            </span>
            <span className="text-sm font-semibold font-mono text-emerald-500 mt-0.5 block">
              {formatMoney(totals.saved, baseCurrency)}
            </span>
          </div>
          <div>
            <span className="text-[11px] text-muted-foreground uppercase tracking-wider block">
              Objetivo Total
            </span>
            <span className="text-sm font-semibold font-mono text-foreground mt-0.5 block">
              {formatMoney(totals.target, baseCurrency)}
            </span>
          </div>
          <div>
            <span className="text-[11px] text-muted-foreground uppercase tracking-wider block">
              Por Acumular
            </span>
            <span className="text-sm font-semibold font-mono text-muted-foreground mt-0.5 block">
              {formatMoney(totals.remaining, baseCurrency)}
            </span>
          </div>
          <div>
            <span className="text-[11px] text-muted-foreground uppercase tracking-wider block">
              Progreso Global
            </span>
            <span className="text-sm font-semibold font-mono text-foreground mt-0.5 block">
              {totals.pct}%
            </span>
          </div>
        </div>

        <div className="w-full h-1 bg-muted/40 overflow-hidden">
          <div
            className="h-full bg-emerald-500 transition-all duration-300"
            style={{ width: `${totals.pct}%` }}
          />
        </div>
      </div>

      {/* Goals list */}
      {isLoading ? (
        <div className="py-12 text-center text-xs text-muted-foreground font-mono">
          Cargando bolsillos de ahorro...
        </div>
      ) : goals.length === 0 ? (
        <div className="border border-border/40 p-10 text-center space-y-3 bg-background">
          <PiggyBank className="w-6 h-6 text-muted-foreground mx-auto" />
          <div>
            <p className="text-xs font-semibold text-foreground">Aún no tienes bolsillos configurados</p>
            <p className="text-[11px] text-muted-foreground mt-0.5">
              Crea una meta para tu fondo de emergencia, viaje o compra planeada.
            </p>
          </div>
          <button
            type="button"
            onClick={() => {
              setGoalToEdit(null);
              setIsModalOpen(true);
            }}
            className="px-4 py-2 border border-border/60 hover:border-foreground/40 text-xs font-semibold text-foreground transition-colors"
          >
            Crear Primer Bolsillo
          </button>
        </div>
      ) : (
        <div className="border border-border/40 divide-y divide-border/30 bg-background">
          {goals.map((g) => {
            const isCompleted = g.status === 'completed' || g.percentage >= 100;
            const isContribOpen = contribGoalId === g.id;

            return (
              <div key={g.id} className="p-4 space-y-3 hover:bg-muted/5 transition-colors">
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                  <div className="flex items-center gap-3 min-w-0">
                    <div
                      className="w-9 h-9 rounded-full border flex items-center justify-center shrink-0"
                      style={{
                        backgroundColor: `${g.color}18`,
                        borderColor: `${g.color}45`,
                        color: g.color,
                      }}
                    >
                      <KoinIcon name={g.icon} className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <span className="text-sm font-bold text-foreground truncate">{g.name}</span>
                        {isCompleted && (
                          <span className="inline-flex items-center gap-1 text-[10px] font-mono text-emerald-500">
                            <CheckCircle2 className="w-3 h-3" />
                            <span>Completada</span>
                          </span>
                        )}
                      </div>
                      <p className="text-[11px] font-mono text-muted-foreground mt-0.5">
                        {g.accountName ? `${g.accountName} · ` : ''}
                        {g.targetDate ? `Meta: ${g.targetDate}` : 'Sin fecha límite'}
                        {g.suggestedMonthlyContribution && !isCompleted && (
                          <span className="text-foreground/80">
                            {' '}· Aporte sugerido: {formatMoney(g.suggestedMonthlyContribution, g.currency)}/mes
                          </span>
                        )}
                      </p>
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center justify-between sm:justify-end gap-3 sm:gap-4 min-w-0 border-t sm:border-t-0 border-border/20 pt-2 sm:pt-0">
                    <div className="text-left sm:text-right min-w-0">
                      <p className="text-xs font-mono font-bold text-foreground">
                        {formatMoney(g.currentAmount, g.currency)}{' '}
                        <span className="text-muted-foreground font-normal">
                          / {formatMoney(g.targetAmount, g.currency)}
                        </span>
                      </p>
                      <p className="text-[10px] font-mono text-muted-foreground">
                        {g.percentage.toFixed(1)}% · Restan {formatMoney(g.remainingAmount, g.currency)}
                      </p>
                    </div>

                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() => handleOpenContrib(g.id, 'deposit')}
                        className="p-1.5 border border-border/40 hover:border-emerald-500/50 text-muted-foreground hover:text-emerald-500 transition-colors"
                        title="Aportar a la meta"
                      >
                        <ArrowUpCircle className="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => handleOpenContrib(g.id, 'withdraw')}
                        className="p-1.5 border border-border/40 hover:border-rose-500/50 text-muted-foreground hover:text-rose-500 transition-colors"
                        title="Retirar de la meta"
                      >
                        <ArrowDownCircle className="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          setGoalToEdit(g);
                          setIsModalOpen(true);
                        }}
                        className="p-1.5 border border-border/40 hover:border-border text-muted-foreground hover:text-foreground transition-colors"
                        title="Editar meta"
                      >
                        <Edit2 className="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => setGoalToDelete(g)}
                        className="p-1.5 border border-border/40 hover:border-rose-500/50 text-muted-foreground hover:text-rose-500 transition-colors"
                        title="Eliminar meta"
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                </div>

                {/* 4px flat progress bar */}
                <div className="w-full h-1 bg-muted/40 overflow-hidden">
                  <div
                    className={`h-full transition-all duration-300 ${isCompleted ? 'bg-emerald-500' : ''}`}
                    style={{
                      width: `${Math.min(100, g.percentage)}%`,
                      backgroundColor: isCompleted ? undefined : g.color,
                    }}
                  />
                </div>

                {/* Inline Deposit / Withdraw Bar */}
                {isContribOpen && (
                  <div className="pt-2 border-t border-border/20 flex flex-col sm:flex-row sm:items-center gap-2">
                    <span className="text-[11px] font-mono font-semibold text-foreground shrink-0">
                      {contribType === 'deposit' ? '+ Aportar' : '- Retirar'}:
                    </span>
                    <CurrencyInput
                      value={contribAmount}
                      onChange={setContribAmount}
                      currency={g.currency}
                      placeholder="0.00"
                      className="w-full sm:w-36 px-2.5 py-1.5 bg-muted/20 border border-border/60 text-xs font-mono text-foreground focus:outline-none focus:border-primary"
                    />
                    <input
                      type="text"
                      value={contribNote}
                      onChange={(e) => setContribNote(e.target.value)}
                      placeholder="Nota opcional..."
                      className="flex-1 px-2.5 py-1.5 bg-muted/20 border border-border/60 text-xs text-foreground focus:outline-none focus:border-primary"
                    />
                    <div className="flex items-center gap-1.5">
                      <button
                        type="button"
                        disabled={isSubmitting}
                        onClick={() => handleSubmitContrib(g)}
                        className="px-3 py-1.5 bg-primary text-primary-foreground text-xs font-semibold disabled:opacity-50"
                      >
                        Confirmar
                      </button>
                      <button
                        type="button"
                        onClick={() => setContribGoalId(null)}
                        className="px-3 py-1.5 border border-border/50 text-xs text-muted-foreground hover:text-foreground"
                      >
                        Cancelar
                      </button>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      <GoalModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        goalToEdit={goalToEdit}
        onSaveCreate={async (input) => {
          await createGoal(input, activeProfile?.id);
        }}
        onSaveUpdate={async (id, input) => {
          await updateGoal(id, input, activeProfile?.id);
        }}
      />

      <ConfirmModal
        isOpen={!!goalToDelete}
        onClose={() => setGoalToDelete(null)}
        onConfirm={async () => {
          if (!goalToDelete) return;
          await deleteGoal(goalToDelete.id, activeProfile?.id);
          setGoalToDelete(null);
        }}
        title="¿Eliminar meta de ahorro?"
        description={
          goalToDelete ? (
            <p>
              Se eliminará el bolsillo <strong className="text-foreground">"{goalToDelete.name}"</strong> y su historial de aportes.
            </p>
          ) : null
        }
        confirmText="Eliminar"
        cancelText="Conservar"
        variant="danger"
      />
    </div>
  );
};
