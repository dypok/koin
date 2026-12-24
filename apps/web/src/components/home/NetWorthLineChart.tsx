import React from 'react';
import {
  ResponsiveContainer,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
} from 'recharts';
import { TrendingUp, TrendingDown } from 'lucide-react';
import type { NetWorthHistoryPointDTO } from '@koin/shared';
import { formatMoney, formatCompactMoney } from '../../lib/currency';

interface NetWorthLineChartProps {
  items: NetWorthHistoryPointDTO[];
  currency: string;
  months: number;
  onChangeMonths: (months: number) => void;
  expanded?: boolean;
}

const formatMonthShort = (period: string) => {
  const [y, m] = period.split('-').map(Number);
  if (!y || !m) return period;
  return new Intl.DateTimeFormat('es-CO', { month: 'short' })
    .format(new Date(y, m - 1, 1))
    .replace('.', '');
};

export const NetWorthLineChart: React.FC<NetWorthLineChartProps> = ({
  items,
  currency,
  months,
  onChangeMonths,
  expanded = false,
}) => {
  const chartData = items.map((item) => ({
    monthPeriod: item.monthPeriod,
    label: formatMonthShort(item.monthPeriod),
    netWorth: parseFloat(item.netWorth) || 0,
    monthlyDelta: parseFloat(item.monthlyDelta) || 0,
    assets: parseFloat(item.assets) || 0,
    liabilities: parseFloat(item.liabilities) || 0,
  }));

  const first = chartData[0]?.netWorth ?? 0;
  const last = chartData[chartData.length - 1]?.netWorth ?? 0;
  const diff = last - first;
  const pct = first !== 0 ? (diff / Math.abs(first)) * 100 : 0;
  const isPositive = diff >= 0;

  return (
    <div className="border border-border/40 bg-background p-4 space-y-3">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
        <div>
          <h4 className="text-xs font-bold uppercase tracking-wider text-foreground">
            Evolución del Patrimonio Neto
          </h4>
          <div className="flex items-center gap-2 mt-0.5 text-[11px] font-mono">
            <span className="text-foreground font-semibold">{formatMoney(last, currency)}</span>
            <span
              className={`inline-flex items-center gap-1 ${
                isPositive ? 'text-emerald-500' : 'text-rose-500'
              }`}
            >
              {isPositive ? (
                <TrendingUp className="w-3 h-3" />
              ) : (
                <TrendingDown className="w-3 h-3" />
              )}
              <span>
                {isPositive ? '+' : ''}
                {formatMoney(diff, currency)}
                {first !== 0 ? ` (${isPositive ? '+' : ''}${pct.toFixed(1)}%)` : ''}
              </span>
            </span>
          </div>
        </div>

        <div className="flex items-center border border-border/50 bg-muted/10 p-0.5 text-[11px] font-mono self-start sm:self-auto">
          {[6, 12].map((m) => (
            <button
              key={m}
              type="button"
              onClick={() => onChangeMonths(m)}
              className={`px-2 py-0.5 transition-colors ${
                months === m
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              }`}
            >
              {m}M
            </button>
          ))}
        </div>
      </div>

      <div className={expanded ? 'h-72 w-full' : 'h-48 w-full'}>
        {chartData.length === 0 ? (
          <div className="h-full flex items-center justify-center text-xs text-muted-foreground font-mono">
            Sin datos históricos suficientes aún.
          </div>
        ) : (
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={chartData} margin={{ top: 8, right: 12, left: 0, bottom: 0 }}>
              <defs>
                <linearGradient id="koinNetWorthFill" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="hsl(var(--primary))" stopOpacity={0.28} />
                  <stop offset="95%" stopColor="hsl(var(--primary))" stopOpacity={0.02} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="hsl(var(--border))" opacity={0.35} />
              <XAxis
                dataKey="label"
                tick={{ fill: 'hsl(var(--muted-foreground))', fontSize: 11 }}
                axisLine={{ stroke: 'hsl(var(--border))' }}
                tickLine={false}
              />
              <YAxis
                tickFormatter={(v) => formatCompactMoney(v, currency)}
                tick={{ fill: 'hsl(var(--muted-foreground))', fontSize: 11 }}
                axisLine={false}
                tickLine={false}
                width={64}
              />
              <Tooltip
                content={({ active, payload }) => {
                  if (!active || !payload || !payload.length) return null;
                  const point = payload[0].payload;
                  const deltaPos = point.monthlyDelta >= 0;
                  return (
                    <div className="border border-border/60 bg-background/95 backdrop-blur-sm px-3 py-2 text-[11px] font-mono shadow-lg space-y-1">
                      <p className="text-muted-foreground uppercase font-bold">{point.monthPeriod}</p>
                      <p className="text-foreground font-bold">
                        Patrimonio: {formatMoney(point.netWorth, currency)}
                      </p>
                      <p className={deltaPos ? 'text-emerald-500' : 'text-rose-500'}>
                        Variación mes: {deltaPos ? '+' : ''}
                        {formatMoney(point.monthlyDelta, currency)}
                      </p>
                    </div>
                  );
                }}
              />
              <Area
                type="monotone"
                dataKey="netWorth"
                stroke="hsl(var(--primary))"
                strokeWidth={2}
                fillOpacity={1}
                fill="url(#koinNetWorthFill)"
                activeDot={{ r: 4, fill: 'hsl(var(--primary))' }}
              />
            </AreaChart>
          </ResponsiveContainer>
        )}
      </div>
    </div>
  );
};
