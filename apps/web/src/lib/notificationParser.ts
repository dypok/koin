/**
 * MOB-06: 100% local Spanish bank notification / SMS parser.
 * Never transmits notification contents to any external server.
 */
export interface ParsedBankAlert {
  type: 'expense' | 'income';
  amount: string;
  currency?: string;
  merchant?: string;
  institutionHint?: string;
  note: string;
}

const INSTITUTIONS = [
  { hint: 'bancolombia', keys: ['bancolombia'] },
  { hint: 'nu', keys: ['nu bank', 'nubank', 'nu colombia', 'tu tarjeta nu', 'cuenta nu'] },
  { hint: 'nequi', keys: ['nequi'] },
  { hint: 'davivienda', keys: ['davivienda', 'daviplata'] },
  { hint: 'bbva', keys: ['bbva'] },
  { hint: 'scotiabank', keys: ['scotiabank', 'colpatria'] },
  { hint: 'bogota', keys: ['banco de bogota', 'bogotá'] },
  { hint: 'revolut', keys: ['revolut'] },
];

function normalizeAmount(raw: string): string | null {
  let clean = raw.replace(/\s/g, '');
  const hasDot = clean.includes('.');
  const hasComma = clean.includes(',');
  if (hasDot && hasComma) {
    if (clean.lastIndexOf(',') > clean.lastIndexOf('.')) {
      clean = clean.replace(/\./g, '').replace(',', '.');
    } else {
      clean = clean.replace(/,/g, '');
    }
  } else if (hasDot) {
    const parts = clean.split('.');
    if (parts[parts.length - 1].length === 3) {
      clean = clean.replace(/\./g, '');
    }
  } else if (hasComma) {
    const parts = clean.split(',');
    if (parts[parts.length - 1].length === 3) {
      clean = clean.replace(/,/g, '');
    } else {
      clean = clean.replace(',', '.');
    }
  }
  const num = Number(clean);
  if (!Number.isFinite(num) || num <= 0) return null;
  return String(Math.round(num * 100) / 100);
}

export function parseBankNotification(rawText: string): ParsedBankAlert | null {
  const text = rawText.trim();
  if (!text) return null;
  const lower = text.toLowerCase();

  // Detect transaction type
  const incomeKeywords = ['recibiste', 'te enviaron', 'consignacion', 'consignación', 'transferencia recibida', 'abono', 'deposito', 'depósito', 'pago recibido'];
  const isIncome = incomeKeywords.some((k) => lower.includes(k));
  const type: 'expense' | 'income' = isIncome ? 'income' : 'expense';

  // Extract amount & optional currency
  const amtRegex = /(?:usd|cop|eur|mxn|us\$|\$)\s*([0-9]{1,3}(?:[.,][0-9]{3})+(?:[.,][0-9]{1,2})?|[0-9]+(?:[.,][0-9]{1,2})?)/i;
  const fallbackAmtRegex = /([0-9]{1,3}(?:[.,][0-9]{3})+(?:[.,][0-9]{1,2})?|[0-9]+(?:[.,][0-9]{2}))\s*(cop|usd|eur|mxn|pesos)?/i;
  const match = text.match(amtRegex) || text.match(fallbackAmtRegex);
  if (!match) return null;

  const amount = normalizeAmount(match[1]);
  if (!amount) return null;

  let currency: string | undefined;
  if (/\busd\b|\bus\$/i.test(text)) currency = 'USD';
  else if (/\beur\b/i.test(text)) currency = 'EUR';
  else if (/\bmxn\b/i.test(text)) currency = 'MXN';
  else if (/\bcop\b|pesos/i.test(text)) currency = 'COP';

  // Detect bank / institution
  let institutionHint: string | undefined;
  for (const inst of INSTITUTIONS) {
    if (inst.keys.some((k) => lower.includes(k))) {
      institutionHint = inst.hint;
      break;
    }
  }

  // Extract merchant ("en COMERCIO el/con/por/...")
  let merchant: string | undefined;
  const merchantMatch = text.match(/\b(?:en|comercio|a)\s+([A-Z0-9][A-Za-z0-9\s.&\-]{2,36}?)(?:\s+(?:el|con|por|desde|fecha|tarj|t\.|\d{2}\/\d{2})|[.,]|$)/i);
  if (merchantMatch && merchantMatch[1]) {
    merchant = merchantMatch[1].trim();
  }

  const note = merchant
    ? `${isIncome ? 'Ingreso' : 'Compra'} en ${merchant}`
    : text.slice(0, 60);

  return {
    type,
    amount,
    currency,
    merchant,
    institutionHint,
    note,
  };
}
