import { useState } from 'react';
import type { ReactNode } from 'react';
import { Input } from 'antd';
import { useTranslation } from 'react-i18next';

import * as authApi from '@/api/auth.ts';
import { feedback } from '@/lib/feedback.tsx';
import { useAuthRateLimit } from '@/hooks/useAuthRateLimit.ts';
import { SensitiveActionModal } from '@/pages/desktop/menu/settings/account/sensitive-action-modal.tsx';

type Request = {
  action: authApi.SensitiveActionName;
  title: string;
  description: ReactNode;
  confirmText: string;
  danger?: boolean;
  /** Receives the one-time confirmation and reports its own errors. */
  run: (challenge: string) => Promise<void>;
};

/**
 * Asks for the password, or for the two-factor code when that is on, before an
 * action the server always wants confirmed. Render `modal` in the page.
 */
export function useSensitiveConfirmation() {
  const { t } = useTranslation();
  const [pending, setPending] = useState<Request & { twoFactor: boolean }>();
  const [password, setPassword] = useState('');
  const [code, setCode] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const rateLimit = useAuthRateLimit();

  function close() {
    setPending(undefined);
    setPassword('');
    setCode('');
    setError('');
    rateLimit.clear();
  }

  async function ask(request: Request) {
    setBusy(true);
    try {
      // Which credential the server takes depends on 2FA, so ask it first.
      const rsp = await authApi.getTwoFactorStatus();
      const status = rsp.data as authApi.TwoFactorStatus | undefined;
      if (rsp.code !== 0 || typeof status?.enabled !== 'boolean') {
        feedback.error(rsp.msg);
        return;
      }
      close();
      setPending({ ...request, twoFactor: status.enabled });
    } catch {
      feedback.error(t('auth.verificationFailed'));
    } finally {
      setBusy(false);
    }
  }

  async function submit() {
    if (!pending || busy || rateLimit.isLocked) return;
    const { twoFactor } = pending;
    if (twoFactor ? !code.trim() : !password) return;
    setBusy(true);
    setError('');
    try {
      const verified = await authApi.verifySensitiveAction(
        pending.action,
        twoFactor ? undefined : password,
        twoFactor ? code.trim() : ''
      );
      const data = verified.data as authApi.SensitiveActionData | undefined;
      if (verified.code !== 0 || !data?.challenge) {
        setPassword('');
        setCode('');
        const limit = authApi.getAuthRateLimitData(verified);
        if (limit) rateLimit.lock(limit);
        setError(t('auth.verificationFailed'));
        return;
      }
      await pending.run(data.challenge);
      close();
    } catch {
      setError(t('auth.verificationFailed'));
    } finally {
      setBusy(false);
    }
  }

  const modal = (
    <SensitiveActionModal
      open={pending !== undefined}
      title={pending?.title ?? ''}
      description={pending?.description}
      confirmText={pending?.confirmText ?? ''}
      danger={pending?.danger}
      requirePassword={!pending?.twoFactor}
      password={password}
      onPasswordChange={setPassword}
      error={
        rateLimit.isLocked
          ? t('settings.account.authRateLimited', { seconds: rateLimit.retryAfter })
          : error
      }
      isLoading={busy}
      isLocked={rateLimit.isLocked}
      onSubmit={() => void submit()}
      onCancel={() => {
        if (!busy) close();
      }}
      submitDisabled={pending?.twoFactor === true && !code.trim()}
      extra={
        pending?.twoFactor ? (
          <Input
            autoFocus
            value={code}
            autoComplete="one-time-code"
            placeholder={t('settings.account.authCodeOrRecoveryCode')}
            disabled={busy || rateLimit.isLocked}
            onChange={(event) => setCode(event.target.value)}
            onPressEnter={() => void submit()}
          />
        ) : undefined
      }
    />
  );

  return { ask, modal, busy };
}
