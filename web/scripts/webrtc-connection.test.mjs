import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import ts from 'typescript';

const webRoot = path.resolve(import.meta.dirname, '..');
const jsx = (type, props) => ({ type, props });

function loadModule(relativePath, modules = {}, globals = {}) {
  const file = path.join(webRoot, relativePath);
  const output = ts.transpileModule(fs.readFileSync(file, 'utf8'), {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2022,
      jsx: ts.JsxEmit.ReactJSX
    },
    fileName: file
  }).outputText;
  const module = { exports: {} };
  vm.runInNewContext(
    output,
    {
      console,
      ...globals,
      exports: module.exports,
      module,
      require(specifier) {
        if (specifier === 'react/jsx-runtime') return { jsx, jsxs: jsx };
        assert.ok(specifier in modules, `Unexpected import: ${specifier}`);
        return modules[specifier];
      }
    },
    { filename: file }
  );
  return module.exports;
}

const types = loadModule('src/types/index.ts');
const videoStatus = loadModule('src/pages/desktop/screen/video-status.ts', { '@/types': types });
const atomNames = [
  'videoParametersAtom',
  'videoStatusAtom',
  'videoBandwidthWarningAtom',
  'videoLectureBloqueeAtom',
  'videoVolumeAtom',
  'remoteScreenAspectRatioAtom',
  'webrtcConnectionFailedAtom'
];
const atoms = Object.fromEntries(atomNames.map((name) => [name, name]));

function createHooks(values, onState) {
  const effects = [];
  const states = [];
  let stateIndex = 0;
  const refs = [];
  let refIndex = 0;
  return {
    effects,
    states,
    // Nouveau rendu : les états et les refs gardent leur valeur.
    rerender() {
      stateIndex = 0;
      refIndex = 0;
      effects.length = 0;
    },
    react: {
      useEffect: (effect) => effects.push(effect),
      useLayoutEffect() {},
      useRef(current) {
        const index = refIndex++;
        if (!(index in refs)) refs[index] = { current };
        return refs[index];
      },
      useState(initial) {
        const index = stateIndex++;
        if (!(index in states)) states[index] = initial;
        return [
          states[index],
          (value) => {
            states[index] = typeof value === 'function' ? value(states[index]) : value;
            onState?.(index);
          }
        ];
      }
    },
    jotai: {
      useAtomValue: (atom) => values.get(atom),
      useSetAtom: (atom) => (value) => values.set(atom, value),
      useAtom: (atom) => [values.get(atom), (value) => values.set(atom, value)]
    }
  };
}

// Ordre des useState dans le composant : tentative, isPlaying, isLoading.
const ETAT_TENTATIVE = 0;
const ETAT_CHARGEMENT = 2;

