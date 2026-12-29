import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/vm.ts';
import { RIGEL_VERSION, useRigelBuild } from '@/lib/rigel-version.ts';
import { normalizeVersion } from '@/lib/version.ts';
import { KvmWordmark } from '@/components/kvm-wordmark.tsx';
import { Card, SectionLabel } from '@/components/rigel/surfaces.tsx';

import { Community } from './community.tsx';
import { Diagnostic } from './diagnostic.tsx';
import { Hostname } from './hostname.tsx';
import { Information, type Info } from './information.tsx';
import { Orion } from './orion.tsx';
import { OtherApps } from './other-apps.tsx';

// À propos refait (01/12) : la marque et la version en tête, les
// informations en cartes à icône, puis les liens de Rigel. Une seule
// lecture de /api/vm/info pour l'en-tête et les cartes. 29/12 : les autres
// apps d'emmgr en dernier, sous les liens.
export const About = () => {
  const { t } = useTranslation();
  const [information, setInformation] = useState<Info>();
  const build = useRigelBuild();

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
            {RIGEL_VERSION}
          </div>
          {build && (
            <div className="mt-0.5 font-mono text-[11.5px] text-neutral-500">
              build {build.build}
              {build.commit ? ` · ${build.commit}` : ''}
            </div>
          )}
          {information && (
            <div className="mt-0.5 text-[11.5px] text-neutral-500">
              {t('settings.rigelKvm.basedOn', {
                version: normalizeVersion(information.application)
              })}
            </div>
          )}
        </div>
      </Card>

      <SectionLabel>{t('settings.about.information')}</SectionLabel>
      <Information information={information} />
      <Hostname />

      <Diagnostic />
      <Orion />

      <SectionLabel>{t('settings.aboutRigel.links')}</SectionLabel>
      <Community />

      <SectionLabel>{t('settings.emmgrApps.title')}</SectionLabel>
      <OtherApps />
    </>
  );
};
