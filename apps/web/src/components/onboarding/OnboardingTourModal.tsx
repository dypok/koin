import React, { useState, useEffect } from 'react';
import { X, ArrowRight, ArrowLeft, Check, Layers, Zap, Target, User, MessageSquare } from 'lucide-react';
import { useAuthStore } from '../../stores/authStore';
import { useAccountStore } from '../../stores/accountStore';
import { CurrencyInput } from '../common/CurrencyInput';
import { ModalPortal } from '../common/ModalPortal';

interface OnboardingTourModalProps {
  isOpen: boolean;
  onClose: () => void;
  onOpenQuickTransaction?: () => void;
}

const TOTAL_STEPS = 4;

export const OnboardingTourModal: React.FC<OnboardingTourModalProps> = ({
  isOpen,
  onClose,
  onOpenQuickTransaction,
}) => {
  const { activeProfile } = useAuthStore();
  const { accounts, fetchAccounts, updateAccount } = useAccountStore();

  const [step, setStep] = useState(0);
  const [balanceDrafts, setBalanceDrafts] = useState<Record<string, string>>({});
  const [isSavingBalances, setIsSavingBalances] = useState(false);

  useEffect(() => {
    if (isOpen) {
      setStep(0);
      if (activeProfile?.id) {
        fetchAccounts(activeProfile.id);
      }
    }
  }, [isOpen, activeProfile?.id, fetchAccounts]);

  useEffect(() => {
    if (!isOpen) return;
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') handleFinish();
    };
    window.addEventListener('keydown', handleKey);
    return () => window.removeEventListener('keydown', handleKey);
  }, [isOpen, activeProfile?.id]);

  useEffect(() => {
    const map: Record<string, string> = {};
    accounts.slice(0, 3).forEach((a) => {
      map[a.id] = a.initialBalance || '0';
    });
    setBalanceDrafts(map);
  }, [accounts]);

  if (!isOpen) return null;

  const markDone = () => {
    if (typeof window !== 'undefined' && activeProfile?.id) {
      localStorage.setItem(`koin_onboarding_done_${activeProfile.id}`, '1');
    }
  };

  const handleFinish = () => {
    markDone();
    onClose();
  };

  const handleNext = async () => {
    if (step === 1 && activeProfile?.id) {
      // Save modified initial balances cleanly
      const changed = accounts.slice(0, 3).filter((a) => {
        const draft = parseFloat(balanceDrafts[a.id] || '0');
        const original = parseFloat(a.initialBalance || '0');
        return !isNaN(draft) && Math.abs(draft - original) > 0.001;
      });
      if (changed.length > 0) {
        setIsSavingBalances(true);
        try {
          await Promise.all(
            changed.map((a) =>
              updateAccount(
                a.id,
                { initialBalance: (parseFloat(balanceDrafts[a.id] || '0') || 0).toFixed(2) },
                activeProfile.id
              )
            )
          );
          await fetchAccounts(activeProfile.id);
        } finally {
          setIsSavingBalances(false);
        }
      }
    }

    if (step < TOTAL_STEPS - 1) {
      setStep(step + 1);
    } else {
      handleFinish();
    }
  };

  const progressPct = ((step + 1) / TOTAL_STEPS) * 100;
  const baseCurrency = activeProfile?.baseCurrency || 'COP';

  return (
    <ModalPortal>
      <div className="fixed inset-0 w-screen h-screen z-50 bg-background/85 backdrop-blur-sm flex items-center justify-center p-4">
        <div className="w-full max-w-lg bg-background border border-border/60 shadow-2xl flex flex-col overflow-hidden animate-in fade-in zoom-in-95 duration-150">
          {/* 4px Progress bar */}
          <div className="w-full h-1 bg-muted/40">
            <div
              className="h-full bg-primary transition-all duration-300"
              style={{ width: `${progressPct}%` }}
            />
          </div>

          {/* Header */}
          <div className="px-6 py-4 border-b border-border/40 flex items-center justify-between">
            <div>
              <span className="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
                Guía rápida · Paso {step + 1} de {TOTAL_STEPS}
              </span>
              <h2 className="text-sm font-bold tracking-tight text-foreground mt-0.5">
                {step === 0 && 'Bienvenido a Koin'}
                {step === 1 && 'Pon al día tus saldos iniciales'}
                {step === 2 && 'Registra gastos en 2 toques'}
                {step === 3 && 'Tu centro de control financiero'}
              </h2>
            </div>
            <button
              type="button"
              onClick={handleFinish}
              aria-label="Cerrar tutorial"
              className="p-1.5 text-muted-foreground hover:text-foreground transition-colors"
            >
              <X className="w-4 h-4" />
            </button>
          </div>

          {/* Step Content */}
          <div className="p-6 space-y-4 text-xs leading-relaxed text-muted-foreground">
            {step === 0 && (
              <>
                <div className="flex items-start gap-3 p-4 border border-border/40 bg-muted/5">
                  <User className="w-5 h-5 text-foreground shrink-0 mt-0.5" />
                  <div className="space-y-1">
                    <p className="text-foreground font-semibold">
                      Perfiles independientes y moneda base ({baseCurrency})
                    </p>
                    <p>
                      Tu perfil <strong className="text-foreground">{activeProfile?.name || 'Personal'}</strong> separa tus cuentas, movimientos y presupuestos. Puedes crear perfiles aparte para negocio, viajes o familia y protegerlos con PIN.
                    </p>
                  </div>
                </div>
                <p>
                  Aunque tengas cuentas en distintas divisas (por ejemplo <span className="font-mono text-foreground">USD</span> y <span className="font-mono text-foreground">COP</span>), Koin las consolida automáticamente en <strong className="text-foreground">{baseCurrency}</strong> usando la tasa del día.
                </p>
              </>
            )}

            {step === 1 && (
              <>
                <div className="flex items-start gap-3">
                  <Layers className="w-4 h-4 text-foreground shrink-0 mt-0.5" />
                  <p>
                    Ajusta el saldo real con el que empiezas hoy en tus cuentas iniciales. Puedes omitir este paso y cambiarlo cuando quieras desde <strong className="text-foreground">Cuentas Financieras</strong>.
                  </p>
                </div>

                <div className="border border-border/40 divide-y divide-border/30">
                  {accounts.slice(0, 3).map((acc) => (
                    <div key={acc.id} className="p-3 flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <p className="text-xs font-semibold text-foreground truncate">{acc.name}</p>
                        <p className="text-[10px] font-mono text-muted-foreground">{acc.currency}</p>
                      </div>
                      <CurrencyInput
                        value={balanceDrafts[acc.id] ?? '0'}
                        onChange={(val) =>
                          setBalanceDrafts((prev) => ({ ...prev, [acc.id]: val }))
                        }
                        currency={acc.currency}
                        className="w-32 px-2.5 py-1.5 bg-muted/20 border border-border/60 text-right font-mono text-xs text-foreground focus:outline-none focus:border-primary"
                      />
                    </div>
                  ))}
                  {accounts.length === 0 && (
                    <p className="p-3 text-[11px] font-mono text-muted-foreground">
                      Crea tu primera cuenta desde Cuentas Financieras.
                    </p>
                  )}
                </div>
              </>
            )}

            {step === 2 && (
              <>
                <div className="flex items-start gap-3 p-4 border border-border/40 bg-muted/5">
                  <Zap className="w-5 h-5 text-foreground shrink-0 mt-0.5" />
                  <div className="space-y-1">
                    <p className="text-foreground font-semibold">
                      Botón + Nuevo Movimiento (siempre disponible)
                    </p>
                    <p>
                      Digita el monto y toca una de tus categorías frecuentes para guardar al instante. Si te equivocas, verás el botón <strong className="text-foreground">Deshacer</strong> durante 5 segundos.
                    </p>
                  </div>
                </div>
                <ul className="space-y-2 text-xs pl-1">
                  <li className="flex items-center gap-2">
                    <span className="w-1.5 h-1.5 rounded-full bg-rose-500 shrink-0" />
                    <span><strong className="text-foreground">Gastos:</strong> se resaltan en rojo para distinguirlos rápido.</span>
                  </li>
                  <li className="flex items-center gap-2">
                    <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 shrink-0" />
                    <span><strong className="text-foreground">Ingresos:</strong> se muestran en verde.</span>
                  </li>
                  <li className="flex items-center gap-2">
                    <span className="w-1.5 h-1.5 rounded-full bg-sky-400 shrink-0" />
                    <span><strong className="text-foreground">Transferencias:</strong> en azul, incluyendo pagos a tarjeta de crédito.</span>
                  </li>
                </ul>
              </>
            )}

            {step === 3 && (
              <div className="space-y-2.5">
                <div className="p-3 border border-border/40 flex items-start gap-3">
                  <Target className="w-4 h-4 text-emerald-500 shrink-0 mt-0.5" />
                  <div>
                    <p className="text-foreground font-semibold">Presupuestos y Bolsillos</p>
                    <p className="text-[11px]">Define límites mensuales por categoría y metas de ahorro con aporte sugerido.</p>
                  </div>
                </div>
                <div className="p-3 border border-border/40 flex items-start gap-3">
                  <Layers className="w-4 h-4 text-sky-400 shrink-0 mt-0.5" />
                  <div>
                    <p className="text-foreground font-semibold">Compromisos y Proyección a 30 Días</p>
                    <p className="text-[11px]">Programa tu salario, gastos fijos y cuotas para ver tu saldo libre estimado.</p>
                  </div>
                </div>
                <div className="p-3 border border-border/40 flex items-start gap-3">
                  <MessageSquare className="w-4 h-4 text-muted-foreground shrink-0 mt-0.5" />
                  <div>
                    <p className="text-foreground font-semibold">Próximamente: Bot de WhatsApp / Telegram</p>
                    <p className="text-[11px]">Registra gastos con texto o nota de voz y recibe alertas de presupuesto sin abrir la app.</p>
                  </div>
                </div>
              </div>
            )}
          </div>

          {/* Sticky Footer */}
          <div className="px-6 py-4 border-t border-border/40 bg-muted/5 flex flex-wrap items-center justify-between gap-2">
            <button
              type="button"
              onClick={handleFinish}
              className="text-xs text-muted-foreground hover:text-foreground transition-colors"
            >
              Omitir tutorial
            </button>

            <div className="flex items-center gap-2">
              {step > 0 && (
                <button
                  type="button"
                  onClick={() => setStep(step - 1)}
                  className="px-3 py-1.5 border border-border/50 text-xs font-medium text-foreground flex items-center gap-1"
                >
                  <ArrowLeft className="w-3.5 h-3.5" />
                  <span>Atrás</span>
                </button>
              )}
              {step === TOTAL_STEPS - 1 && onOpenQuickTransaction && (
                <button
                  type="button"
                  onClick={() => {
                    handleFinish();
                    onOpenQuickTransaction();
                  }}
                  className="px-3 py-1.5 border border-border/60 text-xs font-semibold text-foreground hover:bg-muted/20"
                >
                  Registrar gasto
                </button>
              )}
              <button
                type="button"
                disabled={isSavingBalances}
                onClick={handleNext}
                className="px-4 py-1.5 bg-primary text-primary-foreground text-xs font-semibold flex items-center gap-1.5 disabled:opacity-50"
              >
                {step < TOTAL_STEPS - 1 ? (
                  <>
                    <span>{isSavingBalances ? 'Guardando...' : 'Siguiente'}</span>
                    <ArrowRight className="w-3.5 h-3.5" />
                  </>
                ) : (
                  <>
                    <Check className="w-3.5 h-3.5" />
                    <span>Empezar a usar Koin</span>
                  </>
                )}
              </button>
            </div>
          </div>
        </div>
      </div>
    </ModalPortal>
  );
};
