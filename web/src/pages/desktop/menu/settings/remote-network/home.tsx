import { PageHeader } from '@/components/rigel/page.tsx';

import { RemoteNetworkComponentCard } from './component-card.tsx';
import type { RemoteNetworkComponent } from './types.ts';

type RemoteNetworkHomeProps = {
  components: readonly RemoteNetworkComponent[];
  onOpen: (id: string) => void;
};

/** Home page of the remote network section: one card per registered component. */
export const RemoteNetworkHome = ({ components, onOpen }: RemoteNetworkHomeProps) => {
  return (
    <>
      <PageHeader tab="remoteNetwork" />

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {components.map((component) => (
          <RemoteNetworkComponentCard key={component.id} component={component} onOpen={onOpen} />
        ))}
      </div>
    </>
  );
};
