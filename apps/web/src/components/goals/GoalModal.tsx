import React, { useState, useEffect } from 'react';
import { X, Check } from 'lucide-react';
import { SUPPORTED_CURRENCIES } from '@koin/shared';
import type { SavingsGoalDTO, CreateSavingsGoalInput, UpdateSavingsGoalInput } from '@koin/shared';
import { useAuthStore } from '../../stores/authStore';
import { useAccountStore } from '../../stores/accountStore';
import { KoinIcon } from '../../lib/icons';
import { CurrencyInput } from '../common/CurrencyInput';
import { ModalPortal } from '../common/ModalPortal';

const GOAL_ICONS = ['PiggyBank', 'Plane', 'Home', 'Shield', 'Laptop', 'Car', 'GraduationCap', 'Heart', 'Briefcase', 'Target'];
const GOAL_COLORS = ['#10B981', '#3B82F6', '#8B5CF6', '#F59E0B', '#14B8A6', '#6366F1', '#F97316', '#EC4899'];

interface GoalModalProps {
  isOpen: boolean;
  onClose: () => void;
  goalToEdit?: SavingsGoalDTO | null;
  onSaveCreate: (input: CreateSavingsGoalInput) => Promise<void>;
  onSaveUpdate: (id: string, input: UpdateSavingsGoalInput) => Promise<void>;
}

