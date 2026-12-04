import { useEffect, useLayoutEffect, useRef } from 'react';
import i18n from 'i18next';
import { useAtomValue, useSetAtom } from 'jotai';

import { getHost, type UsbHost } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { applyFourPointCalibration } from '@/lib/input-profile.ts';
import type { FourPointCalibration } from '@/lib/input-profile.ts';
import {
  INPUT_ROUTER_RELEASE_ABSOLUTE_POINTER,
  INPUT_ROUTER_RELEASE_RELATIVE_POINTER,
  INPUT_ROUTER_RELEASE_STYLUS,
  inputRouter,
  InputSource,
  PointerButtonState
} from '@/lib/input-router.ts';
import {
  createInputViewport,
  createTouchPort,
  mapClientPointToTouchPort,
  mapContentPointToTouchPort,
  mapLocalPointToTouchPort
} from '@/lib/input-viewport.ts';
import type { TouchPort } from '@/lib/input-viewport.ts';
import { activeCalibrationAtom } from '@/jotai/active-input-calibration.ts';
import { calibrationRawPointAtom, inputCalibrationSessionAtom } from '@/jotai/input-profile.ts';
import { mouseModeAtom, scrollDirectionAtom, scrollIntervalAtom } from '@/jotai/mouse.ts';
import { isPreviewModeAtom } from '@/jotai/preview.ts';
import {
  effectiveScreenAreaAtom,
  portalInputActiveAtom,
  portalInputScreenAreaAtom
} from '@/jotai/screen.ts';

import {
  subscribePointerEvents,
  type CapturedInputEvent,
  type CapturedPointerEvent
} from './pointer-events-cap.ts';

enum MouseButton {
  Left = 0,
  Middle = 1,
  Right = 2,
  Back = 3,
  Forward = 4
}

