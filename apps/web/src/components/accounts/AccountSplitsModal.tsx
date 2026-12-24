import React, { useEffect, useState, useMemo } from 'react';
import { X, Scale, CheckCircle2, AlertCircle, RefreshCw } from 'lucide-react';
import type {
  AccountDTO,
  AccountMemberDTO,
  AccountSplitsOverviewDTO,
  SplitMode,
  TransactionDTO,
} from '@koin/shared';
import { useAuthStore } from '../../stores/authStore';
import { useAccountStore } from '../../stores/accountStore';
import { apiRequest } from '../../lib/api';
import { formatMoney } from '../../lib/currency';
import { ModalPortal } from '../common/ModalPortal';

interface AccountSplitsModalProps {
  isOpen: boolean;
  onClose: () => void;
  account: AccountDTO | null;
}

export const AccountSplitsModal: React.FC<AccountSplitsModalProps> = ({
  isOpen,
  onClose,
  account,
}) => {
  const { activeProfile } = useAuthStore();
  const { fetchMembers } = useAccountStore();

  const [overview, setOverview] = useState<AccountSplitsOverviewDTO | null>(null);
  const [members, setMembers] = useState<AccountMemberDTO[]>([]);
  const [recentExpenses, setRecentExpenses] = useState<TransactionDTO[]>([]);
  const [selectedTxId, setSelectedTxId] = useState('');
  const [mode, setMode] = useState<SplitMode>('equal');
  const [selectedMemberIds, setSelectedMemberIds] = useState<string[]>([]);
  const [customValues, setCustomValues] = useState<Record<string, string>>({});
  const [isLoading, setIsLoading] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState<string | null>(null);

  const loadData = async () => {
    if (!account || !activeProfile) return;
    setIsLoading(true);
    setErrorMsg(null);
    try {
      const headers = { 'X-Profile-ID': activeProfile.id };
      const [ovRes, memList, txRes] = await Promise.all([
        apiRequest<any>(`/splits/account/${account.id}`, { headers }),
        fetchMembers(account.id),
        apiRequest<any>(`/transactions?accountId=${account.id}&type=expense&limit=25`, { headers }),
      ]);
      const ovData = (ovRes?.data || ovRes) as AccountSplitsOverviewDTO;
      setOverview(ovData);

      const accepted = (memList || []).filter((m) => m.profileId && m.status === 'accepted');
      setMembers(accepted);
      setSelectedMemberIds(accepted.map((m) => m.profileId as string));

      const txs: TransactionDTO[] = txRes?.items || (Array.isArray(txRes) ? txRes : txRes?.data || []);
      setRecentExpenses(txs);
      if (txs.length > 0 && !txs.some((t) => t.id === selectedTxId)) {
        setSelectedTxId(txs[0].id);
      }
    } catch (err: any) {
      setErrorMsg(err.message || 'Error al cargar divisiones de la cuenta.');
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    if (isOpen && account) {
      setSuccessMsg(null);
      setErrorMsg(null);
      loadData();
    }
  }, [isOpen, account?.id]);

  const selectedTx = useMemo(
    () => recentExpenses.find((t) => t.id === selectedTxId) || null,
    [recentExpenses, selectedTxId]
  );

  if (!isOpen || !account) return null;

  const toggleMember = (pid: string) => {
    setSelectedMemberIds((prev) =>
      prev.includes(pid) ? prev.filter((id) => id !== pid) : [...prev, pid]
    );
  };

  const handleSaveSplit = async () => {
    if (!selectedTxId || !activeProfile) {
      setErrorMsg('Selecciona un gasto para dividir.');
      return;
    }
    if (selectedMemberIds.length === 0) {
      setErrorMsg('Selecciona al menos un miembro.');
      return;
    }

    setIsSaving(true);
    setErrorMsg(null);
    setSuccessMsg(null);

    try {
      const participants = selectedMemberIds.map((pid) => {
        if (mode === 'percentage') {
          return { profileId: pid, percentage: parseFloat(customValues[pid] || '0') };
        }
        if (mode === 'exact') {
          return { profileId: pid, amount: (parseFloat(customValues[pid] || '0') || 0).toFixed(2) };
        }
        return { profileId: pid };
      });

      const res = await apiRequest<any>('/splits', {
        method: 'POST',
        headers: { 'X-Profile-ID': activeProfile.id },
        body: JSON.stringify({
          transactionId: selectedTxId,
          mode,
          participants,
        }),
      });
      const ov = (res?.data || res) as AccountSplitsOverviewDTO;
      setOverview(ov);
      setSuccessMsg('División de gasto guardada correctamente.');
    } catch (err: any) {
      setErrorMsg(err.message || 'No se pudo guardar la división.');
    } finally {
      setIsSaving(false);
    }
  };

  const handleSettle = async (fromProfileId: string, toProfileId: string) => {
    if (!activeProfile) return;
    setIsSaving(true);
    setErrorMsg(null);
    setSuccessMsg(null);

    try {
      await apiRequest('/splits/settle', {
        method: 'POST',
        headers: { 'X-Profile-ID': activeProfile.id },
        body: JSON.stringify({
          accountId: account.id,
          fromProfileId,
          toProfileId,
          recordTransaction: false,
        }),
      });
      await loadData();
      setSuccessMsg('Saldo marcado como liquidado.');
    } catch (err: any) {
      setErrorMsg(err.message || 'Error al liquidar el saldo.');
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <ModalPortal>
      <div className="fixed inset-0 w-screen h-screen z-50 bg-background/80 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto">
        <div className="w-full max-w-2xl bg-background border border-border/60 shadow-2xl flex flex-col max-h-[90vh] overflow-hidden animate-in fade-in zoom-in-95 duration-150">
          <div className="px-5 py-4 border-b border-border/40 flex items-center justify-between">
            <div className="flex items-center gap-2.5">
              <Scale className="w-4 h-4 text-muted-foreground" />
              <div>
                <h2 className="text-sm font-bold tracking-tight">División y Liquidación</h2>
                <p className="text-[11px] text-muted-foreground font-mono">
                  {account.name} ({account.currency})
                </p>
              </div>
            </div>
            <button onClick={onClose} className="p-1 text-muted-foreground hover:text-foreground">
              <X className="w-4 h-4" />
            </button>
          </div>

          <div className="p-5 overflow-y-auto space-y-5 text-xs">
            {successMsg && (
              <div className="p-2.5 border border-emerald-500/30 bg-emerald-500/10 text-emerald-500 flex items-center gap-2">
                <CheckCircle2 className="w-4 h-4 shrink-0" />
                <span>{successMsg}</span>
              </div>
            )}
            {errorMsg && (
              <div className="p-2.5 border border-rose-500/30 bg-rose-500/10 text-rose-500 flex items-center gap-2">
                <AlertCircle className="w-4 h-4 shrink-0" />
                <span>{errorMsg}</span>
              </div>
            )}

            {isLoading ? (
              <div className="py-8 text-center text-muted-foreground font-mono">
                <RefreshCw className="w-4 h-4 animate-spin mx-auto mb-2" />
                Cargando balance compartido...
              </div>
            ) : (
              <>
                {/* Section 1: Settlement Balances */}
                <div className="border border-border/40 p-4 space-y-2.5">
                  <h3 className="text-[11px] font-bold uppercase tracking-wider text-muted-foreground">
                    1. Balance de Liquidación
                  </h3>
                  {!overview || overview.balances.length === 0 ? (
                    <p className="text-[11px] font-mono text-muted-foreground">
                      Todos los saldos compartidos están al día.
                    </p>
                  ) : (
                    <div className="divide-y divide-border/20">
                      {overview.balances.map((b, idx) => (
                        <div key={idx} className="py-2 flex items-center justify-between gap-3">
                          <span className="text-xs text-foreground">
                            <strong>{b.fromProfileName}</strong> le debe{' '}
                            <strong className="font-mono text-rose-500">
                              {formatMoney(b.amount, b.currency)}
                            </strong>{' '}
                            a <strong>{b.toProfileName}</strong>
                          </span>
                          <button
                            type="button"
                            disabled={isSaving}
                            onClick={() => handleSettle(b.fromProfileId, b.toProfileId)}
                            className="px-3 py-1 border border-emerald-500/40 text-emerald-500 hover:bg-emerald-500/10 text-[11px] font-semibold transition-colors disabled:opacity-50"
                          >
                            Liquidar
                          </button>
                        </div>
                      ))}
                    </div>
                  )}
                </div>

                {/* Section 2: Split an Expense */}
                <div className="border border-border/40 p-4 space-y-3">
                  <h3 className="text-[11px] font-bold uppercase tracking-wider text-muted-foreground">
                    2. Dividir un Gasto Compartido
                  </h3>

                  {recentExpenses.length === 0 ? (
                    <p className="text-[11px] font-mono text-muted-foreground">
                      No hay gastos registrados en esta cuenta para dividir.
                    </p>
                  ) : (
                    <>
                      <select
                        value={selectedTxId}
                        onChange={(e) => setSelectedTxId(e.target.value)}
                        className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-xs text-foreground"
                      >
                        {recentExpenses.map((t) => (
                          <option key={t.id} value={t.id} className="bg-background text-foreground">
                            {t.date.slice(0, 10)} · {t.note || t.categoryName || 'Gasto'} — {formatMoney(t.amount, t.currency)}
                          </option>
                        ))}
                      </select>

                      <div className="flex flex-wrap gap-1.5">
                        {[
                          { key: 'equal' as const, label: 'Partes iguales' },
                          { key: 'percentage' as const, label: 'Porcentaje (%)' },
                          { key: 'exact' as const, label: 'Monto exacto' },
                        ].map((m) => (
                          <button
                            key={m.key}
                            type="button"
                            onClick={() => setMode(m.key)}
                            className={`px-2.5 py-1 border text-[11px] transition-colors ${
                              mode === m.key
                                ? 'border-foreground/40 bg-muted/25 text-foreground font-semibold'
                                : 'border-border/40 text-muted-foreground hover:text-foreground'
                            }`}
                          >
                            {m.label}
                          </button>
                        ))}
                      </div>

                      <div className="divide-y divide-border/20 border border-border/30">
                        {members.map((m) => {
                          const pid = m.profileId as string;
                          const checked = selectedMemberIds.includes(pid);
                          return (
                            <div key={m.id} className="px-3 py-2 flex items-center justify-between gap-3">
                              <label className="flex items-center gap-2 cursor-pointer">
                                <input
                                  type="checkbox"
                                  checked={checked}
                                  onChange={() => toggleMember(pid)}
                                  className="accent-primary"
                                />
                                <span className="text-foreground font-medium">
                                  {m.profileName || m.invitedEmail || 'Miembro'}
                                </span>
                              </label>
                              {checked && mode !== 'equal' && (
                                <input
                                  type="number"
                                  step="any"
                                  min="0"
                                  value={customValues[pid] || ''}
                                  onChange={(e) =>
                                    setCustomValues((prev) => ({ ...prev, [pid]: e.target.value }))
                                  }
                                  placeholder={mode === 'percentage' ? '%' : account.currency}
                                  className="w-24 px-2 py-1 bg-muted/20 border border-border/60 text-right font-mono text-[11px]"
                                />
                              )}
                              {checked && mode === 'equal' && selectedTx && (
                                <span className="text-[11px] font-mono text-muted-foreground">
                                  ≈ {formatMoney(parseFloat(selectedTx.amount) / Math.max(1, selectedMemberIds.length), account.currency)}
                                </span>
                              )}
                            </div>
                          );
                        })}
                      </div>

                      <div className="flex justify-end">
                        <button
                          type="button"
                          disabled={isSaving || selectedMemberIds.length === 0}
                          onClick={handleSaveSplit}
                          className="px-4 py-2 bg-primary text-primary-foreground text-xs font-semibold disabled:opacity-50"
                        >
                          Guardar División
                        </button>
                      </div>
                    </>
                  )}
                </div>

                {/* Section 3: History */}
                <div className="border border-border/40 p-4 space-y-2.5">
                  <h3 className="text-[11px] font-bold uppercase tracking-wider text-muted-foreground">
                    3. Historial de Divisiones
                  </h3>
                  {!overview || overview.splits.length === 0 ? (
                    <p className="text-[11px] font-mono text-muted-foreground">
                      Aún no hay gastos divididos en esta cuenta.
                    </p>
                  ) : (
                    <div className="divide-y divide-border/20 max-h-48 overflow-y-auto">
                      {overview.splits.map((sp) => (
                        <div key={sp.id} className="py-2 flex items-center justify-between gap-3">
                          <div className="min-w-0">
                            <p className="text-foreground truncate">
                              {sp.owedByProfileName || 'Perfil'} → {sp.paidByProfileName || 'Perfil'}
                              {sp.transactionNote && (
                                <span className="text-muted-foreground"> · {sp.transactionNote}</span>
                              )}
                            </p>
                            <p className="text-[10px] font-mono text-muted-foreground">
                              {sp.transactionDate || '—'} · {sp.isSettled ? 'Liquidado' : 'Pendiente'}
                            </p>
                          </div>
                          <span
                            className={`font-mono font-semibold shrink-0 ${
                              sp.isSettled ? 'text-muted-foreground line-through' : 'text-foreground'
                            }`}
                          >
                            {formatMoney(sp.amount, overview.currency)}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </>
            )}
          </div>
        </div>
      </div>
    </ModalPortal>
  );
};
