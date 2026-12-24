import React, { useState, useEffect, useMemo, useRef } from 'react';
import {
  Download,
  Upload,
  FileSpreadsheet,
  FileJson,
  ShieldCheck,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
} from 'lucide-react';
import type { JsonImportSummaryDTO, CsvImportSummaryDTO, CsvImportRowInput } from '@koin/shared';
import { useAuthStore } from '../../stores/authStore';
import { useAccountStore } from '../../stores/accountStore';
import { useTransactionStore } from '../../stores/transactionStore';
import { useBudgetStore } from '../../stores/budgetStore';
import { useRecurringStore } from '../../stores/recurringStore';
import { useAnalyticsStore } from '../../stores/analyticsStore';
import { apiRequest } from '../../lib/api';
import { formatMoney } from '../../lib/currency';
import { ConfirmModal } from '../common/ConfirmModal';

type BankPresetId = 'generic' | 'bancolombia' | 'nu' | 'nequi' | 'bbva' | 'revolut';

interface BankPreset {
  id: BankPresetId;
  label: string;
  dateHints: string[];
  noteHints: string[];
  amountHints: string[];
  typeHints: string[];
}

const BANK_PRESETS: BankPreset[] = [
  {
    id: 'generic',
    label: 'Genérico',
    dateHints: ['fecha', 'date', 'posted'],
    noteHints: ['nota', 'note', 'descripcion', 'descripción', 'description', 'concepto', 'detalle', 'comercio'],
    amountHints: ['monto', 'amount', 'valor', 'importe', 'monto_original'],
    typeHints: ['tipo', 'type'],
  },
  {
    id: 'bancolombia',
    label: 'Bancolombia',
    dateHints: ['fecha'],
    noteHints: ['descripcion', 'descripción', 'referencia'],
    amountHints: ['valor', 'monto'],
    typeHints: [],
  },
  {
    id: 'nu',
    label: 'Nu',
    dateHints: ['date', 'fecha'],
    noteHints: ['title', 'description', 'descripción', 'descripcion', 'establecimiento'],
    amountHints: ['amount', 'monto', 'valor'],
    typeHints: [],
  },
  {
    id: 'nequi',
    label: 'Nequi',
    dateHints: ['fecha'],
    noteHints: ['descripcion', 'descripción', 'movimiento', 'detalle'],
    amountHints: ['valor', 'monto'],
    typeHints: ['tipo'],
  },
  {
    id: 'bbva',
    label: 'BBVA',
    dateHints: ['f.valor', 'fecha', 'f. operación'],
    noteHints: ['concepto', 'observaciones', 'movimiento'],
    amountHints: ['importe', 'monto'],
    typeHints: [],
  },
  {
    id: 'revolut',
    label: 'Revolut',
    dateHints: ['started date', 'completed date', 'date'],
    noteHints: ['description'],
    amountHints: ['amount'],
    typeHints: ['type'],
  },
];

function detectDelimiter(sampleLine: string): string {
  const semi = (sampleLine.match(/;/g) || []).length;
  const comma = (sampleLine.match(/,/g) || []).length;
  const tab = (sampleLine.match(/\t/g) || []).length;
  if (tab > semi && tab > comma) return '\t';
  if (semi > comma) return ';';
  return ',';
}

function parseCSVText(raw: string): { headers: string[]; rows: string[][] } {
  const clean = raw.replace(/^\uFEFF/, '');
  const lines: string[] = [];
  let current = '';
  let inQuotes = false;

  for (let i = 0; i < clean.length; i++) {
    const ch = clean[i];
    if (ch === '"') {
      if (inQuotes && clean[i + 1] === '"') {
        current += '"';
        i++;
      } else {
        inQuotes = !inQuotes;
      }
      current += '"';
    } else if ((ch === '\n' || ch === '\r') && !inQuotes) {
      if (ch === '\r' && clean[i + 1] === '\n') i++;
      if (current.trim().length > 0) lines.push(current);
      current = '';
    } else {
      current += ch;
    }
  }
  if (current.trim().length > 0) lines.push(current);
  if (lines.length === 0) return { headers: [], rows: [] };

  const delimiter = detectDelimiter(lines[0]);

  const splitLine = (line: string): string[] => {
    const cols: string[] = [];
    let val = '';
    let quoted = false;
    for (let i = 0; i < line.length; i++) {
      const ch = line[i];
      if (ch === '"') {
        if (quoted && line[i + 1] === '"') {
          val += '"';
          i++;
        } else {
          quoted = !quoted;
        }
      } else if (ch === delimiter && !quoted) {
        cols.push(val.trim());
        val = '';
      } else {
        val += ch;
      }
    }
    cols.push(val.trim());
    return cols;
  };

  const headers = splitLine(lines[0]);
  const rows = lines.slice(1).map(splitLine).filter((r) => r.some((cell) => cell.length > 0));
  return { headers, rows };
}

