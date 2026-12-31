import { useEffect, useRef, useState } from 'react';
import { Input, Segmented, Select, Slider, Switch } from 'antd';
import { KeyRoundIcon, RefreshCwIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { KvmScreenSettings } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { PageHeader, Section } from '@/components/rigel/page.tsx';
import { StatusDot } from '@/components/rigel/surfaces.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';

import { SettingRow } from '../screen/setting-row.tsx';

// Écran du boîtier depuis la page web (W1) : les mêmes réglages que sur
// l'écran lui-même, appliqués en moins d'une seconde (l'écran relit
// rigel.conf toutes les 300 ms), puis le code de l'écran (Q8).

const buttonClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg border border-neutral-700/60 bg-neutral-800/60 px-3.5 text-[13px] font-medium text-neutral-200 transition-colors hover:border-neutral-500 hover:text-neutral-50 disabled:cursor-default disabled:opacity-50';
const primaryClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg bg-[var(--rigel-accent)] px-4 text-[13px] font-semibold text-[var(--rigel-on-accent)] transition-opacity hover:opacity-90 disabled:cursor-default disabled:opacity-50';

// Langues de l'écran (ui2, i18n/strings.json), chacune dans sa langue.
const languages = [
  ['en', 'English'],
  ['fr', 'Français'],
  ['es', 'Español'],
  ['zh', '中文'],
  ['pt', 'Português'],
  ['de', 'Deutsch'],
  ['ru', 'Русский'],
  ['uk', 'Українська'],
  ['ja', '日本語']
];

const label = (text: string) => <span className="text-[14px] text-neutral-200">{text}</span>;

export const KvmScreen = () => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [settings, setSettings] = useState<KvmScreenSettings>();
  const [pinSet, setPinSet] = useState(false);
  const [pin, setPin] = useState('');
  const [brightness, setBrightness] = useState(75);
  const timer = useRef<number>();

  useEffect(() => {
    api
      .getKvmScreen()
      .then((rsp) => {
        if (rsp.code !== 0) return;
        setSettings(rsp.data.settings);
        setBrightness(rsp.data.settings.brightness);
        setPinSet(rsp.data.pin_set);
      })
      .catch(() => {});
    return () => window.clearTimeout(timer.current);
  }, []);

  const save = async (change: Partial<KvmScreenSettings>) => {
    if (!settings) return;
    const next = { ...settings, ...change };
    setSettings(next);
    const rsp = await api.setKvmScreen(next);
    if (rsp.code !== 0) feedback.error(rsp.msg);
  };

  // Luminosité : enregistrée 300 ms après le dernier mouvement du curseur,
  // pas à chaque cran.
  const changeBrightness = (v: number) => {
    setBrightness(v);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => save({ brightness: v }), 300);
  };

  const savePin = async (value: string) => {
    const rsp = await api.setKvmScreenPin(value);
    if (rsp.code !== 0) {
      feedback.error(rsp.msg);
      return;
    }
    setPinSet(value !== '');
    setPin('');
  };

  const switchSipeed = async () => {
    const rsp = await api.switchToSipeed();
    if (rsp.code !== 0) feedback.error(rsp.msg);
  };

  if (!settings) return <PageHeader tab="kvmScreen" />;

  return (
    <>
      <PageHeader tab="kvmScreen" />
      <Section>
        <SettingRow
          label={label(k('brightness'))}
          control={
            <Slider min={20} max={100} step={5} value={brightness} onChange={changeBrightness} />
          }
        />
        <SettingRow
          label={label(k('standby'))}
          control={
            <Segmented
              block
              value={settings.standby}
              onChange={(v) => save({ standby: Number(v) })}
              options={[
                { value: 0, label: k('min1') },
                { value: 1, label: k('min5') },
                { value: 2, label: k('never') }
              ]}
            />
          }
        />
        <SettingRow
          label={label(k('orientation'))}
          control={
            <Segmented
              block
              value={settings.orientation}
              onChange={(v) => save({ orientation: Number(v) })}
              options={[0, 1, 2, 3].map((q) => ({ value: q, label: `${q * 90}°` }))}
            />
          }
        />
        <SettingRow
          label={label(k('screenLanguage'))}
          control={
            <Select
              className="w-full"
              value={settings.language}
              onChange={(v) => save({ language: v })}
              options={languages.map(([value, name]) => ({ value, label: name }))}
            />
          }
        />
      </Section>

      <Section>
        <SettingRow
          label={label(k('theme'))}
          desktopControlWidth={380}
          control={
            <Segmented
              block
              value={settings.theme}
              onChange={(v) => save({ theme: Number(v) })}
              options={['dark', 'light', 'cyberpunk', 'neon'].map((n, i) => ({
                value: i,
                label: k(n)
              }))}
            />
          }
        />
        <SettingRow
          label={label(k('home'))}
          desktopControlWidth={380}
          control={
            <Select
              className="w-full"
              value={settings.home}
              onChange={(v) => save({ home: v })}
              options={['homeFull', 'homeClock', 'homeDashboard', 'homeRotate'].map((n, i) => ({
                value: i,
                label: k(n)
              }))}
            />
          }
        />
      </Section>

      <Section title={k('pinTitle')}>
        <div className="flex flex-col gap-3">
          <div className="flex items-center gap-2 text-[14px] text-neutral-200">
            <StatusDot tone={pinSet ? 'green' : 'amber'} />
            {pinSet ? k('pinOn') : k('pinOff')}
          </div>
          <div className="text-[13px] text-neutral-500">{k('pinHint')}</div>
          <div className="flex flex-wrap items-center gap-2">
            <Input.Password
              className="w-40"
              inputMode="numeric"
              maxLength={8}
              value={pin}
              placeholder="••••"
              onChange={(e) => setPin(e.target.value.replace(/\D/g, ''))}
              onPressEnter={() => pin.length >= 4 && savePin(pin)}
            />
            <ButtonBase
              className={primaryClass}
              disabled={pin.length < 4}
              onClick={() => savePin(pin)}
            >
              <KeyRoundIcon size={15} />
              {k('pinSet')}
            </ButtonBase>
            {pinSet && (
              <ButtonBase className={buttonClass} onClick={() => savePin('')}>
                {k('pinRemove')}
              </ButtonBase>
            )}
          </div>
        </div>
        <SettingRow
          label={label(k('publicMode'))}
          description={k('publicModeHint')}
          desktopControlWidth={60}
          control={
            <Switch
              aria-label={k('publicMode')}
              checked={pinSet && settings.public_mode}
              disabled={!pinSet}
              onChange={(v) => save({ public_mode: v })}
            />
          }
        />
      </Section>

      <Section>
        <SettingRow
          label={label(k('sipeed'))}
          description={k('sipeedHint')}
          desktopControlWidth={150}
          control={
            <ButtonBase className={buttonClass} onClick={switchSipeed}>
              <RefreshCwIcon size={15} />
              Sipeed
            </ButtonBase>
          }
        />
      </Section>
    </>
  );
};