export const Absolute = () => {
  const mouseMode = useAtomValue(mouseModeAtom);
  const scrollDirection = useAtomValue(scrollDirectionAtom);
  const scrollInterval = useAtomValue(scrollIntervalAtom);
  const isPreviewMode = useAtomValue(isPreviewModeAtom);
  const effectiveScreenArea = useAtomValue(effectiveScreenAreaAtom);
  const activeCalibration = useAtomValue(activeCalibrationAtom);
  const calibrationSession = useAtomValue(inputCalibrationSessionAtom);
  const setCalibrationRawPoint = useSetAtom(calibrationRawPointAtom);
  const setPortalInputActive = useSetAtom(portalInputActiveAtom);
  const setPortalInputScreenArea = useSetAtom(portalInputScreenAreaAtom);
  const useStylusReports = mouseMode === 'digitizer-stylus';

  const buttonsRef = useRef(new PointerButtonState());
  const activePointerIdRef = useRef<number | null>(null);
  const mouseModeRef = useRef(mouseMode);
  const sendPointerStateRef = useRef(sendPointerState);
  const outputStylusRef = useRef(useStylusReports);
  const isPreviewModeRef = useRef(isPreviewMode);
  const effectiveScreenAreaRef = useRef(effectiveScreenArea);
  const latestTouchPortRef = useRef<TouchPort | null>(null);
  const frozenTouchPortRef = useRef<TouchPort | null>(null);
  const activeCalibrationRef = useRef<FourPointCalibration | null>(activeCalibration);
  const calibrationSessionRef = useRef(calibrationSession);
  const setCalibrationRawPointRef = useRef(setCalibrationRawPoint);
  const frozenCalibrationRef = useRef<FourPointCalibration | null>(null);
  const scrollDirectionRef = useRef(scrollDirection);
  const scrollIntervalRef = useRef(scrollInterval);
  const lastScrollTimeRef = useRef(0);
  // null until a real pointer event provides a position; force-sent release
  // reports must never fabricate a coordinate (e.g. screen center) that the
  // host never observed.
  const lastPosRef = useRef<{ x: number; y: number } | null>(null);
  const mousePressedButtonsRef = useRef(new Set<number>());
  const relativeProxyButtonsRef = useRef(0);
  const touchStartTimeRef = useRef(0);
  const longPressTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const isLongPressRef = useRef(false);
  const hasMoveRef = useRef(false);
  const isDraggingRef = useRef(false);
  const pressedButtonRef = useRef<MouseButton | null>(null);
  const touchStartPosRef = useRef({ x: 0, y: 0 });
  // Rigel (02/12, double clic depuis le 03/12) : la souris ne pilote qu'après
  // un double clic dans l'image (voir premierClicRef), et
  // jusqu'à ce que le pointeur en sorte. Survoler la page ne fait plus bouger
  // le vrai pointeur. Sans ça, une page ouverte sur l'ordinateur piloté
  // renvoyait chaque mouvement, et le pointeur était repoussé hors de la
  // fenêtre (constaté par Emm le 30/11 puis le 02/12). Si la boucle repart
  // après un clic, le pointeur sort de l'image et le pilotage s'arrête seul.
  const pilotageRef = useRef(false);
  // Boucle (03/12, Emm : « dès que je clique… la souris devient
  // incontrôlable ») : page ouverte sur l'ordinateur piloté, chaque position
  // envoyée déplace le vrai pointeur, qui renvoie une position, etc. Signature
  // mesurable : des sauts de plus de 150 px en moins de 50 ms entre deux
  // mouvements, qu'une main ne fait pas 8 fois en une seconde. Le pilotage est
  // alors relâché. Double Échap le relâche aussi, à tout moment.
  const sautsRef = useRef<number[]>([]);
  const dernierMouvementRef = useRef<{ x: number; y: number; t: number } | null>(null);
  const echapRef = useRef(0);
  // Prise du pilotage par un double clic (03/12, idée d'Emm) : tant que la
  // page ne pilote pas, un clic simple n'est pas envoyé ; deux clics à moins
  // de 400 ms et 12 px l'un de l'autre téléportent le vrai pointeur à cet
  // endroit et ouvrent le pilotage. 400 ms : le délai de double clic par
  // défaut de macOS est de 0,5 s, un double clic franc tient dedans.
  const premierClicRef = useRef<{ x: number; y: number; t: number } | null>(null);
  const clicIgnoreRef = useRef(false);
  // Indice « double-clique pour prendre la main » : minuteur en attente et
  // instant du dernier affichage.
  const indiceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const dernierIndiceRef = useRef(-Infinity);
  // Indice iPhone déjà montré pendant cette page.
  const iphoneVuRef = useRef(false);

  mouseModeRef.current = mouseMode;
  sendPointerStateRef.current = sendPointerState;
  isPreviewModeRef.current = isPreviewMode;
  effectiveScreenAreaRef.current = effectiveScreenArea;
  activeCalibrationRef.current = activeCalibration;
  calibrationSessionRef.current = calibrationSession;
  setCalibrationRawPointRef.current = setCalibrationRawPoint;
  scrollDirectionRef.current = scrollDirection;
  scrollIntervalRef.current = scrollInterval;

  useLayoutEffect(() => {
    const wasStylus = outputStylusRef.current;
    if (wasStylus === useStylusReports) return;

    clearLongPressTimer();
    buttonsRef.current.reset();
    mousePressedButtonsRef.current.clear();
    pressedButtonRef.current = null;
    activePointerIdRef.current = null;
    isLongPressRef.current = false;
    hasMoveRef.current = false;
    isDraggingRef.current = false;
    releaseRelativePointerProxy();
    if (wasStylus && lastPosRef.current) {
      sendPointerStateRef.current(
        wasStylus,
        InputSource.BrowserPointer,
        lastPosRef.current.x,
        lastPosRef.current.y,
        0,
        false,
        true
      );
    }
    frozenTouchPortRef.current = null;
    frozenCalibrationRef.current = null;
    setPortalInputActive(false);
    outputStylusRef.current = useStylusReports;
  }, [setPortalInputActive, useStylusReports]);

  useEffect(() => {
    if (isPreviewMode) return;

    const unsubscribe = subscribePointerEvents(handleInputEvent);
    const lacher = () => {
      pilotageRef.current = false;
    };
    const relacherTout = () => {
      if (!pilotageRef.current) return;
      pilotageRef.current = false;
      releaseAllMouseButtons();
      releaseAbsolutePointer();
      inputRouter.sendPointerRelease(InputSource.BrowserPointer, relinquishPointerRoutes());
    };
    // Deux Échap en moins de 600 ms : le premier part quand même vers
    // l'ordinateur (Échap seul reste utilisable), le second relâche.
    const surTouche = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      const maintenant = performance.now();
      if (maintenant - echapRef.current < 600) {
        echapRef.current = 0;
        relacherTout();
      } else {
        echapRef.current = maintenant;
      }
    };
    window.addEventListener('blur', lacher);
    window.addEventListener('keydown', surTouche, true);
    return () => {
      if (indiceRef.current) clearTimeout(indiceRef.current);
      indiceRef.current = null;
      window.removeEventListener('blur', lacher);
      window.removeEventListener('keydown', surTouche, true);
      unsubscribe();
      releaseAllMouseButtons();
      clearLongPressTimer();
      inputRouter.sendPointerRelease(InputSource.BrowserPointer, relinquishPointerRoutes());
    };

    function handleInputEvent(event: CapturedInputEvent) {
      if (isPreviewModeRef.current) return;
      if (event.type === 'wheel') {
        handleWheel(event);
        return;
      }

      if (event.type === 'pointerleave') {
        // Sortir de l'image ne rend plus la main (03/12) : il fallait
        // redouble-cliquer à chaque passage sur la barre d'outils, et l'iPad
        // ne recevait rien (journal : aucun envoi absolute-pointer).
        if (activePointerIdRef.current === null && event.pointerType !== 'touch') {
          releaseAbsolutePointer();
          inputRouter.sendPointerRelease(event.source, relinquishPointerRoutes());
        }
        return;
      }

      if (event.type === 'pointerdown') {
        // Vidéo en pause (lecture automatique bloquée par le navigateur,
        // mesuré dans Brave le 03/12 : 617 images reçues, lecteur en pause,
        // écran noir) : ce clic lance seulement l'image, sans piloter.
        const video = document.getElementById('screen');
        if (video instanceof HTMLVideoElement && video.paused && video.srcObject) {
          void video.play().catch(() => {});
          return;
        }
        if (event.pointerType === 'touch' && activePointerIdRef.current !== null) return;
        if (event.pointerType !== 'touch' && !pilotageRef.current) {
          const t = performance.now();
          const premier = premierClicRef.current;
          clicIgnoreRef.current = true;
          if (
            premier &&
            t - premier.t < 400 &&
            Math.hypot(event.clientX - premier.x, event.clientY - premier.y) < 12
          ) {
            premierClicRef.current = null;
            if (indiceRef.current) clearTimeout(indiceRef.current);
            indiceRef.current = null;
            pilotageRef.current = true;
            feedback.info(i18n.t('settings.rigelKvm.engaged'), 3);
            indiceIphone();
            freezeScreenArea(event.target);
            updateLastPosition(event);
            const { x, y } = getCoordinate(event);
            handleMouseEvent({ type: 'move', x, y }, event.source);
          } else {
            premierClicRef.current = { x: event.clientX, y: event.clientY, t };
            // Clic seul sans pilotage : rien ne part vers l'ordinateur ; le
            // dire après 450 ms (fenêtre du double clic, 400 ms, plus une
            // marge), au plus une fois toutes les 8 s.
            if (indiceRef.current) clearTimeout(indiceRef.current);
            indiceRef.current = setTimeout(() => {
              indiceRef.current = null;
              if (pilotageRef.current || performance.now() - dernierIndiceRef.current < 8000)
                return;
              dernierIndiceRef.current = performance.now();
              feedback.info(i18n.t('settings.rigelKvm.engageHint'), 4);
            }, 450);
          }
          return;
        }
        activePointerIdRef.current = event.pointerId;
        freezeScreenArea(event.target);
        updateLastPosition(event);
        if (event.pointerType === 'touch') {
          startTouchPointer(event);
        } else if (event.button >= 0) {
          pressMouseButton(event.button, event.source);
        }
        return;
      }

      if (event.type === 'pointermove') {
        if (event.pointerType === 'touch') {
          if (activePointerIdRef.current !== event.pointerId) return;
          moveTouchPointer(event);
          return;
        }
        // Pilotage pas encore pris (double clic) : ni survol ni glisser envoyés.
        if (!pilotageRef.current) return;
        if (detecterBoucle(event.clientX, event.clientY)) {
          relacherTout();
          feedback.warning(i18n.t('settings.rigelKvm.loopWarning'));
          return;
        }
        syncMouseButtonsFromEvent(event.buttons, event.source);
        const { x, y } = getCoordinate(event);
        handleMouseEvent({ type: 'move', x, y }, event.source);
        return;
      }

      // Relâchement d'un clic qui n'a pas été envoyé (prise du pilotage).
      if (event.pointerType !== 'touch' && clicIgnoreRef.current) {
        clicIgnoreRef.current = false;
        return;
      }
      if (event.pointerType === 'touch' && activePointerIdRef.current !== event.pointerId) return;
      updateLastPosition(event);
      if (event.pointerType === 'touch') {
        if (event.type === 'pointercancel') cancelTouchPointer();
        else finishTouchPointer(event.source);
      } else if (event.button >= 0) {
        releaseMouseButton(event.button, event.source);
      } else {
        releaseAllMouseButtons();
      }
      activePointerIdRef.current = null;
      releaseFrozenScreenAreaIfIdle();
    }
  }, [isPreviewMode, setPortalInputActive, setPortalInputScreenArea]);

  // iPhone branché (04/12) : le journal d'Emm montre 75 à 173 positions
  // envoyées toutes les 2 s à son iPhone sans effet. iOS sur iPhone n'affiche
  // un pointeur de souris qu'avec AssistiveTouch (l'iPad le gère sans) : on
  // le dit une fois, à la prise du pilotage.
  function indiceIphone() {
    if (iphoneVuRef.current) return;
    getHost()
      .then((rsp) => {
        if (rsp.code !== 0 || (rsp.data as UsbHost)?.system !== 'iOS') return;
        iphoneVuRef.current = true;
        feedback.info(i18n.t('settings.rigelKvm.iphoneHint'), 10);
      })
      .catch(() => {});
  }

  // Vrai si les derniers mouvements ont la signature d'une boucle (voir
  // sautsRef) : 8 sauts de plus de 150 px en moins de 50 ms dans la dernière
  // seconde.
  function detecterBoucle(x: number, y: number) {
    const t = performance.now();
    const avant = dernierMouvementRef.current;
    dernierMouvementRef.current = { x, y, t };
    if (!avant || t - avant.t > 50 || Math.hypot(x - avant.x, y - avant.y) < 150) return false;
    const sauts = sautsRef.current.filter((v) => t - v < 1000);
    sauts.push(t);
    sautsRef.current = sauts;
    if (sauts.length < 8) return false;
    sautsRef.current = [];
    return true;
  }

  function handleMouseEvent(
    event:
      | { type: 'mousedown'; button: number }
      | { type: 'mouseup'; button: number }
      | { type: 'wheel'; deltaY: number }
      | { type: 'move'; x: number; y: number }
      | { type: 'release' },
    source: InputSource = InputSource.BrowserPointer
  ) {
    const stylus = outputStylusRef.current;
    const buttons = buttonsRef.current;
    switch (event.type) {
      case 'mousedown':
        buttons.down(event.button);
        // EXPERIMENT(hybrid click): send button transitions through the relative
        // pointer; some hosts (iPadOS AssistiveTouch, some BIOS) ignore or
        // mishandle buttons carried by the absolute device
        if (!stylus) {
          sendRelativePointerProxy(source, buttons.value);
          return;
        }
        break;
      case 'mouseup':
        buttons.up(event.button);
        if (!stylus) {
          sendRelativePointerProxy(source, buttons.value);
          return;
        }
        break;
      case 'wheel':
        if (!stylus) {
          sendRelativePointerProxy(source, buttons.value, 0, 0, event.deltaY > 0 ? 1 : -1);
        }
        return;
      case 'move': {
        lastPosRef.current = { x: event.x, y: event.y };
        sendPointerState(stylus, source, event.x, event.y);
        return;
      }
      default:
        buttons.reset();
        if (!stylus) {
          releaseRelativePointerProxy(source);
        }
        if (stylus && lastPosRef.current) {
          sendPointerState(
            stylus,
            source,
            lastPosRef.current.x,
            lastPosRef.current.y,
            0,
            false,
            true
          );
        }
        return;
    }

    if (lastPosRef.current) {
      sendPointerState(stylus, source, lastPosRef.current.x, lastPosRef.current.y);
    }
  }

  function sendPointerState(
    stylus: boolean,
    source: InputSource,
    x: number,
    y: number,
    wheel = 0,
    inRange = true,
    force = false
  ) {
    if (isPreviewModeRef.current && !force) return;
    // EXPERIMENT(hybrid click): the absolute report always carries buttons=0;
    // button state lives on the relative pointer (see handleMouseEvent)
    const buttons = stylus ? buttonsRef.current.value : 0;
    const viewport =
      (frozenTouchPortRef.current ?? latestTouchPortRef.current)?.viewport ??
      createInputViewport(effectiveScreenAreaRef.current);
    const point = mapContentPointToTouchPort(viewport, x, y).source;
    const calibration = frozenCalibrationRef.current ?? activeCalibrationRef.current;
    publishCalibrationPoint(point, inRange);
    const calibrated = applyFourPointCalibration(point, calibration);

    if (stylus) {
      const touching = buttons !== 0;
      const barrel = (buttons & 0x02) !== 0;
      const state = inRange ? 0x02 | (touching ? 0x01 : 0) | (barrel ? 0x04 : 0) : 0;
      inputRouter.sendStylus(source, state, calibrated.x, calibrated.y, touching ? 0xff : 0);
    } else {
      inputRouter.sendAbsolutePointer(source, buttons, calibrated.x, calibrated.y, wheel);
    }
  }

  function startTouchPointer(event: CapturedPointerEvent) {
    touchStartTimeRef.current = Date.now();
    isLongPressRef.current = false;
    hasMoveRef.current = false;
    isDraggingRef.current = false;
    pressedButtonRef.current = null;
    touchStartPosRef.current = { x: event.clientX, y: event.clientY };
    clearLongPressTimer();

    const { x, y } = getCoordinate(event);
    handleMouseEvent({ type: 'move', x, y }, event.source);
    handleMouseEvent({ type: 'mousedown', button: MouseButton.Left }, event.source);
    pressedButtonRef.current = MouseButton.Left;
    longPressTimerRef.current = setTimeout(() => {
      longPressTimerRef.current = null;
      handleMouseEvent({ type: 'mouseup', button: MouseButton.Left }, event.source);
      isLongPressRef.current = true;
      pressedButtonRef.current = MouseButton.Right;
      if (navigator.vibrate) navigator.vibrate(50);
      handleMouseEvent({ type: 'mousedown', button: MouseButton.Right }, event.source);
    }, 800);
  }

  function moveTouchPointer(event: CapturedPointerEvent) {
    const deltaX = Math.abs(event.clientX - touchStartPosRef.current.x);
    const deltaY = Math.abs(event.clientY - touchStartPosRef.current.y);
    const distance = Math.hypot(deltaX, deltaY);
    const timeDelta = Date.now() - touchStartTimeRef.current;
    const velocity = timeDelta > 0 ? distance / timeDelta : 0;
    const shouldStartDrag = distance > 10 || (distance > 8 && velocity > 0.3);

    if (shouldStartDrag && !isDraggingRef.current && !isLongPressRef.current) {
      hasMoveRef.current = true;
      clearLongPressTimer();
      if (pressedButtonRef.current === null) {
        isDraggingRef.current = true;
        pressedButtonRef.current = MouseButton.Left;
        handleMouseEvent({ type: 'mousedown', button: MouseButton.Left }, event.source);
      }
    }
    if (distance > 8) hasMoveRef.current = true;
    const { x, y } = getCoordinate(event);
    handleMouseEvent({ type: 'move', x, y }, event.source);
  }

  function finishTouchPointer(source: InputSource) {
    clearLongPressTimer();
    if (pressedButtonRef.current !== null) {
      handleMouseEvent({ type: 'mouseup', button: pressedButtonRef.current }, source);
    }
    resetTouchState();
  }

  function cancelTouchPointer() {
    clearLongPressTimer();
    if (pressedButtonRef.current !== null) {
      handleMouseEvent(
        { type: 'mouseup', button: pressedButtonRef.current },
        InputSource.BrowserTouchscreen
      );
    }
    resetTouchState();
  }

  function resetTouchState() {
    isLongPressRef.current = false;
    hasMoveRef.current = false;
    isDraggingRef.current = false;
    pressedButtonRef.current = null;
    frozenTouchPortRef.current = null;
    frozenCalibrationRef.current = null;
    setPortalInputActive(false);
  }

  function handleWheel(event: Extract<CapturedInputEvent, { type: 'wheel' }>) {
    if (Math.floor(event.deltaY) === 0) return;
    const now = Date.now();
    if (now - lastScrollTimeRef.current < scrollIntervalRef.current) return;
    updateLastPosition(event);
    handleMouseEvent(
      { type: 'wheel', deltaY: event.deltaY * scrollDirectionRef.current },
      event.source
    );
    lastScrollTimeRef.current = now;
  }

  function pressMouseButton(button: number, source: InputSource) {
    mousePressedButtonsRef.current.add(button);
    handleMouseEvent({ type: 'mousedown', button }, source);
  }

  function releaseMouseButton(button: number, source: InputSource) {
    mousePressedButtonsRef.current.delete(button);
    handleMouseEvent({ type: 'mouseup', button }, source);
  }

  function releaseAllMouseButtons() {
    for (const button of mousePressedButtonsRef.current) {
      mousePressedButtonsRef.current.delete(button);
      handleMouseEvent({ type: 'mouseup', button });
    }
    handleMouseEvent({ type: 'release' });
    resetTouchState();
    activePointerIdRef.current = null;
  }

  function getCoordinate(
    event: Pick<CapturedInputEvent, 'clientX' | 'clientY' | 'target'> &
      Partial<Pick<CapturedPointerEvent, 'offsetX' | 'offsetY'>>
  ) {
    const touchPort =
      frozenTouchPortRef.current ??
      createTouchPort(event.target.getBoundingClientRect(), effectiveScreenAreaRef.current);
    latestTouchPortRef.current = touchPort;
    if (
      event.offsetX !== undefined &&
      event.offsetY !== undefined &&
      event.target.clientWidth > 0 &&
      event.target.clientHeight > 0
    ) {
      return mapLocalPointToTouchPort(
        touchPort,
        event.offsetX,
        event.offsetY,
        event.target.clientWidth,
        event.target.clientHeight
      ).content;
    }
    return mapClientPointToTouchPort(touchPort, event.clientX, event.clientY).content;
  }

  function updateLastPosition(
    event: Pick<CapturedInputEvent, 'clientX' | 'clientY' | 'target'> &
      Partial<Pick<CapturedPointerEvent, 'offsetX' | 'offsetY'>>
  ) {
    lastPosRef.current = getCoordinate(event);
  }

  function freezeScreenArea(target: HTMLElement) {
    if (frozenTouchPortRef.current) return;
    const screenArea = effectiveScreenAreaRef.current;
    const frozenScreenArea = {
      ...screenArea,
      contentRect: screenArea.contentRect ? { ...screenArea.contentRect } : null
    };
    frozenTouchPortRef.current = createTouchPort(target.getBoundingClientRect(), frozenScreenArea);
    latestTouchPortRef.current = frozenTouchPortRef.current;
    frozenCalibrationRef.current = activeCalibrationRef.current;
    setPortalInputScreenArea(frozenScreenArea);
    setPortalInputActive(true);
  }

  function releaseFrozenScreenAreaIfIdle() {
    if (mousePressedButtonsRef.current.size === 0 && pressedButtonRef.current === null) {
      frozenTouchPortRef.current = null;
      frozenCalibrationRef.current = null;
      setPortalInputActive(false);
    }
  }

  function syncMouseButtonsFromEvent(buttons: number, source: InputSource) {
    if (buttons === 0) {
      if (mousePressedButtonsRef.current.size > 0) releaseAllMouseButtons();
      return;
    }
    for (const button of mousePressedButtonsRef.current) {
      if (!isMouseButtonPressed(button, buttons)) releaseMouseButton(button, source);
    }
  }

  function isMouseButtonPressed(button: number, buttons: number) {
    const masks = [1, 4, 2, 8, 16];
    return (buttons & (masks[button] ?? 0)) !== 0;
  }

  function clearLongPressTimer() {
    if (!longPressTimerRef.current) return;
    clearTimeout(longPressTimerRef.current);
    longPressTimerRef.current = null;
  }

  function releaseAbsolutePointer() {
    buttonsRef.current.reset();
    releaseRelativePointerProxy();
    if (!outputStylusRef.current || !lastPosRef.current) return;
    sendPointerState(
      outputStylusRef.current,
      InputSource.BrowserPointer,
      lastPosRef.current.x,
      lastPosRef.current.y,
      0,
      false,
      true
    );
  }

  function relinquishPointerRoutes() {
    return (
      INPUT_ROUTER_RELEASE_RELATIVE_POINTER |
      (outputStylusRef.current
        ? INPUT_ROUTER_RELEASE_STYLUS
        : INPUT_ROUTER_RELEASE_ABSOLUTE_POINTER)
    );
  }

  function sendRelativePointerProxy(
    source: InputSource,
    buttons: number,
    deltaX = 0,
    deltaY = 0,
    wheel = 0
  ) {
    relativeProxyButtonsRef.current = buttons;
    return inputRouter.sendRelativePointer(source, buttons, deltaX, deltaY, wheel);
  }

  function releaseRelativePointerProxy(source: InputSource = InputSource.BrowserPointer) {
    if (relativeProxyButtonsRef.current === 0) return;

    relativeProxyButtonsRef.current = 0;
    inputRouter.sendRelativePointer(source, 0);
  }

  function publishCalibrationPoint(point: { x: number; y: number }, inRange: boolean) {
    const session = calibrationSessionRef.current;
    if (!inRange || session?.phase !== 'capture' || session.mode !== mouseModeRef.current) return;
    setCalibrationRawPointRef.current(point);
  }

  return null;
};
