import { useEffect, useState } from 'react';
import { Switch } from 'antd';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/application.ts';

type AutoCheckProps = {
  disabled: boolean;
  onChange: () => void;
};

export const AutoCheck = ({ disabled, onChange }: AutoCheckProps) => {
  const { t } = useTranslation();

  const [isLoading, setIsLoading] = useState(true);
  const [isEnabled, setIsEnabled] = useState(true);

  useEffect(() => {
    let cancelled = false;
    api
      .getAutoCheck()
      .then((rsp) => {
        if (!cancelled && rsp.code === 0) setIsEnabled(rsp.data.enabled);
      })
      .catch(() => {})
      .finally(() => {
        if (!cancelled) setIsLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  function toggle() {
    if (disabled || isLoading) return;
    const enable = !isEnabled;
    setIsLoading(true);
    api
      .setAutoCheck(enable)
      .then((rsp) => {
        if (rsp.code !== 0) return;
        setIsEnabled(enable);
        onChange();
      })
      .catch(() => {})
      .finally(() => setIsLoading(false));
  }

  return (
    <div className="flex items-center justify-between py-3">
      <div className="flex flex-col pr-3">
        <span>{t('settings.update.autoCheck')}</span>
        <span className="text-xs text-neutral-500">{t('settings.update.autoCheckDesc')}</span>
      </div>

      <Switch checked={isEnabled} disabled={disabled} loading={isLoading} onChange={toggle} />
    </div>
  );
};
