import React from 'react';
import { createRoot } from 'react-dom/client';
import { Excalidraw, CaptureUpdateAction, convertToExcalidrawElements, getCommonBounds, serializeAsJSON } from '@excalidraw/excalidraw';
import { diagramSkeleton } from './diagram-layout.js';
import '@excalidraw/excalidraw/index.css';
import './review.css';

const key = 'neromancer-excalidraw-draft-v1';

export function mount(root, notice) {
  const review = location.hash === '#review';
  let initialData;
  let saved;
  try {
    saved = localStorage.getItem(key);
    const draft = JSON.parse(saved);
    if (draft) initialData = { ...draft, scrollToContent: true };
  } catch {
    notice.textContent = '没能读到上次的草稿。';
  }
  let api;
  let fitButton;
  let centeredInitial = false;
  let stopCentering = () => {};

  function fitDrawing(elements) {
    if (!elements.length) return;
    const canvasOffsets = review ? { top: 12, bottom: 48, left: 10, right: 10 }
      : root.clientWidth < 580 ? { top: 48, bottom: 48, left: 10, right: 10 } : undefined;
    try {
      api.scrollToContent(elements, { fitToViewport: true, viewportZoomFactor: 0.9, maxZoom: 1, canvasOffsets });
    } catch (error) {
      console.warn('Could not fit the diagram', error);
    }
  }

  function centerAfterResize(added) {
    stopCentering();
    // A native keyboard may still be closing when the diagram arrives. Fit
    // again after the canvas resize, but stop as soon as the user touches it.
    let timer;
    const schedule = () => { clearTimeout(timer); timer = setTimeout(() => fitDrawing(added), 115); };
    const observer = new ResizeObserver(schedule);
    const stop = () => {
      clearTimeout(timer);
      clearTimeout(expiry);
      observer.disconnect();
      root.removeEventListener('pointerdown', stop, true);
      root.removeEventListener('wheel', stop, true);
    };
    // Review panels resize the native WebView. Continue fitting until the
    // viewer deliberately pans or zooms instead of clipping the lower half.
    const expiry = review ? undefined : setTimeout(stop, 1500);
    observer.observe(root);
    root.addEventListener('pointerdown', stop, {capture: true, once: true});
    root.addEventListener('wheel', stop, {capture: true, once: true});
    stopCentering = stop;
    schedule();
  }

  function keepDraft(elements, appState, files) {
    try {
      const { viewBackgroundColor } = appState;
      const current = JSON.stringify({ elements, appState: { viewBackgroundColor }, files });
      if (current !== saved) {
        localStorage.setItem(key, current);
        saved = current;
      }
      notice.textContent = '';
      return true;
    } catch {
      notice.textContent = review ? '草稿未保存，请点「保存」。' : '草稿未保存，请用菜单导出作品。';
      return false;
    }
  }

  window.neroInsertDiagram = ({ id, diagram }) => {
    if (!api || api.getAppState().isLoading) return 'not-ready';
    if (!/^[A-Z2-7]{26}$/.test(id)) return 'invalid';
    try {
      const prefix = `nero_${id}_`;
      const existing = api.getSceneElementsIncludingDeleted();
      // Retrying after a lost acknowledgement must not make a second copy.
      if (existing.some(item => item.id.startsWith(prefix))) {
        return keepDraft(existing, api.getAppState(), api.getFiles()) ? 'ok' : 'unsaved';
      }
      const visible = existing.filter(item => !item.isDeleted);
      const bounds = visible.length ? getCommonBounds(visible) : null;
      const left = bounds ? bounds[2] + 96 : 0;
      const top = bounds ? bounds[1] : 0;
      const added = convertToExcalidrawElements(diagramSkeleton(diagram, prefix, left, top), { regenerateIds: false });
      if (added.length === 0) return 'invalid';
      const next = [...existing, ...added];
      api.updateScene({ elements: next, appState: { selectedElementIds: {} },
        captureUpdate: review ? CaptureUpdateAction.NEVER : CaptureUpdateAction.IMMEDIATELY });
      const status = keepDraft(next, api.getAppState(), api.getFiles()) ? 'ok' : 'unsaved';
      centerAfterResize(added);
      return status;
    } catch (error) {
      console.error('Diagram insertion failed', error);
      return 'invalid';
    }
  };

  if (review) {
    root.classList.add('plane-review');
    const prevent = event => { event.preventDefault(); event.stopPropagation(); };
    for (const event of ['paste', 'drop', 'contextmenu']) root.addEventListener(event, prevent, true);
    const host = document.createElement('div');
    host.className = 'plane-review-editor';
    fitButton = document.createElement('button');
    fitButton.type = 'button';
    fitButton.className = 'plane-review-fit';
    fitButton.textContent = '全图';
    fitButton.setAttribute('aria-label', '查看全图');
    fitButton.hidden = true;
    fitButton.addEventListener('click', () => {
      if (api) centerAfterResize(api.getSceneElements());
    });
    root.append(host, fitButton);
    window.neroReadPlane = forExport => {
      if (!api || api.getAppState().isLoading) return null;
      const elements = api.getSceneElements();
      if (!elements.length) return false;
      return forExport ? serializeAsJSON(elements, api.getAppState(), api.getFiles(), 'local') : true;
    };
    root = host;
  }

  createRoot(root).render(React.createElement(Excalidraw, {
    langCode: 'zh-CN',
    initialData,
    excalidrawAPI(value) { api = value; },
    viewModeEnabled: review ? true : undefined,
    UIOptions: review ? { canvasActions: { export: false, loadScene: false, saveAsImage: false, saveToActiveFile: false } } : undefined,
    validateEmbeddable: review ? () => false : undefined,
    onLinkOpen: review ? (_, event) => event.preventDefault() : undefined,
    onChange: review ? (elements, appState) => {
      const visible = elements.filter(element => !element.isDeleted);
      fitButton.hidden = visible.length === 0;
      if (!centeredInitial && !appState.isLoading) {
        centeredInitial = true;
        if (visible.length) centerAfterResize(visible);
      }
    } : keepDraft,
  }));
}