export const GoalModal: React.FC<GoalModalProps> = ({
  isOpen,
  onClose,
  goalToEdit,
  onSaveCreate,
  onSaveUpdate,
}) => {
  const { activeProfile } = useAuthStore();
  const { accounts } = useAccountStore();
  const isEditing = !!goalToEdit;

  const [name, setName] = useState('');
  const [targetAmount, setTargetAmount] = useState('');
  const [initialAmount, setInitialAmount] = useState('0');
  const [currency, setCurrency] = useState(activeProfile?.baseCurrency || 'USD');
  const [accountId, setAccountId] = useState('');
  const [targetDate, setTargetDate] = useState('');
  const [icon, setIcon] = useState('PiggyBank');
  const [color, setColor] = useState('#10B981');
  const [notes, setNotes] = useState('');
  const [isSaving, setIsSaving] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    if (goalToEdit) {
      setName(goalToEdit.name);
      setTargetAmount(goalToEdit.targetAmount);
      setInitialAmount('0');
      setCurrency(goalToEdit.currency);
      setAccountId(goalToEdit.accountId || '');
      setTargetDate(goalToEdit.targetDate || '');
      setIcon(goalToEdit.icon || 'PiggyBank');
      setColor(goalToEdit.color || '#10B981');
      setNotes(goalToEdit.notes || '');
    } else {
      setName('');
      setTargetAmount('');
      setInitialAmount('0');
      setCurrency(activeProfile?.baseCurrency || 'USD');
      setAccountId('');
      setTargetDate('');
      setIcon('PiggyBank');
      setColor('#10B981');
      setNotes('');
    }
    setErrorMsg(null);
  }, [goalToEdit, isOpen, activeProfile?.baseCurrency]);

  if (!isOpen) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg(null);
    const trimmed = name.trim();
    const targetNum = parseFloat(targetAmount);
    if (!trimmed) {
      setErrorMsg('Ingresa un nombre para el bolsillo o meta.');
      return;
    }
    if (isNaN(targetNum) || targetNum <= 0) {
      setErrorMsg('El monto objetivo debe ser mayor a cero.');
      return;
    }

    setIsSaving(true);
    try {
      if (isEditing && goalToEdit) {
        await onSaveUpdate(goalToEdit.id, {
          name: trimmed,
          targetAmount: targetNum.toFixed(2),
          currency,
          accountId: accountId || null,
          targetDate: targetDate || '',
          icon,
          color,
          notes: notes.trim() || null,
        });
      } else {
        const initNum = Math.max(0, parseFloat(initialAmount) || 0);
        await onSaveCreate({
          name: trimmed,
          targetAmount: targetNum.toFixed(2),
          initialAmount: initNum > 0 ? initNum.toFixed(2) : undefined,
          currency,
          accountId: accountId || null,
          targetDate: targetDate || null,
          icon,
          color,
          notes: notes.trim() || undefined,
        });
      }
      onClose();
    } catch (err: any) {
      setErrorMsg(err.message || 'Error al guardar la meta de ahorro.');
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <ModalPortal>
      <div className="fixed inset-0 w-screen h-screen z-50 bg-background/80 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto">
        <div className="w-full max-w-md bg-background border border-border/60 shadow-2xl flex flex-col max-h-[92vh] overflow-hidden animate-in fade-in zoom-in-95 duration-150">
          <div className="px-5 py-4 border-b border-border/40 flex items-center justify-between">
            <div className="flex items-center gap-2.5">
              <div
                className="w-8 h-8 rounded-full border flex items-center justify-center"
                style={{ backgroundColor: `${color}18`, borderColor: `${color}45`, color }}
              >
                <KoinIcon name={icon} className="w-4 h-4" />
              </div>
              <div>
                <h2 className="text-sm font-bold tracking-tight">
                  {isEditing ? 'Editar Meta de Ahorro' : 'Nuevo Bolsillo / Meta'}
                </h2>
                <p className="text-[11px] text-muted-foreground font-mono">
                  Fondo objetivo con seguimiento mensual
                </p>
              </div>
            </div>
            <button onClick={onClose} className="p-1 text-muted-foreground hover:text-foreground">
              <X className="w-4 h-4" />
            </button>
          </div>

          <form onSubmit={handleSubmit} className="p-5 overflow-y-auto space-y-4 text-xs">
            {errorMsg && (
              <div className="p-2.5 border border-rose-500/40 bg-rose-500/10 text-rose-500 text-xs">
                {errorMsg}
              </div>
            )}

            <div className="space-y-1.5">
              <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                Nombre del bolsillo
              </label>
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Ej. Fondo de emergencia, Viaje, Impuestos..."
                className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary"
                required
              />
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                  Monto objetivo
                </label>
                <CurrencyInput
                  value={targetAmount}
                  onChange={setTargetAmount}
                  currency={currency}
                  placeholder="0.00"
                  className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground font-mono text-xs focus:outline-none focus:border-primary"
                />
              </div>

              <div className="space-y-1.5">
                <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                  Divisa
                </label>
                <select
                  value={currency}
                  onChange={(e) => setCurrency(e.target.value)}
                  className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary"
                >
                  {Object.values(SUPPORTED_CURRENCIES).map((c) => (
                    <option key={c.code} value={c.code} className="bg-background text-foreground">
                      {c.code} — {c.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            {!isEditing && (
              <div className="space-y-1.5">
                <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                  Aporte inicial (opcional)
                </label>
                <CurrencyInput
                  value={initialAmount}
                  onChange={setInitialAmount}
                  currency={currency}
                  placeholder="0.00"
                  className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground font-mono text-xs focus:outline-none focus:border-primary"
                />
              </div>
            )}

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                  Fecha objetivo (opcional)
                </label>
                <input
                  type="date"
                  value={targetDate}
                  onChange={(e) => setTargetDate(e.target.value)}
                  className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground font-mono text-xs focus:outline-none focus:border-primary"
                />
              </div>

              <div className="space-y-1.5">
                <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                  Cuenta vinculada (opcional)
                </label>
                <select
                  value={accountId}
                  onChange={(e) => setAccountId(e.target.value)}
                  className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary"
                >
                  <option value="" className="bg-background text-foreground">Sin vincular</option>
                  {accounts.map((a) => (
                    <option key={a.id} value={a.id} className="bg-background text-foreground">
                      {a.name} ({a.currency})
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="space-y-1.5">
              <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                Icono
              </label>
              <div className="grid grid-cols-5 gap-2">
                {GOAL_ICONS.map((ic) => (
                  <button
                    key={ic}
                    type="button"
                    onClick={() => setIcon(ic)}
                    className={`p-2 border flex items-center justify-center transition-colors ${
                      icon === ic
                        ? 'border-foreground/50 bg-muted/30 text-foreground'
                        : 'border-border/40 text-muted-foreground hover:text-foreground'
                    }`}
                  >
                    <KoinIcon name={ic} className="w-4 h-4" />
                  </button>
                ))}
              </div>
            </div>

            <div className="space-y-1.5">
              <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                Color
              </label>
              <div className="flex items-center gap-2 flex-wrap">
                {GOAL_COLORS.map((hex) => (
                  <button
                    key={hex}
                    type="button"
                    onClick={() => setColor(hex)}
                    className={`w-6 h-6 rounded-full border transition-transform ${
                      color === hex ? 'ring-2 ring-foreground ring-offset-2 ring-offset-background scale-110' : ''
                    }`}
                    style={{ backgroundColor: hex }}
                  />
                ))}
              </div>
            </div>

            <div className="space-y-1.5">
              <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                Nota (opcional)
              </label>
              <input
                type="text"
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Detalle o propósito del ahorro"
                className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary"
              />
            </div>

            <div className="pt-3 border-t border-border/40 flex items-center justify-end gap-2">
              <button
                type="button"
                onClick={onClose}
                className="px-4 py-2 border border-border/50 text-muted-foreground hover:text-foreground text-xs font-semibold"
              >
                Cancelar
              </button>
              <button
                type="submit"
                disabled={isSaving}
                className="px-4 py-2 bg-primary text-primary-foreground text-xs font-semibold flex items-center gap-1.5 disabled:opacity-50"
              >
                <Check className="w-3.5 h-3.5" />
                <span>{isEditing ? 'Guardar Cambios' : 'Crear Bolsillo'}</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </ModalPortal>
  );
};
