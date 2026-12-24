import React, { useState, useEffect } from 'react';
import { Users, Palette, Shield, Tag, Download, Coins, Bot } from 'lucide-react';
import { ProfileStreamingView } from './ProfileStreamingView';
import { CurrencySettingsView } from './CurrencySettingsView';
import { AppearanceSettingsView } from './AppearanceSettingsView';
import { SecuritySettingsView } from './SecuritySettingsView';
import { CategoriesManagerView } from '../categories/CategoriesManagerView';
import { DataExportView } from './DataExportView';
import { BotSettingsView } from './BotSettingsView';

export type SettingsSubTab =
  | 'profiles'
  | 'currencies'
  | 'appearance'
  | 'security'
  | 'categories'
  | 'data'
  | 'bot';

interface SettingsHubProps {
  initialSubTab?: SettingsSubTab;
  onSubTabChange?: (tab: SettingsSubTab) => void;
  onOpenOnboarding?: () => void;
}

export const SettingsHub: React.FC<SettingsHubProps> = ({
  initialSubTab = 'profiles',
  onSubTabChange,
  onOpenOnboarding,
}) => {
  const [subTab, setSubTab] = useState<SettingsSubTab>(initialSubTab);

  useEffect(() => {
    if (initialSubTab) {
      setSubTab(initialSubTab);
    }
  }, [initialSubTab]);

  const handleSubTabChange = (t: SettingsSubTab) => {
    setSubTab(t);
    onSubTabChange?.(t);
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-200">
      {/* Subtab Navigation (Flat typographic tabs with 1px border, zero cards) */}
      <div className="flex items-center gap-1 border-b border-border/40 pb-2 overflow-x-auto">
        <button
          onClick={() => handleSubTabChange('profiles')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'profiles'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Users className="w-3.5 h-3.5" />
          <span>Perfiles</span>
        </button>

        <button
          onClick={() => handleSubTabChange('currencies')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'currencies'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Coins className="w-3.5 h-3.5" />
          <span>Divisas y Tasas</span>
        </button>

        <button
          onClick={() => handleSubTabChange('categories')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'categories'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Tag className="w-3.5 h-3.5" />
          <span>Categorías</span>
        </button>

        <button
          onClick={() => handleSubTabChange('appearance')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'appearance'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Palette className="w-3.5 h-3.5" />
          <span>Apariencia</span>
        </button>

        <button
          onClick={() => handleSubTabChange('security')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'security'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Shield className="w-3.5 h-3.5" />
          <span>Seguridad y PIN</span>
        </button>

        <button
          onClick={() => handleSubTabChange('data')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'data'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Download className="w-3.5 h-3.5" />
          <span>Datos y Respaldo</span>
        </button>

        <button
          onClick={() => handleSubTabChange('bot')}
          className={`flex items-center gap-1.5 px-2.5 py-2 text-xs font-semibold transition-colors shrink-0 ${
            subTab === 'bot'
              ? 'bg-primary/10 text-primary border-b-2 border-primary'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Bot className="w-3.5 h-3.5" />
          <span>Bot</span>
        </button>
      </div>

      {/* Render active subview */}
      <div>
        {subTab === 'profiles' && <ProfileStreamingView onOpenOnboarding={onOpenOnboarding} />}
        {subTab === 'currencies' && <CurrencySettingsView />}
        {subTab === 'categories' && <CategoriesManagerView />}
        {subTab === 'appearance' && <AppearanceSettingsView />}
        {subTab === 'security' && <SecuritySettingsView />}
        {subTab === 'data' && <DataExportView />}
        {subTab === 'bot' && <BotSettingsView />}
      </div>
    </div>
  );
};