function normalizeParsedNumber(raw: string): number {
  let s = (raw || '').replace(/[$€£\sA-Za-z]/g, '').trim();
  if (!s) return NaN;
  const lastComma = s.lastIndexOf(',');
  const lastDot = s.lastIndexOf('.');
  if (lastComma > -1 && lastDot > -1) {
    if (lastComma > lastDot) {
      // European / COP style: 1.500,50
      s = s.replace(/\./g, '').replace(',', '.');
    } else {
      // US style: 1,500.50
      s = s.replace(/,/g, '');
    }
  } else if (lastComma > -1) {
    const decimals = s.length - lastComma - 1;
    s = decimals === 3 ? s.replace(/,/g, '') : s.replace(',', '.');
  }
  return parseFloat(s);
}

function matchHeader(headers: string[], hints: string[]): string {
  const lower = headers.map((h) => h.toLowerCase().trim());
  for (const hint of hints) {
    const idx = lower.findIndex((h) => h === hint || h.includes(hint));
    if (idx >= 0) return headers[idx];
  }
  return '';
}

export const DataExportView: React.FC = () => {
  const { activeProfile, token } = useAuthStore();
  const { accounts, fetchAccounts } = useAccountStore();
  const { fetchCategories, fetchTransactions } = useTransactionStore();
  const { fetchBudgets } = useBudgetStore();
  const { fetchRules, fetchProjection } = useRecurringStore();
  const { selectedMonth, fetchSummary, fetchCategoryExpenses, fetchCashflow, fetchNetWorthHistory } =
    useAnalyticsStore();

  const [isExportingCSV, setIsExportingCSV] = useState(false);
  const [isExportingJSON, setIsExportingJSON] = useState(false);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // JSON Restore state
  const jsonInputRef = useRef<HTMLInputElement>(null);
  const [pendingJsonPayload, setPendingJsonPayload] = useState<any | null>(null);
  const [pendingJsonName, setPendingJsonName] = useState<string>('');
  const [jsonPreviewTab, setJsonPreviewTab] = useState<'accounts' | 'transactions' | 'recurring'>('accounts');
  const [isConfirmJsonOpen, setIsConfirmJsonOpen] = useState(false);
  const [isImportingJSON, setIsImportingJSON] = useState(false);
  const [jsonSummary, setJsonSummary] = useState<JsonImportSummaryDTO | null>(null);

  // CSV Import state
  const csvInputRef = useRef<HTMLInputElement>(null);
  const [selectedPreset, setSelectedPreset] = useState<BankPresetId>('generic');
  const [csvFileName, setCsvFileName] = useState('');
  const [csvHeaders, setCsvHeaders] = useState<string[]>([]);
  const [csvRawRows, setCsvRawRows] = useState<string[][]>([]);
  const [targetAccountId, setTargetAccountId] = useState('');
  const [dateCol, setDateCol] = useState('');
  const [noteCol, setNoteCol] = useState('');
  const [amountCol, setAmountCol] = useState('');
  const [typeCol, setTypeCol] = useState('');
  const [signMode, setSignMode] = useState<'signed' | 'all_expense'>('signed');
  const [isImportingCSV, setIsImportingCSV] = useState(false);
  const [csvSummary, setCsvSummary] = useState<CsvImportSummaryDTO | null>(null);

  useEffect(() => {
    if (activeProfile?.id) {
      fetchAccounts(activeProfile.id);
    }
  }, [activeProfile?.id, fetchAccounts]);

  useEffect(() => {
    if (accounts.length > 0 && !accounts.some((a) => a.id === targetAccountId)) {
      setTargetAccountId(accounts[0].id);
    }
  }, [accounts, targetAccountId]);

  const refreshAllStores = async () => {
    if (!activeProfile?.id) return;
    await Promise.all([
      fetchAccounts(activeProfile.id),
      fetchCategories(activeProfile.id),
      fetchTransactions({ limit: 50 }, activeProfile.id),
      fetchBudgets(activeProfile.id, selectedMonth),
      fetchRules(activeProfile.id),
      fetchProjection(30, activeProfile.id),
      fetchSummary(activeProfile.id, selectedMonth),
      fetchCategoryExpenses(selectedMonth, activeProfile.id),
      fetchCashflow(6, activeProfile.id),
      fetchNetWorthHistory(6, activeProfile.id),
    ]);
  };

  const handleExportCSV = async () => {
    if (!token || !activeProfile) return;
    setIsExportingCSV(true);
    setSuccessMessage(null);
    setErrorMessage(null);

    try {
      const res = await fetch('/api/v1/export/csv', {
        headers: {
          Authorization: `Bearer ${token}`,
          'X-Profile-ID': activeProfile.id,
        },
      });
      if (!res.ok) throw new Error(`Error en el servidor al exportar CSV: ${res.statusText}`);

      const blob = await res.blob();
      const downloadUrl = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = downloadUrl;
      a.download = `koin_transacciones_${new Date().toISOString().split('T')[0]}.csv`;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      window.URL.revokeObjectURL(downloadUrl);

      setSuccessMessage('Archivo CSV exportado exitosamente con codificación UTF-8.');
    } catch (err: any) {
      setErrorMessage(err.message || 'Error al exportar los datos en CSV.');
    } finally {
      setIsExportingCSV(false);
    }
  };

  const handleExportJSON = async () => {
    if (!token || !activeProfile) return;
    setIsExportingJSON(true);
    setSuccessMessage(null);
    setErrorMessage(null);

    try {
      const res = await fetch('/api/v1/export/json', {
        headers: {
          Authorization: `Bearer ${token}`,
          'X-Profile-ID': activeProfile.id,
        },
      });
      if (!res.ok) throw new Error(`Error en el servidor al exportar JSON: ${res.statusText}`);

      const blob = await res.blob();
      const downloadUrl = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = downloadUrl;
      a.download = `koin_backup_${new Date().toISOString().split('T')[0]}.json`;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      window.URL.revokeObjectURL(downloadUrl);

      setSuccessMessage('Copia de seguridad completa en JSON descargada exitosamente.');
    } catch (err: any) {
      setErrorMessage(err.message || 'Error al exportar el backup JSON.');
    } finally {
      setIsExportingJSON(false);
    }
  };

  // JSON file selection
  const handleJsonFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    setErrorMessage(null);
    setSuccessMessage(null);
    setJsonSummary(null);
    const file = e.target.files?.[0];
    if (!file) return;

    try {
      const text = await file.text();
      const parsed = JSON.parse(text);
      if (!Array.isArray(parsed?.accounts) && !Array.isArray(parsed?.transactions)) {
        throw new Error('El archivo no contiene una estructura válida de respaldo Koin.');
      }
      setPendingJsonPayload(parsed);
      setPendingJsonName(file.name);
    } catch (err: any) {
      setPendingJsonPayload(null);
      setPendingJsonName('');
      setErrorMessage(err.message || 'No se pudo leer el archivo JSON.');
    }
  };

  const handleConfirmImportJSON = async () => {
    if (!pendingJsonPayload || !activeProfile) return;
    setIsImportingJSON(true);
    setErrorMessage(null);
    setSuccessMessage(null);

    try {
      const res = await apiRequest<any>('/export/import/json', {
        method: 'POST',
        headers: { 'X-Profile-ID': activeProfile.id },
        body: JSON.stringify(pendingJsonPayload),
      });
      const summary = (res?.data || res) as JsonImportSummaryDTO;
      setJsonSummary(summary);
      setPendingJsonPayload(null);
      setPendingJsonName('');
      setIsConfirmJsonOpen(false);
      if (jsonInputRef.current) jsonInputRef.current.value = '';
      await refreshAllStores();
      setSuccessMessage('Copia de seguridad JSON restaurada en una transacción atómica.');
    } catch (err: any) {
      setErrorMessage(err.message || 'Error al restaurar el respaldo JSON.');
      setIsConfirmJsonOpen(false);
    } finally {
      setIsImportingJSON(false);
    }
  };

  const applyPresetMapping = (headers: string[], presetId: BankPresetId) => {
    const preset = BANK_PRESETS.find((p) => p.id === presetId) || BANK_PRESETS[0];
    setDateCol(matchHeader(headers, preset.dateHints) || headers[0] || '');
    setNoteCol(matchHeader(headers, preset.noteHints) || headers[1] || '');
    setAmountCol(matchHeader(headers, preset.amountHints) || headers[headers.length - 1] || '');
    setTypeCol(preset.typeHints.length > 0 ? matchHeader(headers, preset.typeHints) : '');
  };

  const handleCsvFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    setErrorMessage(null);
    setSuccessMessage(null);
    setCsvSummary(null);
    const file = e.target.files?.[0];
    if (!file) return;

    try {
      const text = await file.text();
      const parsed = parseCSVText(text);
      if (parsed.headers.length === 0 || parsed.rows.length === 0) {
        throw new Error('El archivo CSV está vacío o no tiene filas de movimientos.');
      }
      setCsvFileName(file.name);
      setCsvHeaders(parsed.headers);
      setCsvRawRows(parsed.rows);
      applyPresetMapping(parsed.headers, selectedPreset);
    } catch (err: any) {
      setCsvHeaders([]);
      setCsvRawRows([]);
      setErrorMessage(err.message || 'Error al leer el archivo CSV.');
    }
  };

  const parsedCsvRows = useMemo<CsvImportRowInput[]>(() => {
    if (csvHeaders.length === 0 || csvRawRows.length === 0 || !dateCol || !amountCol) return [];
    const dateIdx = csvHeaders.indexOf(dateCol);
    const noteIdx = noteCol ? csvHeaders.indexOf(noteCol) : -1;
    const amtIdx = csvHeaders.indexOf(amountCol);
    const typeIdx = typeCol ? csvHeaders.indexOf(typeCol) : -1;

    if (dateIdx < 0 || amtIdx < 0) return [];

    return csvRawRows
      .map((cols) => {
        const rawDate = cols[dateIdx] || '';
        const rawAmount = cols[amtIdx] || '';
        const rawNote = noteIdx >= 0 ? cols[noteIdx] || '' : '';
        const rawType = typeIdx >= 0 ? (cols[typeIdx] || '').toLowerCase() : '';

        const num = normalizeParsedNumber(rawAmount);
        if (!rawDate || isNaN(num) || num === 0) return null;

        let txType: 'expense' | 'income' = 'expense';
        if (rawType.includes('ingres') || rawType.includes('income') || rawType.includes('credit') || rawType.includes('abono')) {
          txType = 'income';
        } else if (rawType.includes('gasto') || rawType.includes('expense') || rawType.includes('debit') || rawType.includes('cargo')) {
          txType = 'expense';
        } else if (signMode === 'signed') {
          txType = num < 0 ? 'expense' : 'income';
        } else {
          txType = 'expense';
        }

        return {
          date: rawDate,
          amount: Math.abs(num).toFixed(2),
          type: txType,
          note: rawNote || undefined,
        } as CsvImportRowInput;
      })
      .filter((r): r is CsvImportRowInput => r !== null);
  }, [csvHeaders, csvRawRows, dateCol, noteCol, amountCol, typeCol, signMode]);

  const targetAccountCurrency = useMemo(() => {
    return accounts.find((a) => a.id === targetAccountId)?.currency || activeProfile?.baseCurrency || 'USD';
  }, [accounts, targetAccountId, activeProfile?.baseCurrency]);

  const handleImportCSV = async () => {
    if (!activeProfile || !targetAccountId || parsedCsvRows.length === 0) return;
    setIsImportingCSV(true);
    setErrorMessage(null);
    setSuccessMessage(null);
    setCsvSummary(null);

    try {
      const res = await apiRequest<any>('/export/import/csv', {
        method: 'POST',
        headers: { 'X-Profile-ID': activeProfile.id },
        body: JSON.stringify({
          accountId: targetAccountId,
          rows: parsedCsvRows,
        }),
      });
      const summary = (res?.data || res) as CsvImportSummaryDTO;
      setCsvSummary(summary);
      await refreshAllStores();
      setSuccessMessage(
        `Importación CSV finalizada: ${summary.importedCount} importados, ${summary.skippedDuplicates} duplicados omitidos.`
      );
    } catch (err: any) {
      setErrorMessage(err.message || 'Error al importar el extracto CSV.');
    } finally {
      setIsImportingCSV(false);
    }
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-200">
      {/* Top Header */}
      <div className="border-b border-border/40 pb-4">
        <h2 className="text-base font-semibold tracking-tight">Soberanía, Exportación e Importación</h2>
        <p className="text-xs text-muted-foreground">
          Descarga respaldos, restaura copias JSON completas o importa extractos bancarios CSV con detección de duplicados.
        </p>
      </div>

      {successMessage && (
        <div className="p-3 bg-emerald-500/10 border border-emerald-500/20 text-emerald-500 text-xs flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4 shrink-0" />
          <span>{successMessage}</span>
        </div>
      )}

      {errorMessage && (
        <div className="p-3 bg-rose-500/10 border border-rose-500/20 text-rose-500 text-xs flex items-center gap-2">
          <AlertCircle className="w-4 h-4 shrink-0" />
          <span>{errorMessage}</span>
        </div>
      )}

      {/* Export Options Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div className="p-5 bg-card border border-border/40 space-y-3 flex flex-col justify-between">
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-foreground font-semibold text-sm">
              <FileSpreadsheet className="w-4 h-4 text-emerald-500" />
              <span>Exportar Movimientos a CSV</span>
            </div>
            <p className="text-xs text-muted-foreground leading-relaxed">
              Descarga una hoja de cálculo estándar compatible con Microsoft Excel y Google Sheets,
              conservando tildes y caracteres especiales.
            </p>
          </div>
          <button
            onClick={handleExportCSV}
            disabled={isExportingCSV}
            className="flex items-center justify-center gap-2 px-4 py-2 border border-border/40 hover:bg-muted/50 text-xs font-medium text-foreground transition-colors disabled:opacity-50"
          >
            <Download className="w-3.5 h-3.5" />
            <span>{isExportingCSV ? 'Generando archivo CSV...' : 'Descargar Archivo CSV'}</span>
          </button>
        </div>

        <div className="p-5 bg-card border border-border/40 space-y-3 flex flex-col justify-between">
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-foreground font-semibold text-sm">
              <FileJson className="w-4 h-4 text-primary" />
              <span>Copia de Seguridad en JSON</span>
            </div>
            <p className="text-xs text-muted-foreground leading-relaxed">
              Copia completa de tu perfil activo: cuentas, categorías, presupuestos,
              compromisos recurrentes y movimientos históricos.
            </p>
          </div>
          <button
            onClick={handleExportJSON}
            disabled={isExportingJSON}
            className="flex items-center justify-center gap-2 px-4 py-2 border border-border/40 hover:bg-muted/50 text-xs font-medium text-foreground transition-colors disabled:opacity-50"
          >
            <Download className="w-3.5 h-3.5" />
            <span>{isExportingJSON ? 'Generando volcado JSON...' : 'Descargar Copia de Seguridad JSON'}</span>
          </button>
        </div>
      </div>

      {/* JSON Restore Section (DATA-01) */}
      <div className="border border-border/40 bg-background p-5 space-y-4">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-border/30 pb-3">
          <div>
            <h3 className="text-xs font-bold uppercase tracking-wider text-foreground flex items-center gap-2">
              <Upload className="w-3.5 h-3.5 text-primary" />
              <span>Restaurar Copia de Seguridad JSON</span>
            </h3>
            <p className="text-[11px] text-muted-foreground mt-0.5">
              Restaura cuentas, categorías, presupuestos, compromisos y movimientos de forma segura sin duplicar registros existentes.
            </p>
          </div>
        </div>

        <div className="flex flex-col sm:flex-row sm:items-center gap-3">
          <input
            ref={jsonInputRef}
            type="file"
            accept=".json,application/json"
            aria-label="Seleccionar archivo de respaldo JSON"
            onChange={handleJsonFileChange}
            className="text-xs text-muted-foreground file:mr-3 file:py-1.5 file:px-3 file:border file:border-border/60 file:bg-muted/20 file:text-xs file:font-semibold file:text-foreground hover:file:border-primary"
          />

          {pendingJsonPayload && (
            <button
              type="button"
              onClick={() => setIsConfirmJsonOpen(true)}
              disabled={isImportingJSON}
              className="px-4 py-1.5 bg-primary text-primary-foreground text-xs font-semibold flex items-center gap-2 disabled:opacity-50"
            >
              {isImportingJSON ? <RefreshCw className="w-3.5 h-3.5 animate-spin" /> : <Upload className="w-3.5 h-3.5" />}
              <span>Restaurar Respaldo</span>
            </button>
          )}
        </div>

        {pendingJsonPayload && (
          <div className="space-y-3">
            {/* 5-column KPI Summary Strip */}
            <div className="border border-border/40 bg-muted/5 grid grid-cols-2 sm:grid-cols-5 divide-y sm:divide-y-0 sm:divide-x divide-border/30">
              {[
                { label: 'Cuentas', value: pendingJsonPayload.accounts?.length || 0 },
                { label: 'Categorías', value: pendingJsonPayload.categories?.length || 0 },
                { label: 'Presupuestos', value: pendingJsonPayload.budgets?.length || 0 },
                { label: 'Compromisos', value: pendingJsonPayload.recurringRules?.length || 0 },
                { label: 'Movimientos', value: pendingJsonPayload.transactions?.length || 0 },
              ].map((stat) => (
                <div key={stat.label} className="px-3 py-2.5 flex flex-col gap-0.5">
                  <span className="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
                    {stat.label}
                  </span>
                  <span className="text-sm font-mono font-bold text-foreground">
                    {stat.value}
                  </span>
                </div>
              ))}
            </div>

            {/* Inspectable Preview Table */}
            <div className="border border-border/40 bg-background">
              <div className="flex items-center gap-1 border-b border-border/30 px-2 py-1.5 bg-muted/10 overflow-x-auto">
                {[
                  { id: 'accounts' as const, label: `Cuentas (${pendingJsonPayload.accounts?.length || 0})` },
                  { id: 'transactions' as const, label: `Movimientos (${pendingJsonPayload.transactions?.length || 0})` },
                  { id: 'recurring' as const, label: `Compromisos (${pendingJsonPayload.recurringRules?.length || 0})` },
                ].map((tab) => (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={() => setJsonPreviewTab(tab.id)}
                    className={`px-2.5 py-1 text-[11px] font-mono border transition-colors shrink-0 ${
                      jsonPreviewTab === tab.id
                        ? 'border-foreground/30 bg-muted/30 text-foreground font-semibold'
                        : 'border-transparent text-muted-foreground hover:text-foreground'
                    }`}
                  >
                    {tab.label}
                  </button>
                ))}
              </div>

              <div className="overflow-x-auto">
                {jsonPreviewTab === 'accounts' && (
                  <table className="w-full text-[11px] font-mono">
                    <thead className="bg-muted/10 text-muted-foreground border-b border-border/30">
                      <tr>
                        <th className="text-left px-3 py-2">Nombre</th>
                        <th className="text-left px-3 py-2">Tipo</th>
                        <th className="text-left px-3 py-2">Divisa</th>
                        <th className="text-right px-3 py-2">Saldo Inicial</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border/20">
                      {(pendingJsonPayload.accounts || []).slice(0, 6).map((acc: any, idx: number) => (
                        <tr key={acc.id || idx} className="hover:bg-muted/5">
                          <td className="px-3 py-1.5 text-foreground font-medium">{acc.name}</td>
                          <td className="px-3 py-1.5 text-muted-foreground capitalize">{acc.type || '—'}</td>
                          <td className="px-3 py-1.5 text-muted-foreground">{acc.currency || 'USD'}</td>
                          <td className="px-3 py-1.5 text-right text-foreground">
                            {formatMoney(acc.initialBalance || 0, acc.currency || 'USD')}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}

                {jsonPreviewTab === 'transactions' && (
                  <table className="w-full text-[11px] font-mono">
                    <thead className="bg-muted/10 text-muted-foreground border-b border-border/30">
                      <tr>
                        <th className="text-left px-3 py-2">Fecha</th>
                        <th className="text-left px-3 py-2">Nota</th>
                        <th className="text-left px-3 py-2">Tipo</th>
                        <th className="text-right px-3 py-2">Monto</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border/20">
                      {(pendingJsonPayload.transactions || []).slice(0, 6).map((tx: any, idx: number) => (
                        <tr key={tx.id || idx} className="hover:bg-muted/5">
                          <td className="px-3 py-1.5 text-muted-foreground">
                            {typeof tx.date === 'string' ? tx.date.slice(0, 10) : '—'}
                          </td>
                          <td className="px-3 py-1.5 max-w-[220px] truncate text-foreground">
                            {tx.note || '—'}
                          </td>
                          <td
                            className={`px-3 py-1.5 ${
                              tx.type === 'income'
                                ? 'text-emerald-500'
                                : tx.type === 'transfer'
                                ? 'text-primary'
                                : 'text-rose-500'
                            }`}
                          >
                            {tx.type === 'income' ? 'Ingreso' : tx.type === 'transfer' ? 'Transferencia' : 'Gasto'}
                          </td>
                          <td className="px-3 py-1.5 text-right text-foreground">
                            {formatMoney(tx.amount || 0, tx.currency || 'USD')}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}

                {jsonPreviewTab === 'recurring' && (
                  <table className="w-full text-[11px] font-mono">
                    <thead className="bg-muted/10 text-muted-foreground border-b border-border/30">
                      <tr>
                        <th className="text-left px-3 py-2">Nombre</th>
                        <th className="text-left px-3 py-2">Frecuencia</th>
                        <th className="text-left px-3 py-2">Próxima Fecha</th>
                        <th className="text-right px-3 py-2">Monto</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border/20">
                      {(pendingJsonPayload.recurringRules || []).slice(0, 6).map((rr: any, idx: number) => (
                        <tr key={rr.id || idx} className="hover:bg-muted/5">
                          <td className="px-3 py-1.5 text-foreground font-medium">{rr.name}</td>
                          <td className="px-3 py-1.5 text-muted-foreground capitalize">{rr.frequency || 'monthly'}</td>
                          <td className="px-3 py-1.5 text-muted-foreground">
                            {typeof rr.nextRunDate === 'string' ? rr.nextRunDate.slice(0, 10) : '—'}
                          </td>
                          <td className="px-3 py-1.5 text-right text-foreground">
                            {formatMoney(rr.amount || 0, rr.currency || 'USD')}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
              </div>

              {(() => {
                const total =
                  jsonPreviewTab === 'accounts'
                    ? (pendingJsonPayload.accounts || []).length
                    : jsonPreviewTab === 'transactions'
                    ? (pendingJsonPayload.transactions || []).length
                    : (pendingJsonPayload.recurringRules || []).length;
                if (total <= 6) return null;
                return (
                  <div className="px-3 py-1.5 border-t border-border/30 bg-muted/5 text-[10px] font-mono text-muted-foreground text-right">
                    Mostrando 6 de {total} registros
                  </div>
                );
              })()}
            </div>
          </div>
        )}

        {jsonSummary && (
          <div className="p-3 border border-emerald-500/30 bg-emerald-500/5 text-[11px] font-mono grid grid-cols-2 sm:grid-cols-3 gap-2 text-foreground">
            <span>Cuentas creadas: <strong>{jsonSummary.accountsImported}</strong></span>
            <span>Categorías creadas: <strong>{jsonSummary.categoriesImported}</strong></span>
            <span>Presupuestos actualizados: <strong>{jsonSummary.budgetsImported}</strong></span>
            <span>Compromisos creados: <strong>{jsonSummary.recurringImported}</strong></span>
            <span>Movimientos importados: <strong>{jsonSummary.transactionsImported}</strong></span>
            <span>Duplicados omitidos: <strong>{jsonSummary.transactionsSkipped}</strong></span>
          </div>
        )}
      </div>

      {/* Bank CSV Importer Section (DATA-01) */}
      <div className="border border-border/40 bg-background p-5 space-y-4">
        <div className="border-b border-border/30 pb-3">
          <h3 className="text-xs font-bold uppercase tracking-wider text-foreground flex items-center gap-2">
            <FileSpreadsheet className="w-3.5 h-3.5 text-emerald-500" />
            <span>Importador CSV Bancario</span>
          </h3>
          <p className="text-[11px] text-muted-foreground mt-0.5">
            Sube extractos CSV de tu banco con mapeo de columnas y deduplicación automática por fecha, monto y nota.
          </p>
        </div>

        {/* Preset chips */}
        <div className="flex flex-wrap items-center gap-1.5">
          {BANK_PRESETS.map((preset) => (
            <button
              key={preset.id}
              type="button"
              onClick={() => {
                setSelectedPreset(preset.id);
                if (csvHeaders.length > 0) applyPresetMapping(csvHeaders, preset.id);
              }}
              className={`px-2.5 py-1 text-[11px] border transition-colors ${
                selectedPreset === preset.id
                  ? 'border-primary bg-primary/10 text-primary font-semibold'
                  : 'border-border/50 text-muted-foreground hover:text-foreground'
              }`}
            >
              {preset.label}
            </button>
          ))}
        </div>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 items-end">
          <div className="space-y-1.5">
            <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Archivo CSV del banco
            </label>
            <input
              ref={csvInputRef}
              type="file"
              accept=".csv,text/csv"
              aria-label="Seleccionar extracto bancario CSV"
              onChange={handleCsvFileChange}
              className="w-full text-xs text-muted-foreground file:mr-3 file:py-1.5 file:px-3 file:border file:border-border/60 file:bg-muted/20 file:text-xs file:font-semibold file:text-foreground hover:file:border-primary"
            />
          </div>

          <div className="space-y-1.5">
            <label className="block text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Cuenta destino
            </label>
            <select
              value={targetAccountId}
              onChange={(e) => setTargetAccountId(e.target.value)}
              className="w-full px-3 py-2 bg-muted/20 border border-border/60 text-foreground text-xs focus:outline-none focus:border-primary"
            >
              {accounts.map((acc) => (
                <option key={acc.id} value={acc.id} className="bg-background text-foreground">
                  {acc.name} ({acc.currency})
                </option>
              ))}
            </select>
          </div>
        </div>

        {csvHeaders.length > 0 && (
          <div className="space-y-4 pt-2 border-t border-border/20">
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
              <div className="space-y-1">
                <label className="block text-[10px] font-semibold uppercase text-muted-foreground">Columna Fecha</label>
                <select
                  value={dateCol}
                  onChange={(e) => setDateCol(e.target.value)}
                  className="w-full px-2.5 py-1.5 bg-muted/20 border border-border/60 text-xs"
                >
                  {csvHeaders.map((h) => (
                    <option key={h} value={h} className="bg-background text-foreground">{h}</option>
                  ))}
                </select>
              </div>
              <div className="space-y-1">
                <label className="block text-[10px] font-semibold uppercase text-muted-foreground">Columna Descripción / Nota</label>
                <select
                  value={noteCol}
                  onChange={(e) => setNoteCol(e.target.value)}
                  className="w-full px-2.5 py-1.5 bg-muted/20 border border-border/60 text-xs"
                >
                  <option value="" className="bg-background text-foreground">(Sin nota)</option>
                  {csvHeaders.map((h) => (
                    <option key={h} value={h} className="bg-background text-foreground">{h}</option>
                  ))}
                </select>
              </div>
              <div className="space-y-1">
                <label className="block text-[10px] font-semibold uppercase text-muted-foreground">Columna Monto</label>
                <select
                  value={amountCol}
                  onChange={(e) => setAmountCol(e.target.value)}
                  className="w-full px-2.5 py-1.5 bg-muted/20 border border-border/60 text-xs"
                >
                  {csvHeaders.map((h) => (
                    <option key={h} value={h} className="bg-background text-foreground">{h}</option>
                  ))}
                </select>
              </div>
              <div className="space-y-1">
                <label className="block text-[10px] font-semibold uppercase text-muted-foreground">Columna Tipo (opcional)</label>
                <select
                  value={typeCol}
                  onChange={(e) => setTypeCol(e.target.value)}
                  className="w-full px-2.5 py-1.5 bg-muted/20 border border-border/60 text-xs"
                >
                  <option value="" className="bg-background text-foreground">(Usar signo del monto)</option>
                  {csvHeaders.map((h) => (
                    <option key={h} value={h} className="bg-background text-foreground">{h}</option>
                  ))}
                </select>
              </div>
            </div>

            {!typeCol && (
              <div className="flex flex-wrap items-center gap-3 text-xs">
                <label className="flex items-center gap-1.5 cursor-pointer">
                  <input
                    type="radio"
                    checked={signMode === 'signed'}
                    onChange={() => setSignMode('signed')}
                    className="accent-primary"
                  />
                  <span>Negativos = Gasto, Positivos = Ingreso</span>
                </label>
                <label className="flex items-center gap-1.5 cursor-pointer">
                  <input
                    type="radio"
                    checked={signMode === 'all_expense'}
                    onChange={() => setSignMode('all_expense')}
                    className="accent-primary"
                  />
                  <span>Tratar todos como Gastos</span>
                </label>
              </div>
            )}

            {/* Preview table */}
            <div className="border border-border/40 overflow-x-auto">
              <table className="w-full text-[11px] font-mono">
                <thead className="bg-muted/20 text-muted-foreground border-b border-border/40">
                  <tr>
                    <th className="text-left px-3 py-2">Fecha</th>
                    <th className="text-left px-3 py-2">Nota</th>
                    <th className="text-left px-3 py-2">Tipo</th>
                    <th className="text-right px-3 py-2">Monto</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border/20">
                  {parsedCsvRows.slice(0, 5).map((row, idx) => (
                    <tr key={idx}>
                      <td className="px-3 py-1.5">{row.date}</td>
                      <td className="px-3 py-1.5 max-w-[220px] truncate">{row.note || '—'}</td>
                      <td className={`px-3 py-1.5 ${row.type === 'income' ? 'text-emerald-500' : 'text-rose-500'}`}>
                        {row.type === 'income' ? 'Ingreso' : 'Gasto'}
                      </td>
                      <td className="px-3 py-1.5 text-right">{formatMoney(row.amount, targetAccountCurrency)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <span className="text-[11px] font-mono text-muted-foreground">
                {csvFileName} · {parsedCsvRows.length} movimientos válidos detectados
              </span>
              <button
                type="button"
                onClick={handleImportCSV}
                disabled={isImportingCSV || parsedCsvRows.length === 0 || !targetAccountId}
                className="px-4 py-2 bg-primary text-primary-foreground text-xs font-semibold flex items-center justify-center gap-2 disabled:opacity-50"
              >
                {isImportingCSV ? <RefreshCw className="w-3.5 h-3.5 animate-spin" /> : <Upload className="w-3.5 h-3.5" />}
                <span>Importar {parsedCsvRows.length} Movimientos</span>
              </button>
            </div>
          </div>
        )}

        {csvSummary && (
          <div className="p-3 border border-emerald-500/30 bg-emerald-500/5 text-[11px] font-mono flex flex-wrap gap-4 text-foreground">
            <span>Importados: <strong>{csvSummary.importedCount}</strong></span>
            <span>Duplicados omitidos: <strong>{csvSummary.skippedDuplicates}</strong></span>
            <span>Errores de formato: <strong>{csvSummary.errorCount}</strong></span>
          </div>
        )}
      </div>

      {/* Sovereign Privacy Banner */}
      <div className="p-4 bg-muted/20 border border-border/40 flex items-start gap-3">
        <ShieldCheck className="w-4 h-4 text-primary shrink-0 mt-0.5" />
        <div className="text-xs text-muted-foreground space-y-0.5">
          <span className="font-semibold text-foreground">Soberanía y Custodia Total de Datos</span>
          <p>
            En Koin tú eres el único propietario de tu información financiera. Los respaldos e importaciones
            se procesan directamente en tu servidor privado sin rastreadores ni terceros.
          </p>
        </div>
      </div>

      <ConfirmModal
        isOpen={isConfirmJsonOpen}
        onClose={() => setIsConfirmJsonOpen(false)}
        onConfirm={handleConfirmImportJSON}
        title="¿Restaurar copia de seguridad JSON?"
        description={
          <p>
            Se restaurará el archivo <strong className="text-foreground">{pendingJsonName}</strong> en el perfil{' '}
            <strong className="text-foreground">{activeProfile?.name}</strong>. Los registros duplicados se omitirán automáticamente.
          </p>
        }
        confirmText="Restaurar Ahora"
        cancelText="Cancelar"
        isLoading={isImportingJSON}
      />
    </div>
  );
};
