import { useEffect, useState } from 'react';
import { Input, Switch } from 'antd';
import clsx from 'clsx';
import { useTranslation } from 'react-i18next';

import * as applicationApi from '@/api/application.ts';
import * as authApi from '@/api/auth.ts';
import { useAuthRateLimit } from '@/hooks/useAuthRateLimit.ts';

import { SensitiveActionModal } from '../account/sensitive-action-modal.tsx';

type SipeedTrustProps = {
  disabled: boolean;
  onBusyChange: (busy: boolean) => void;
};

// Rigel: also accept update packages signed by Sipeed. Hidden while the
// installed package pins no Rigel key, where there is nothing to choose.
export const SipeedTrust = ({ disabled, onBusyChange }: SipeedTrustProps) => {
  const { t } = useTranslation();
  const [isAvailable, setIsAvailable] = useState(false);
  const [isEnabled, setIsEnabled] = useState(false);
  const [isGateLoading, setIsGateLoading] = useState(false);
  const [pendingEnabled, setPendingEnabled] = useState<boolean | null>(null);
  const [isTwoFactorEnabled, setIsTwoFactorEnabled] = useState(true);
  const [password, setPassword] = useState('');
  const [code, setCode] = useState('');
  const [verificationError, setVerificationError] = useState('');
  const [controlError, setControlError] = useState('');
  const [isVerifying, setIsVerifying] = useState(false);
  const rateLimit = useAuthRateLimit();

  const isBusy = isGateLoading || isVerifying || pendingEnabled !== null;

  useEffect(() => {
    let active = true;

    applicationApi
      .getSipeedTrust()
      .then((rsp) => {
        if (!active || rsp.code !== 0) return;
        setIsEnabled(rsp.data?.enabled === true);
        setIsAvailable(rsp.data?.available === true);
      })
      .catch(() => {
        if (active) setIsAvailable(false);
      });

    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    onBusyChange(isBusy);
  }, [isBusy, onBusyChange]);

  useEffect(() => () => onBusyChange(false), [onBusyChange]);

  useEffect(() => {
    if (!rateLimit.isLocked) return;
    setVerificationError(t('settings.account.authRateLimited', { seconds: rateLimit.retryAfter }));
  }, [rateLimit.isLocked, rateLimit.retryAfter, t]);

  function clearVerification() {
    setPendingEnabled(null);
    setPassword('');
    setCode('');
    setVerificationError('');
    rateLimit.clear();
  }

  function failVerification(message: string) {
    setPassword('');
    setCode('');
    setVerificationError(message);
  }

  function requestChange(nextEnabled: boolean) {
    if (disabled || isBusy || nextEnabled === isEnabled) return;

    setIsGateLoading(true);
    setControlError('');
    authApi
      .getTwoFactorStatus()
      .then((rsp) => {
        const status = rsp.data as authApi.TwoFactorStatus | undefined;
        if (rsp.code !== 0 || typeof status?.enabled !== 'boolean') {
          throw new Error('invalid two-factor status');
        }
        clearVerification();
        setIsTwoFactorEnabled(status.enabled);
        setPendingEnabled(nextEnabled);
      })
      .catch(() => setControlError(t('settings.update.sipeedTrust.changeFailed')))
      .finally(() => setIsGateLoading(false));
  }

  async function changeTrust(nextEnabled: boolean) {
    const rsp = await authApi.verifySensitiveAction(
      'update_signature_verification',
      isTwoFactorEnabled ? undefined : password,
      isTwoFactorEnabled ? code.trim() : ''
    );
    const data = rsp.data as authApi.SensitiveActionData | undefined;
    if (rsp.code !== 0 || !data?.challenge) {
      const limit = authApi.getAuthRateLimitData(rsp);
      failVerification(
        limit && rateLimit.lock(limit)
          ? t('settings.account.authRateLimited', { seconds: limit.retryAfter })
          : t('auth.verificationFailed')
      );
      return;
    }

    const updated = await applicationApi.setSipeedTrust(nextEnabled, data.challenge);
    if (updated.code !== 0 || updated.data?.enabled !== nextEnabled) {
      failVerification(t('settings.update.sipeedTrust.changeFailed'));
      return;
    }

    setIsEnabled(nextEnabled);
    clearVerification();
  }

  function submitVerification() {
    const nextEnabled = pendingEnabled;
    if (
      nextEnabled === null ||
      isVerifying ||
      rateLimit.isLocked ||
      (isTwoFactorEnabled ? !code.trim() : !password)
    ) {
      return;
    }

    setIsVerifying(true);
    setVerificationError('');
    changeTrust(nextEnabled)
      .catch(() => failVerification(t('settings.update.sipeedTrust.changeFailed')))
      .finally(() => setIsVerifying(false));
  }

  if (!isAvailable) return null;

  return (
    <>
      <div className="flex items-center justify-between gap-4 py-3">
        <div className="flex min-w-0 flex-col space-y-1">
          <span>{t('settings.update.sipeedTrust.title')}</span>
          <span className={clsx('text-xs', isEnabled ? 'text-red-400' : 'text-neutral-500')}>
            {t(
              isEnabled
                ? 'settings.update.sipeedTrust.onDesc'
                : 'settings.update.sipeedTrust.offDesc'
            )}
          </span>
          {controlError && (
            <span role="alert" className="text-xs text-red-400">
              {controlError}
            </span>
          )}
        </div>

        <Switch
          aria-label={t('settings.update.sipeedTrust.title')}
          checked={isEnabled}
          loading={isGateLoading}
          disabled={disabled || isBusy}
          onChange={requestChange}
        />
      </div>

      <SensitiveActionModal
        open={pendingEnabled !== null}
        title={t('settings.update.sipeedTrust.title')}
        description={t(
          pendingEnabled
            ? 'settings.update.sipeedTrust.enableAuthDesc'
            : 'settings.update.sipeedTrust.disableAuthDesc'
        )}
        confirmText={t(
          pendingEnabled
            ? 'settings.update.sipeedTrust.enableConfirm'
            : 'settings.update.sipeedTrust.disableConfirm'
        )}
        danger={pendingEnabled === true}
        requirePassword={!isTwoFactorEnabled}
        password={password}
        onPasswordChange={setPassword}
        error={verificationError}
        isLoading={isVerifying}
        isLocked={rateLimit.isLocked}
        onSubmit={submitVerification}
        onCancel={() => {
          if (!isVerifying) clearVerification();
        }}
        submitDisabled={isTwoFactorEnabled && !code.trim()}
        extra={
          isTwoFactorEnabled ? (
            <Input
              autoFocus
              value={code}
              autoComplete="one-time-code"
              placeholder={t('settings.account.authCodeOrRecoveryCode')}
              disabled={isVerifying || rateLimit.isLocked}
              onChange={(event) => setCode(event.target.value)}
              onPressEnter={submitVerification}
            />
          ) : undefined
        }
      />
    </>
  );
};