function mountWebrtc(codec, { authClose = false } = {}) {
  const values = new Map([
    [atoms.videoParametersAtom, { scale: 1 }],
    [atoms.videoVolumeAtom, 0]
  ]);
  let render;
  const hooks = createHooks(values, (index) => {
    if (index === ETAT_TENTATIVE) render();
  });
  const peers = [];
  const sockets = [];
  const timers = new Map();
  let now = 0;
  let timerId = 0;
  const component = loadModule(
    `src/pages/desktop/screen/${codec}-webrtc.tsx`,
    {
      react: hooks.react,
      jotai: hooks.jotai,
      antd: { Spin: 'Spin' },
      clsx: { __esModule: true, default: () => '' },
      'react-i18next': { useTranslation: () => ({ t: (key) => key }) },
      '@/api/stream.ts': {
        [codec === 'h264' ? 'webrtcH264' : 'webrtcH265']: () => {
          const ws = { readyState: 0, close() {} };
          sockets.push(ws);
          return ws;
        }
      },
      '@/types': types,
      '@/lib/auth-session.ts': { handleAuthSessionClose: () => authClose },
      '@/lib/lancer-video.ts': { lancerVideo() {} },
      '@/lib/rtc-stats.ts': { setActiveVideoConnection() {}, clearActiveVideoConnection() {} },
      '@/lib/webrtc-relance.ts': loadModule('src/lib/webrtc-relance.ts'),
      '@/jotai/screen.ts': atoms,
      '../microphone-context.tsx': { useMicrophone: () => ({ registerAudioTransport() {} }) },
      './audio-volume.ts': { disposeAudioVolumeSynchronization() {} },
      './screen-viewport.tsx': { ScreenViewport: 'ScreenViewport' },
      './use-screen-layout.ts': {
        useScreenLayout: () => ({}),
        usePortalDetectionFromElement() {},
        useScreenSourceSize() {}
      },
      './video-status.ts': videoStatus
    },
    {
      RTCPeerConnection: class {
        connectionState = 'new';
        constructor() {
          peers.push(this);
        }
        close() {
          this.connectionState = 'closed';
          this.onconnectionstatechange?.();
        }
      },
      WebSocket: { CONNECTING: 0, OPEN: 1 },
      document: { visibilityState: 'visible', addEventListener() {}, removeEventListener() {} },
      window: { addEventListener() {}, removeEventListener() {} },
      setTimeout(callback, delay) {
        timers.set(++timerId, { callback, at: now + delay });
        return timerId;
      },
      clearTimeout: (id) => timers.delete(id),
      setInterval: () => 0,
      clearInterval() {}
    }
  );
  let cleanups = [];
  render = () => {
    cleanups.forEach((cleanup) => cleanup?.());
    hooks.rerender();
    component[codec === 'h264' ? 'H264Webrtc' : 'H265Webrtc']();
    cleanups = hooks.effects.map((effect) => effect());
  };
  render();
  return {
    failed: () => values.get(atoms.webrtcConnectionFailedAtom),
    loading: () => hooks.states[ETAT_CHARGEMENT],
    attempts: () => peers.length / 2,
    advance(milliseconds) {
      const fin = now + milliseconds;
      for (;;) {
        let next;
        for (const [id, timer] of timers) {
          if (timer.at <= fin && (!next || timer.at < next[1].at)) next = [id, timer];
        }
        if (!next) break;
        timers.delete(next[0]);
        now = next[1].at;
        next[1].callback();
      }
      now = fin;
    },
    // Les pairs vont par deux (vidéo, audio) ; la vidéo du dernier essai.
    connect(state) {
      const video = peers[peers.length - 2];
      video.connectionState = state;
      video.onconnectionstatechange();
    },
    closeSocket() {
      sockets[sockets.length - 1].onclose?.({ code: 1006 });
    },
    receiveStatus(status) {
      sockets[sockets.length - 1].onmessage({
        data: JSON.stringify({ event: 'video-status', data: String(status) })
      });
    },
    cleanup: () => cleanups.forEach((cleanup) => cleanup?.())
  };
}

// 20 s de connexion puis 1, 2, 4, 8, 15 s de relance.
const PREMIER_ECHEC_MS = 20000;

for (const codec of ['h264', 'h265']) {
  test(`${codec}: a slow first connection is retried, not reported`, () => {
    const screen = mountWebrtc(codec);
    screen.receiveStatus(types.VideoStatus.Normal);
    screen.advance(PREMIER_ECHEC_MS);
    assert.equal(screen.failed(), false);
    screen.advance(1000);
    assert.equal(screen.attempts(), 2);
    screen.connect('connected');
    assert.equal(screen.failed(), false);
    assert.equal(screen.loading(), false);
    screen.cleanup();
  });

  test(`${codec}: an established connection cancels the timeout`, () => {
    const screen = mountWebrtc(codec);
    screen.connect('connected');
    screen.advance(60000);
    assert.equal(screen.failed(), false);
    assert.equal(screen.attempts(), 1);
    assert.equal(screen.loading(), false);
    screen.cleanup();
  });

  test(`${codec}: the failure message only appears after every retry`, () => {
    const screen = mountWebrtc(codec);
    for (const delay of [1000, 2000, 4000, 8000, 15000]) {
      screen.connect('failed');
      assert.equal(screen.failed(), false);
      screen.advance(delay);
    }
    assert.equal(screen.attempts(), 6);
    screen.connect('failed');
    assert.equal(screen.failed(), true);
    assert.equal(screen.loading(), false);
    screen.cleanup();
  });

  test(`${codec}: the video comes back by itself after the KVM restarts`, () => {
    const screen = mountWebrtc(codec);
    screen.connect('connected');
    screen.closeSocket();
    screen.connect('disconnected');
    screen.advance(1000);
    assert.equal(screen.attempts(), 2);
    screen.advance(PREMIER_ECHEC_MS);
    screen.advance(2000);
    screen.connect('connected');
    assert.equal(screen.failed(), false);
    screen.cleanup();
  });

  test(`${codec}: a short disconnection that recovers does not rebuild`, () => {
    const screen = mountWebrtc(codec);
    screen.connect('connected');
    screen.connect('disconnected');
    screen.advance(3000);
    screen.connect('connected');
    screen.advance(10000);
    assert.equal(screen.attempts(), 1);
    screen.cleanup();
  });

  test(`${codec}: an expired session is not retried`, () => {
    const screen = mountWebrtc(codec, { authClose: true });
    screen.connect('connected');
    screen.closeSocket();
    screen.advance(60000);
    assert.equal(screen.attempts(), 1);
    screen.cleanup();
  });

  test(`${codec}: switching modes clears failure and ignores the old connection`, () => {
    for (const timedOut of [false, true]) {
      const screen = mountWebrtc(codec);
      if (timedOut) screen.advance(PREMIER_ECHEC_MS);
      screen.cleanup();
      screen.connect('failed');
      screen.advance(60000);
      assert.equal(screen.failed(), false);
    }
  });
}

