import { PageHeader, Section } from '@/components/rigel/page.tsx';

import { Bitrate } from './bitrate.tsx';
import { Edid } from './edid.tsx';
import { Fps } from './fps.tsx';
import { Gop } from './gop.tsx';
import { RateControl } from './rate-control.tsx';
import { Scale } from './scale.tsx';
import { VideoMode } from './video-mode.tsx';

export const Screen = () => {
  return (
    <>
      <PageHeader tab="screen" />
      <Section>
        <VideoMode />
        <RateControl />
        <Bitrate />
      </Section>
      <Section>
        <Gop />
        <Fps />
        <Scale />
      </Section>
      <Section>
        <Edid />
      </Section>
    </>
  );
};
