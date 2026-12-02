import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/vm.ts';
import { normalizeVersion } from '@/lib/version.ts';
import { KvmWordmark } from '@/components/kvm-wordmark.tsx';
import { Card, SectionLabel } from '@/components/rigel/surfaces.tsx';

import { Community } from './community.tsx';
import { Hostname } from './hostname.tsx';
import { Information, type Info } from './information.tsx';

// À propos refait (01/12) : la marque et la version en tête, les
// informations en cartes à icône, puis les liens de Rigel. Une seule
// lecture de /api/vm/info pour l'en-tête et les cartes.
// Numéro du build et commit écrits par la CI (ci.yml, « Rigel build number »)
// à côté de l'interface. Absent en développement : rien n'est affiché.
type Build = { build: number; commit: string };

export const About = () => {
  const { t } = useTranslation();
  const [information, setInformation] = useState<Info>();
  const [build, setBuild] = useState<Build | null>(null);

  useEffect(() => {
    fetch('/rigel-build.json', { cache: 'no-store' })
      .then((r) => (r.ok ? r.json() : null))
      .then((b) => {
        if (b && typeof b.build === 'number')
          setBuild({ build: b.build, commit: String(b.commit ?? '') });
      })
      .catch(() => setBuild(null));
  }, []);

  useEffect(() => {
    api.getInfo().then((rsp: any) => {
      if (rsp.code !== 0) {
        console.log(rsp.msg);
        return;
      }
      setInformation(rsp.data);
    });
  }, []);

  return (
    <>
      <Card className="flex items-center justify-between gap-4 px-5 py-5">
        <div className="-ml-2">
          <KvmWordmark height={32} />
        </div>
        <div className="text-right">
          <div className="text-[11.5px] text-neutral-500">{t('settings.aboutRigel.version')}</div>
          <div className="mt-0.5 font-mono text-[15px] font-medium text-neutral-100">
            {information ? normalizeVersion(information.application) : '-'}
          </div>
          {build && (
            <div className="mt-0.5 font-mono text-[11.5px] text-neutral-500">
              build {build.build}
              {build.commit ? ` · ${build.commit}` : ''}
            </div>
          )}
        </div>
      </Card>

      <SectionLabel>{t('settings.about.information')}</SectionLabel>
      <Information information={information} />
      <Hostname />

      <SectionLabel>{t('settings.aboutRigel.links')}</SectionLabel>
      <Community />
    </>
  );
};