function renderNotice({
  failed = false,
  bandwidth = false,
  blocked = false,
  status = types.VideoStatus.Normal
}) {
  const hooks = createHooks(
    new Map([
      [atoms.webrtcConnectionFailedAtom, failed],
      [atoms.videoLectureBloqueeAtom, blocked],
      [atoms.videoBandwidthWarningAtom, bandwidth],
      [atoms.videoStatusAtom, status]
    ])
  );
  let notice;
  let destroyed = false;
  const { Message } = loadModule(
    'src/pages/desktop/message.tsx',
    {
      react: hooks.react,
      jotai: hooks.jotai,
      antd: {
        message: {
          useMessage: () => [
            { open: (value) => (notice = value), destroy: () => (destroyed = true) },
            null
          ]
        }
      },
      'lucide-react': {
        MonitorXIcon: 'MonitorXIcon',
        MonitorPauseIcon: 'MonitorPauseIcon',
        MousePointerClickIcon: 'MousePointerClickIcon',
        VideoOffIcon: 'VideoOffIcon'
      },
      'react-i18next': { useTranslation: () => ({ t: (key) => key }) },
      '@/types': types,
      '@/lib/layers.ts': { LAYER_VIDEO_STATUS_MESSAGE: 100 },
      '@/jotai/screen.ts': atoms
    },
    {
      window: { addEventListener() {}, requestAnimationFrame: () => 1 }
    }
  );
  Message();
  hooks.effects.forEach((effect) => effect());
  return { notice, destroyed, text: notice?.content.props.children.props.children };
}

test('the Direct-mode hint persists even when a bandwidth warning is active', () => {
  const result = renderNotice({ failed: true, bandwidth: true });
  assert.equal(result.text, 'screen.webrtcConnectionFailed');
  assert.equal(result.notice.duration, 0);
  assert.equal(result.destroyed, false);
});

test('connection failure takes precedence over capture status', () => {
  const result = renderNotice({ failed: true, status: types.VideoStatus.NoImage });
  assert.equal(result.text, 'screen.webrtcConnectionFailed');
});

test('successful connections preserve the existing video-status messages', () => {
  assert.equal(renderNotice({}).destroyed, true);
  assert.equal(renderNotice({ status: types.VideoStatus.NoImage }).text, 'screen.noSignal');
  assert.equal(renderNotice({ bandwidth: true }).notice.duration, 2);
});

test('a blocked autoplay asks for a click instead of a black screen', () => {
  const result = renderNotice({ blocked: true, bandwidth: true });
  assert.equal(result.text, 'screen.clickToStartVideo');
  assert.equal(result.notice.duration, 0);
  assert.equal(renderNotice({ blocked: true, failed: true }).text, 'screen.webrtcConnectionFailed');
});
