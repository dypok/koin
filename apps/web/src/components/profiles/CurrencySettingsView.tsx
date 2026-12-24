import React, { useState, useEffect, useMemo } from 'react';
import {
  Coins,
  RefreshCw,
  ArrowLeftRight,
  Check,
  Edit2,
  X,
  AlertCircle,
  CheckCircle2,
} from 'lucide-react';
import { SUPPORTED_CURRENCIES } from '@koin/shared';
import { useAuthStore } from '../../stores/authStore';
import { useTransactionStore } from '../../stores/transactionStore';
import { useAccountStore } from '../../stores/accountStore';
import { useBudgetStore } from '../../stores/budgetStore';
import { useAnalyticsStore } from '../../stores/analyticsStore';
import { formatMoney, resolveExchangeRate, convertMoney } from '../../lib/currency';
import { hapticFeedback } from '../../lib/haptics';

export const CurrencySettingsView: React.FC = () => {
  const { activeProfile, updateProfile } = useAuthStore();
  const {
    exchangeRates,
    liveConversionEnabled,
    displayCurrency,
    isSyncingRates,
    fetchExchangeRates,
    syncDailyRates,
    updateManualRate,
    setLiveConversionEnabled,
    setDisplayCurrency,
  } = useTransactionStore();
  const { fetchAccounts } = useAccountStore();
  const { fetchBudgets } = useBudgetStore();
  const { selectedMonth, fetchSummary, fetchCategoryExpenses, fetchCashflow } =
    useAnalyticsStore();

  const currentBaseCurrency = activeProfile?.baseCurrency || 'USD';

  const [selectedBaseCurrency, setSelectedBaseCurrency] = useState(currentBaseCurrency);
  const [recalculateHistory, setRecalculateHistory] = useState(true);
  const [isSavingBase, setIsSavingBase] = useState(false);

  // Quick converter state
  const [calcAmount, setCalcAmount] = useState('100');
  const [calcFrom, setCalcFrom] = useState('USD');
  const [calcTo, setCalcTo] = useState(currentBaseCurrency === 'USD' ? 'COP' : currentBaseCurrency);

  // Inline manual rate editor
  const [editingPairCurrency, setEditingPairCurrency] = useState<string | null>(null);
  const [editingRateValue, setEditingRateValue] = useState('');
  const [isSavingRate, setIsSavingRate] = useState(false);

  const [successMsg, setSuccessMsg] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  useEffect(() => {
    fetchExchangeRates();
  }, [fetchExchangeRates]);

  useEffect(() => {
    setSelectedBaseCurrency(currentBaseCurrency);
    setCalcTo(currentBaseCurrency === 'USD' ? 'COP' : currentBaseCurrency);
  }, [currentBaseCurrency]);

  const currenciesList = useMemo(() => Object.values(SUPPORTED_CURRENCIES), []);

  const latestUpdateLabel = useMemo(() => {
    if (!exchangeRates.length) return 'Sin datos sincronizados';
    const latest = exchangeRates.reduce((max, r) => {
      const t = new Date(r.updatedAt).getTime();
      return t > max ? t : max;
    }, 0);
    if (!latest || isNaN(latest)) return 'Sin fecha';
    return new Intl.DateTimeFormat('es-CO', {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(new Date(latest));
  }, [exchangeRates]);

  const currencyRows = useMemo(() => {
    return currenciesList
      .filter((c) => c.code !== currentBaseCurrency)
      .map((c) => {
        const rateFromBase = resolveExchangeRate(currentBaseCurrency, c.code, exchangeRates);
        const rateToBase = resolveExchangeRate(c.code, currentBaseCurrency, exchangeRates);
        const matchingPair =
          exchangeRates.find((r) => r.pair === `${currentBaseCurrency}_${c.code}`) ||
          exchangeRates.find((r) => r.pair === `${c.code}_${currentBaseCurrency}`);

        return {
          currency: c,
          rateFromBase,
          rateToBase,
          updatedAt: matchingPair?.updatedAt || null,
        };
      });
  }, [currenciesList, currentBaseCurrency, exchangeRates]);

  const convertedPreview = useMemo(() => {
    return convertMoney(calcAmount, calcFrom, calcTo, exchangeRates);
  }, [calcAmount, calcFrom, calcTo, exchangeRates]);

  const previewRate = useMemo(() => {
    return resolveExchangeRate(calcFrom, calcTo, exchangeRates);
  }, [calcFrom, calcTo, exchangeRates]);

  const hasBaseCurrencyChanged = selectedBaseCurrency !== currentBaseCurrency;

  const handleSaveBaseCurrency = async () => {
    if (!activeProfile) return;
    setErrorMsg(null);
    setSuccessMsg(null);
    setIsSavingBase(true);

    try {
      await updateProfile(activeProfile.id, {
        baseCurrency: selectedBaseCurrency,
        recalculateHistory: hasBaseCurrencyChanged ? recalculateHistory : false,
      });

      await Promise.all([
        fetchAccounts(activeProfile.id),
        fetchBudgets(activeProfile.id, selectedMonth),
        fetchSummary(activeProfile.id, selectedMonth),
        fetchCategoryExpenses(selectedMonth, activeProfile.id),
        fetchCashflow(6, activeProfile.id),
      ]);

      hapticFeedback.success();
      setSuccessMsg(
        recalculateHistory && hasBaseCurrencyChanged
          ? `Divisa base actualizada a ${selectedBaseCurrency} y movimientos históricos recalculados.`
          : `Divisa base del perfil actualizada a ${selectedBaseCurrency}.`
      );
    } catch (err: any) {
      hapticFeedback.error();
      setErrorMsg(err.message || 'Error al actualizar la divisa base del perfil.');
    } finally {
      setIsSavingBase(false);
    }
  };

  const handleSyncDailyRates = async () => {
    setErrorMsg(null);
    setSuccessMsg(null);
    hapticFeedback.light();

    try {
      const updated = await syncDailyRates();
      hapticFeedback.success();
      setSuccessMsg(`Tasas del día sincronizadas (${updated.length} pares actualizados).`);
    } catch (err: any) {
      hapticFeedback.error();
      setErrorMsg(
        err.message ||
          'No se pudo conectar con el proveedor de tasas en vivo; se mantienen las tasas guardadas.'
      );
    }
  };

  const handleStartEditRate = (otherCode: string, currentRate: number) => {
    setErrorMsg(null);
    setSuccessMsg(null);
    setEditingPairCurrency(otherCode);
    setEditingRateValue(
      currentRate >= 10 ? currentRate.toFixed(2) : currentRate.toFixed(6).replace(/0+$/, '').replace(/\.$/, '')
    );
  };

  const handleSaveManualRate = async (otherCode: string) => {
    const num = parseFloat(editingRateValue);
    if (isNaN(num) || num <= 0) {
      setErrorMsg('Ingresa una tasa numérica válida mayor a 0.');
      return;
    }

    setErrorMsg(null);
    setSuccessMsg(null);
    setIsSavingRate(true);

    try {
      await updateManualRate(currentBaseCurrency, otherCode, num);
      setEditingPairCurrency(null);
      setEditingRateValue('');
      hapticFeedback.success();
      setSuccessMsg(`Tasa manual ${currentBaseCurrency}/${otherCode} actualizada correctamente.`);
    } catch (err: any) {
      hapticFeedback.error();
      setErrorMsg(err.message || 'Error al guardar la tasa manual.');
    } finally {
      setIsSavingRate(false);
    }
  };

  const handleSwapConverter = () => {
    setCalcFrom(calcTo);
    setCalcTo(calcFrom);
  };

  const formatRateDisplay = (val: number) => {
    if (!isFinite(val) || val <= 0) return '1';
    if (val >= 100) return val.toLocaleString('es-CO', { maximumFractionDigits: 2 });
    if (val >= 1) return val.toLocaleString('es-CO', { maximumFractionDigits: 4 });
    return val.toFixed(6);
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-200">
      {/* Header */}
      <div className="border-b border-border/40 pb-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold tracking-tight flex items-center gap-2">
            <Coins className="w-4 h-4 text-primary" />
            <span>Divisas y Tasas del Día</span>
          </h2>
          <p className="text-xs text-muted-foreground mt-0.5">
            Configura la divisa base de {activeProfile?.name || 'tu perfil'}, activa la conversión diaria de saldos y administra las tasas de cambio.
          </p>
        </div>
      </div>

      {successMsg && (
        <div className="p-3 border border-emerald-500/30 bg-emerald-500/10 text-emerald-500 text-xs flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {errorMsg && (
        <div className="p-3 border border-rose-500/30 bg-rose-500/10 text-rose-500 text-xs flex items-center gap-2">
          <AlertCircle className="w-4 h-4 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Section 1: Divisa Base del Perfil Activo */}
      <div className="border border-border/40 bg-background p-5 space-y-4">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-border/30 pb-3">
          <div>
            <h3 className="text-xs font-bold uppercase tracking-wider text-foreground">
              1. Divisa Base del Perfil Activo
            </h3>
            <p className="text-[11px] text-muted-foreground mt-0.5">
              Todas las estadísticas, presupuestos y flujos de caja de este perfil se consolidan en esta divisa.
            </p>
          </div>
          <span className="text-xs font-mono text-muted-foreground">
            Actual: <strong className="text-foreground font-semibold">{currentBaseCurrency}</strong>
          </span>
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-[1fr_auto] gap-3 items-end">
          <div className="space-y-1.5">
            <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Moneda Base Contable
            </label>
            <select
              value={selectedBaseCurrency}
              onChange={(e) => setSelectedBaseCurrency(e.target.value)}
              className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary transition-colors"
            >
              {currenciesList.map((c) => (
                <option key={c.code} value={c.code} className="bg-background text-foreground">
                  {c.code} — {c.name} ({c.symbol})
                </option>
              ))}
            </select>
          </div>

          <button
            type="button"
            onClick={handleSaveBaseCurrency}
            disabled={isSavingBase || !hasBaseCurrencyChanged}
            className="px-4 py-2 bg-primary text-primary-foreground text-xs font-semibold flex items-center justify-center gap-2 transition-opacity disabled:opacity-40 disabled:cursor-not-allowed"
          >
            {isSavingBase ? (
              <RefreshCw className="w-3.5 h-3.5 animate-spin" />
            ) : (
              <Check className="w-3.5 h-3.5" />
            )}
            <span>Guardar Divisa Base</span>
          </button>
        </div>

        {hasBaseCurrencyChanged && (
          <label className="flex items-start gap-2.5 pt-2 border-t border-border/20 cursor-pointer select-none">
            <input
              type="checkbox"
              checked={recalculateHistory}
              onChange={(e) => setRecalculateHistory(e.target.checked)}
              className="mt-0.5 w-4 h-4 accent-primary cursor-pointer"
            />
            <span className="text-xs text-foreground">
              Recalcular historial de movimientos y presupuestos a la nueva divisa ({selectedBaseCurrency}) con la tasa actual.
              <span className="block text-[11px] text-muted-foreground mt-0.5">
                Si lo desactivas, el cambio solo aplicará a los nuevos movimientos que registres desde ahora.
              </span>
            </span>
          </label>
        )}
      </div>

      {/* Section 2: Conversión Activa con Tasa del Día + Conversor Rápido */}
      <div className="border border-border/40 bg-background p-5 space-y-5">
        <div className="border-b border-border/30 pb-3">
          <h3 className="text-xs font-bold uppercase tracking-wider text-foreground">
            2. Conversión Activa con Tasa del Día
          </h3>
          <p className="text-[11px] text-muted-foreground mt-0.5">
            Visualiza saldos consolidados y equivalentes en vivo para cuentas en otras divisas sin alterar el valor contable original.
          </p>
        </div>

        {/* Toggle */}
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-xs font-semibold text-foreground">
              Conversión activa de saldos con tasa del día
            </p>
            <p className="text-[11px] text-muted-foreground mt-0.5">
              En Cuentas Financieras suma todas tus cuentas activas convertidas a la divisa seleccionada y muestra el equivalente aproximado.
            </p>
          </div>

          <button
            type="button"
            role="switch"
            aria-checked={liveConversionEnabled}
            onClick={() => {
              hapticFeedback.light();
              setLiveConversionEnabled(!liveConversionEnabled);
            }}
            className={`relative inline-flex h-6 w-11 shrink-0 items-center border transition-colors ${
              liveConversionEnabled
                ? 'bg-primary border-primary'
                : 'bg-muted/30 border-border/60'
            }`}
          >
            <span
              className={`inline-block h-4 w-4 transform bg-background transition-transform ${
                liveConversionEnabled ? 'translate-x-5' : 'translate-x-1'
              }`}
            />
          </button>
        </div>

        {/* Display currency selector */}
        <div className="space-y-1.5 pt-2 border-t border-border/20">
          <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
            Divisa de visualización activa
          </label>
          <select
            value={displayCurrency || ''}
            onChange={(e) => setDisplayCurrency(e.target.value || null)}
            className="w-full sm:max-w-sm px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary transition-colors"
          >
            <option value="" className="bg-background text-foreground">
              Divisa base del perfil ({currentBaseCurrency})
            </option>
            {currenciesList.map((c) => (
              <option key={c.code} value={c.code} className="bg-background text-foreground">
                {c.code} — {c.name} ({c.symbol})
              </option>
            ))}
          </select>
        </div>

        {/* Quick FX converter */}
        <div className="pt-4 border-t border-border/30 space-y-2.5">
          <p className="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
            Conversor rápido del día
          </p>
          <div className="grid grid-cols-1 sm:grid-cols-[1fr_auto_auto_auto_1fr] gap-2 items-center">
            <input
              type="number"
              min="0"
              step="any"
              value={calcAmount}
              onChange={(e) => setCalcAmount(e.target.value)}
              className="px-3 py-2 bg-muted/20 border border-border/60 text-foreground font-mono text-xs focus:outline-none focus:border-primary [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
              placeholder="100"
            />
            <select
              value={calcFrom}
              onChange={(e) => setCalcFrom(e.target.value)}
              className="px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs font-mono focus:outline-none focus:border-primary"
            >
              {currenciesList.map((c) => (
                <option key={c.code} value={c.code} className="bg-background text-foreground">
                  {c.code}
                </option>
              ))}
            </select>
            <button
              type="button"
              onClick={handleSwapConverter}
              className="p-2 border border-border/50 hover:border-primary text-muted-foreground hover:text-primary transition-colors flex items-center justify-center"
              title="Invertir divisas"
            >
              <ArrowLeftRight className="w-3.5 h-3.5" />
            </button>
            <select
              value={calcTo}
              onChange={(e) => setCalcTo(e.target.value)}
              className="px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs font-mono focus:outline-none focus:border-primary"
            >
              {currenciesList.map((c) => (
                <option key={c.code} value={c.code} className="bg-background text-foreground">
                  {c.code}
                </option>
              ))}
            </select>
            <div className="px-3 py-2 border border-border/40 bg-muted/10 text-right font-mono">
              <span className="text-xs font-bold text-foreground">
                {formatMoney(convertedPreview, calcTo)}
              </span>
            </div>
          </div>
          <p className="text-[11px] font-mono text-muted-foreground">
            Tasa aplicada: 1 {calcFrom} = {formatRateDisplay(previewRate)} {calcTo}
          </p>
        </div>
      </div>

      {/* Section 3: Tasas de Cambio del Día */}
      <div className="border border-border/40 bg-background">
        <div className="p-5 border-b border-border/40 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h3 className="text-xs font-bold uppercase tracking-wider text-foreground">
              3. Tasas de Cambio del Día (Base: {currentBaseCurrency})
            </h3>
            <p className="text-[11px] text-muted-foreground font-mono mt-0.5">
              Última actualización: {latestUpdateLabel}
            </p>
          </div>

          <button
            type="button"
            onClick={handleSyncDailyRates}
            disabled={isSyncingRates}
            className="px-3.5 py-2 border border-primary/50 text-primary hover:bg-primary/10 text-xs font-semibold flex items-center justify-center gap-2 transition-colors disabled:opacity-50"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${isSyncingRates ? 'animate-spin' : ''}`} />
            <span>{isSyncingRates ? 'Actualizando...' : 'Actualizar tasas del día'}</span>
          </button>
        </div>

        <div className="divide-y divide-border/30">
          {currencyRows.map(({ currency, rateFromBase, rateToBase }) => {
            const isEditing = editingPairCurrency === currency.code;
            return (
              <div
                key={currency.code}
                className="px-5 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-muted/5 transition-colors"
              >
                <div className="min-w-0">
                  <div className="flex items-center gap-2">
                    <span className="text-xs font-mono font-bold text-foreground">
                      {currentBaseCurrency} / {currency.code}
                    </span>
                    <span className="text-[11px] text-muted-foreground">
                      {currency.name} ({currency.symbol})
                    </span>
                  </div>
                  <p className="text-[11px] font-mono text-muted-foreground mt-0.5">
                    1 {currency.code} = {formatRateDisplay(rateToBase)} {currentBaseCurrency}
                  </p>
                </div>

                <div className="flex items-center gap-2 self-end sm:self-auto">
                  {isEditing ? (
                    <>
                      <span className="text-[11px] font-mono text-muted-foreground">
                        1 {currentBaseCurrency} =
                      </span>
                      <input
                        type="number"
                        step="any"
                        min="0"
                        value={editingRateValue}
                        onChange={(e) => setEditingRateValue(e.target.value)}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') handleSaveManualRate(currency.code);
                          if (e.key === 'Escape') {
                            setEditingPairCurrency(null);
                            setEditingRateValue('');
                          }
                        }}
                        autoFocus
                        className="w-28 px-2 py-1 bg-muted/20 border border-primary text-xs font-mono text-foreground focus:outline-none [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                      />
                      <button
                        type="button"
                        disabled={isSavingRate}
                        onClick={() => handleSaveManualRate(currency.code)}
                        className="p-1.5 bg-primary text-primary-foreground hover:opacity-90 disabled:opacity-50"
                        title="Guardar tasa"
                      >
                        <Check className="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          setEditingPairCurrency(null);
                          setEditingRateValue('');
                        }}
                        className="p-1.5 border border-border/50 text-muted-foreground hover:text-foreground"
                        title="Cancelar"
                      >
                        <X className="w-3.5 h-3.5" />
                      </button>
                    </>
                  ) : (
                    <>
                      <span className="text-xs font-mono font-semibold text-foreground">
                        1 {currentBaseCurrency} = {formatRateDisplay(rateFromBase)} {currency.code}
                      </span>
                      <button
                        type="button"
                        onClick={() => handleStartEditRate(currency.code, rateFromBase)}
                        className="p-1.5 border border-border/40 hover:border-primary/50 text-muted-foreground hover:text-primary transition-colors"
                        title="Editar tasa manualmente"
                      >
                        <Edit2 className="w-3.5 h-3.5" />
                      </button>
                    </>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
};
