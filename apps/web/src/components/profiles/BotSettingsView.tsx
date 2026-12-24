import React, { useEffect, useState, useCallback, useRef } from 'react';
import {
  Bot,
  Send,
  Copy,
  Check,
  Trash2,
  Bell,
  BellOff,
  ExternalLink,
  RefreshCw,
  Mic,
  MessageSquare,
  ShieldCheck,
  Terminal,
} from 'lucide-react';
import { useAuthStore } from '../../stores/authStore';
import { apiRequest } from '../../lib/api';

interface BotLink {
  id: string;
  userId: string;
  activeProfileId: string;
  activeProfileName?: string;
  provider: 'telegram' | 'whatsapp';
  externalChatId?: string;
  externalUsername?: string;
  otpCode?: string;
  status: 'pending' | 'linked' | 'revoked';
  alertsEnabled: boolean;
  expiresAt?: string;
  verifiedAt?: string;
  lastInteractionAt?: string;
  deepLink?: string;
}

interface BotStatus {
  telegramConfigured: boolean;
  telegramBotUsername?: string;
  whatsAppConfigured: boolean;
  sttConfigured: boolean;
  links: BotLink[];
}

interface BotButton {
  label: string;
  data: string;
}

interface BotReply {
  text: string;
  buttons?: BotButton[][];
}

interface ChatMessage {
  id: string;
  sender: 'user' | 'bot';
  text: string;
  buttons?: BotButton[][];
}

const QUICK_COMMANDS = [
  '/saldos',
  '/resumen',
  '/presupuestos',
  '/metas',
  '/proximos',
  '/perfil',
  '/ultimo',
];

