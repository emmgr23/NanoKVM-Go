import { PageHeader, Section } from '@/components/rigel/page.tsx';

import { Advanced } from './advanced';
import { Datetime } from './datetime';
import { FingerRobot } from './finger-robot.tsx';
import { HdmiCapture } from './hdmi-capture.tsx';
import { Mdns } from './mdns.tsx';
import { MouseJiggler } from './mouse-jiggler.tsx';
import { Reboot } from './reboot.tsx';
import { Ssh } from './ssh.tsx';
import { VirtualDevices } from './virtual-devices';
import { Wifi } from './wifi.tsx';

export const Device = () => {
  return (
    <>
      <PageHeader tab="device" />
      <Section>
        <Ssh />
        <Mdns />
        <HdmiCapture />
      </Section>
      <Section>
        <VirtualDevices />
      </Section>
      <Section>
        <Wifi />
        <FingerRobot />
        <MouseJiggler />
      </Section>
      <Section>
        <Datetime />
      </Section>
      <Section>
        <Advanced />
      </Section>
      <Section>
        <Reboot />
      </Section>
    </>
  );
};