function renderFormattedText(text: string): React.ReactNode {
  const parts = text.split(/(\*[^*]+\*|`[^`]+`)/g);
  return parts.map((part, idx) => {
    if (part.startsWith('*') && part.endsWith('*') && part.length > 2) {
      return (
        <strong key={idx} className="font-semibold text-foreground">
          {part.slice(1, -1)}
        </strong>
      );
    }
    if (part.startsWith('`') && part.endsWith('`') && part.length > 2) {
      return (
        <code key={idx} className="px-1 py-0.5 bg-muted/60 text-foreground text-[11px] font-mono">
          {part.slice(1, -1)}
        </code>
      );
    }
    return <React.Fragment key={idx}>{part}</React.Fragment>;
  });
}

export const BotSettingsView: React.FC = () => {
  const { activeProfile, profiles } = useAuthStore();
  const [status, setStatus] = useState<BotStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedProvider, setSelectedProvider] = useState<'telegram' | 'whatsapp'>('telegram');
  const [generating, setGenerating] = useState(false);
  const [copiedId, setCopiedId] = useState<string | null>(null);

  // Simulator state
  const [chat, setChat] = useState<ChatMessage[]>([
    {
      id: 'welcome',
      sender: 'bot',
      text: 'Simulador interactivo conectado a tu perfil activo. Prueba comandos como `/saldos` o escribe en lenguaje natural: `gasté 35 mil en almuerzo`.',
      buttons: [
        [
          { label: 'Saldos', data: 'cmd:saldos' },
          { label: 'Resumen', data: 'cmd:resumen' },
        ],
        [
          { label: 'Presupuestos', data: 'cmd:presupuestos' },
          { label: 'Próximos', data: 'cmd:proximos' },
        ],
      ],
    },
  ]);
  const [inputText, setInputText] = useState('');
  const [sending, setSending] = useState(false);
  const chatEndRef = useRef<HTMLDivElement>(null);

  const loadStatus = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const headers = activeProfile?.id ? { 'X-Profile-ID': activeProfile.id } : undefined;
      const res = await apiRequest<any>('/bot/status', { headers });
      const data = (res?.data || res) as BotStatus;
      setStatus({
        telegramConfigured: Boolean(data?.telegramConfigured),
        telegramBotUsername: data?.telegramBotUsername || '',
        whatsAppConfigured: Boolean(data?.whatsAppConfigured),
        sttConfigured: Boolean(data?.sttConfigured),
        links: Array.isArray(data?.links) ? data.links : [],
      });
    } catch (err: any) {
      setError(err.message || 'No se pudo cargar el estado del bot');
    } finally {
      setLoading(false);
    }
  }, [activeProfile?.id]);

  useEffect(() => {
    loadStatus();
  }, [loadStatus]);

  useEffect(() => {
    chatEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [chat]);

  const handleGenerateCode = async () => {
    setGenerating(true);
    setError(null);
    try {
      const headers = activeProfile?.id ? { 'X-Profile-ID': activeProfile.id } : undefined;
      await apiRequest('/bot/link-code', {
        method: 'POST',
        headers,
        body: JSON.stringify({ provider: selectedProvider }),
      });
      await loadStatus();
    } catch (err: any) {
      setError(err.message || 'No se pudo generar el código');
    } finally {
      setGenerating(false);
    }
  };

  const handleCopy = async (key: string, value: string) => {
    try {
      await navigator.clipboard.writeText(value);
      setCopiedId(key);
      setTimeout(() => setCopiedId(null), 2000);
    } catch {
      // ignore clipboard errors
    }
  };

  const handleToggleAlerts = async (link: BotLink) => {
    try {
      await apiRequest(`/bot/links/${link.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ alertsEnabled: !link.alertsEnabled }),
      });
      await loadStatus();
    } catch (err: any) {
      setError(err.message || 'Error al actualizar alertas');
    }
  };

  const handleChangeLinkProfile = async (link: BotLink, profileId: string) => {
    try {
      await apiRequest(`/bot/links/${link.id}`, {
        method: 'PATCH',
        body: JSON.stringify({ activeProfileId: profileId }),
      });
      await loadStatus();
    } catch (err: any) {
      setError(err.message || 'Error al cambiar perfil vinculado');
    }
  };

  const handleUnlink = async (linkId: string) => {
    try {
      await apiRequest(`/bot/links/${linkId}`, { method: 'DELETE' });
      await loadStatus();
    } catch (err: any) {
      setError(err.message || 'Error al desvincular el chat');
    }
  };

  const sendToSimulator = async (opts: { text?: string; callbackData?: string; label?: string }) => {
    if (sending) return;
    const userDisplay = opts.label || opts.text || '';
    if (userDisplay) {
      setChat((prev) => [
        ...prev,
        { id: `u-${Date.now()}-${Math.random()}`, sender: 'user', text: userDisplay },
      ]);
    }
    setSending(true);
    try {
      const headers = activeProfile?.id ? { 'X-Profile-ID': activeProfile.id } : undefined;
      const res = await apiRequest<any>('/bot/simulate', {
        method: 'POST',
        headers,
        body: JSON.stringify({
          text: opts.text || '',
          callbackData: opts.callbackData || '',
        }),
      });
      const reply = (res?.data || res) as BotReply;
      setChat((prev) => [
        ...prev,
        {
          id: `b-${Date.now()}-${Math.random()}`,
          sender: 'bot',
          text: reply?.text || 'Sin respuesta.',
          buttons: reply?.buttons,
        },
      ]);
    } catch (err: any) {
      setChat((prev) => [
        ...prev,
        {
          id: `b-err-${Date.now()}`,
          sender: 'bot',
          text: `Error al procesar: ${err.message || 'desconocido'}`,
        },
      ]);
    } finally {
      setSending(false);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = inputText.trim();
    if (!trimmed) return;
    setInputText('');
    sendToSimulator({ text: trimmed });
  };

  const baseUrl = typeof window !== 'undefined' ? window.location.origin : '';
  const pendingLinks = (status?.links || []).filter((l) => l.status === 'pending');
  const activeLinks = (status?.links || []).filter((l) => l.status === 'linked');

  return (
    <div className="space-y-6 animate-in fade-in duration-200">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 border-b border-border/40 pb-4">
        <div>
          <h2 className="text-lg font-bold tracking-tight flex items-center gap-2">
            <Bot className="w-5 h-5 text-foreground" />
            <span>Bot de WhatsApp y Telegram</span>
          </h2>
          <p className="text-xs text-muted-foreground mt-1">
            Registra gastos, ingresos y transferencias por texto o audio, consulta saldos y recibe alertas automáticas de presupuesto.
          </p>
        </div>
        <button
          type="button"
          onClick={loadStatus}
          disabled={loading}
          className="inline-flex items-center gap-1.5 px-3 py-1.5 border border-border text-xs font-medium hover:bg-muted/40 transition-colors self-start"
        >
          <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
          <span>Actualizar</span>
        </button>
      </div>

      {error && (
        <div className="border border-rose-500/40 bg-rose-500/10 px-4 py-2.5 text-xs text-rose-400">
          {error}
        </div>
      )}

      {/* Channel status strip */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div className="border border-border/60 p-3.5 space-y-1.5">
          <div className="flex items-center justify-between text-xs font-semibold">
            <span className="flex items-center gap-1.5">
              <MessageSquare className="w-3.5 h-3.5 text-sky-400" />
              Telegram Bot
            </span>
            <span className={status?.telegramConfigured ? 'text-emerald-400' : 'text-muted-foreground'}>
              {status?.telegramConfigured ? 'Configurado' : 'Sin token'}
            </span>
          </div>
          <p className="text-[11px] text-muted-foreground font-mono break-all">
            {baseUrl}/api/v1/webhooks/telegram
          </p>
        </div>

        <div className="border border-border/60 p-3.5 space-y-1.5">
          <div className="flex items-center justify-between text-xs font-semibold">
            <span className="flex items-center gap-1.5">
              <MessageSquare className="w-3.5 h-3.5 text-emerald-400" />
              WhatsApp Cloud API
            </span>
            <span className={status?.whatsAppConfigured ? 'text-emerald-400' : 'text-muted-foreground'}>
              {status?.whatsAppConfigured ? 'Configurado' : 'Sin token'}
            </span>
          </div>
          <p className="text-[11px] text-muted-foreground font-mono break-all">
            {baseUrl}/api/v1/webhooks/whatsapp
          </p>
        </div>

        <div className="border border-border/60 p-3.5 space-y-1.5">
          <div className="flex items-center justify-between text-xs font-semibold">
            <span className="flex items-center gap-1.5">
              <Mic className="w-3.5 h-3.5 text-amber-400" />
              Transcripción de Audio
            </span>
            <span className={status?.sttConfigured ? 'text-emerald-400' : 'text-muted-foreground'}>
              {status?.sttConfigured ? 'Activa' : 'Sin STT_API_KEY'}
            </span>
          </div>
          <p className="text-[11px] text-muted-foreground">
            Compatible con notas de voz (.ogg, .opus, .m4a).
          </p>
        </div>
      </div>

      {/* OTP Linking Panel */}
      <div className="border border-border/60 p-4 space-y-4">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h3 className="text-sm font-semibold flex items-center gap-1.5">
              <ShieldCheck className="w-4 h-4 text-foreground" />
              <span>Vincular un chat con código temporal</span>
            </h3>
            <p className="text-xs text-muted-foreground mt-0.5">
              Perfil inicial: <span className="font-medium text-foreground">{activeProfile?.name || 'Actual'}</span>. El código expira en 15 minutos.
            </p>
          </div>
          <div className="flex items-center gap-2">
            <div className="flex border border-border/60">
              <button
                type="button"
                onClick={() => setSelectedProvider('telegram')}
                className={`px-3 py-1.5 text-xs font-semibold transition-colors ${
                  selectedProvider === 'telegram'
                    ? 'bg-foreground text-background'
                    : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                Telegram
              </button>
              <button
                type="button"
                onClick={() => setSelectedProvider('whatsapp')}
                className={`px-3 py-1.5 text-xs font-semibold transition-colors ${
                  selectedProvider === 'whatsapp'
                    ? 'bg-foreground text-background'
                    : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                WhatsApp
              </button>
            </div>
            <button
              type="button"
              onClick={handleGenerateCode}
              disabled={generating}
              className="px-3.5 py-1.5 bg-primary text-primary-foreground text-xs font-semibold hover:opacity-90 disabled:opacity-50 transition-opacity"
            >
              {generating ? 'Generando...' : 'Generar código'}
            </button>
          </div>
        </div>

        {pendingLinks.length > 0 && (
          <div className="divide-y divide-border/40 border-t border-border/40 pt-3">
            {pendingLinks.map((link) => (
              <div key={link.id} className="py-2.5 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                <div className="space-y-0.5">
                  <div className="text-xs font-semibold capitalize">{link.provider} — pendiente de vincular</div>
                  <p className="text-[11px] text-muted-foreground">
                    Envía <code className="text-foreground font-mono">/start {link.otpCode}</code> o solo el código al bot.
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <span className="font-mono text-base font-bold tracking-widest border border-border px-3 py-1">
                    {link.otpCode}
                  </span>
                  <button
                    type="button"
                    onClick={() => handleCopy(link.id, link.otpCode || '')}
                    className="p-2 border border-border hover:bg-muted/40 transition-colors"
                    title="Copiar código"
                  >
                    {copiedId === link.id ? (
                      <Check className="w-3.5 h-3.5 text-emerald-400" />
                    ) : (
                      <Copy className="w-3.5 h-3.5" />
                    )}
                  </button>
                  {link.deepLink && (
                    <a
                      href={link.deepLink}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1 px-2.5 py-2 border border-border text-xs hover:bg-muted/40 transition-colors"
                    >
                      <span>Abrir</span>
                      <ExternalLink className="w-3 h-3" />
                    </a>
                  )}
                  <button
                    type="button"
                    onClick={() => handleUnlink(link.id)}
                    className="p-2 border border-border text-rose-400 hover:bg-rose-500/10 transition-colors"
                    title="Cancelar código"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Linked chats */}
      <div className="border border-border/60">
        <div className="px-4 py-3 border-b border-border/40">
          <h3 className="text-sm font-semibold">Chats vinculados ({activeLinks.length})</h3>
        </div>
        {activeLinks.length === 0 ? (
          <div className="px-4 py-6 text-xs text-muted-foreground text-center">
            No tienes chats externos vinculados todavía. Puedes generar un código arriba o probar el bot ahora mismo en el simulador.
          </div>
        ) : (
          <div className="divide-y divide-border/40">
            {activeLinks.map((link) => (
              <div key={link.id} className="px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div>
                  <div className="text-xs font-semibold capitalize">
                    {link.provider}{' '}
                    <span className="font-normal text-muted-foreground">
                      · {link.externalUsername || link.externalChatId}
                    </span>
                  </div>
                  <div className="text-[11px] text-muted-foreground">
                    Alertas automáticas: {link.alertsEnabled ? 'Activas (80% / 100% y recordatorios)' : 'Pausadas'}
                  </div>
                </div>
                <div className="flex items-center gap-2 flex-wrap">
                  <select
                    aria-label="Perfil activo del bot"
                    value={link.activeProfileId}
                    onChange={(e) => handleChangeLinkProfile(link, e.target.value)}
                    className="bg-background border border-border px-2 py-1.5 text-xs focus:outline-none focus:border-primary"
                  >
                    {profiles.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name} ({p.baseCurrency})
                      </option>
                    ))}
                  </select>
                  <button
                    type="button"
                    onClick={() => handleToggleAlerts(link)}
                    className="inline-flex items-center gap-1 px-2.5 py-1.5 border border-border text-xs hover:bg-muted/40 transition-colors"
                  >
                    {link.alertsEnabled ? (
                      <>
                        <Bell className="w-3.5 h-3.5 text-emerald-400" />
                        <span>Alertas ON</span>
                      </>
                    ) : (
                      <>
                        <BellOff className="w-3.5 h-3.5 text-muted-foreground" />
                        <span>Alertas OFF</span>
                      </>
                    )}
                  </button>
                  <button
                    type="button"
                    onClick={() => handleUnlink(link.id)}
                    className="inline-flex items-center gap-1 px-2.5 py-1.5 border border-rose-500/40 text-xs text-rose-400 hover:bg-rose-500/10 transition-colors"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                    <span>Desvincular</span>
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Interactive Simulator */}
      <div className="border border-border/60 flex flex-col">
        <div className="px-4 py-3 border-b border-border/40 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <div>
            <h3 className="text-sm font-semibold flex items-center gap-1.5">
              <Terminal className="w-4 h-4 text-foreground" />
              <span>Simulador interactivo en vivo</span>
            </h3>
            <p className="text-[11px] text-muted-foreground">
              Opera sobre tu perfil real ({activeProfile?.name || 'activo'}) con las mismas reglas de Telegram y WhatsApp.
            </p>
          </div>
          <button
            type="button"
            onClick={() => setChat((prev) => prev.slice(0, 1))}
            className="text-[11px] text-muted-foreground hover:text-foreground self-start"
          >
            Limpiar chat
          </button>
        </div>

        {/* Quick commands */}
        <div className="px-4 py-2 border-b border-border/40 flex items-center gap-1.5 overflow-x-auto">
          {QUICK_COMMANDS.map((cmd) => (
            <button
              key={cmd}
              type="button"
              disabled={sending}
              onClick={() => sendToSimulator({ text: cmd })}
              className="px-2 py-1 border border-border/60 text-[11px] font-mono text-muted-foreground hover:text-foreground hover:border-border shrink-0 transition-colors"
            >
              {cmd}
            </button>
          ))}
        </div>

        {/* Chat thread */}
        <div className="p-4 space-y-3 max-h-80 overflow-y-auto bg-background/50">
          {chat.map((m) => (
            <div
              key={m.id}
              className={`flex flex-col ${m.sender === 'user' ? 'items-end' : 'items-start'}`}
            >
              <div
                className={`max-w-[88%] px-3 py-2 text-xs whitespace-pre-wrap border ${
                  m.sender === 'user'
                    ? 'border-foreground/30 bg-muted/40 text-foreground'
                    : 'border-border/60 bg-background text-foreground'
                }`}
              >
                {renderFormattedText(m.text)}
              </div>
              {m.buttons && m.buttons.length > 0 && (
                <div className="mt-1.5 space-y-1 max-w-[88%]">
                  {m.buttons.map((row, rIdx) => (
                    <div key={rIdx} className="flex flex-wrap gap-1.5">
                      {row.map((btn) => (
                        <button
                          key={btn.data}
                          type="button"
                          disabled={sending}
                          onClick={() =>
                            sendToSimulator({
                              callbackData: btn.data,
                              label: btn.label,
                            })
                          }
                          className="px-2.5 py-1 border border-border text-[11px] font-medium hover:bg-muted/50 transition-colors disabled:opacity-50"
                        >
                          {btn.label}
                        </button>
                      ))}
                    </div>
                  ))}
                </div>
              )}
            </div>
          ))}
          <div ref={chatEndRef} />
        </div>

        {/* Input */}
        <form onSubmit={handleSubmit} className="p-3 border-t border-border/40 flex gap-2">
          <input
            type="text"
            value={inputText}
            onChange={(e) => setInputText(e.target.value)}
            placeholder="Ej: gasté 35 mil en almuerzo con Nu"
            className="flex-1 bg-background border border-border px-3 py-2 text-xs focus:outline-none focus:border-primary"
          />
          <button
            type="submit"
            disabled={sending || !inputText.trim()}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 bg-primary text-primary-foreground text-xs font-semibold hover:opacity-90 disabled:opacity-50 transition-opacity"
          >
            <Send className="w-3.5 h-3.5" />
            <span>Enviar</span>
          </button>
        </form>
      </div>
    </div>
  );
};
