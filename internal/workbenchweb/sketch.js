import React from 'react';
import { createRoot } from 'react-dom/client';
import { Excalidraw } from '@excalidraw/excalidraw';
import '@excalidraw/excalidraw/index.css';

const key = 'neromancer-excalidraw-draft-v1';

export function mount(root, notice) {
  let initialData;
  let saved;
  try {
    saved = localStorage.getItem(key);
    const draft = JSON.parse(saved);
    if (draft) initialData = { ...draft, scrollToContent: true };
  } catch {
    notice.textContent = '没能读到上次的草稿。';
  }
  createRoot(root).render(React.createElement(Excalidraw, {
    langCode: 'zh-CN',
    initialData,
    onChange(elements, appState, files) {
      // Keep one local draft; Excalidraw's file export is the portable copy.
      try {
        const { viewBackgroundColor } = appState;
        const current = JSON.stringify({ elements, appState: { viewBackgroundColor }, files });
        if (current !== saved) {
          localStorage.setItem(key, current);
          saved = current;
        }
        notice.textContent = '';
      } catch {
        notice.textContent = '草稿未保存，请用菜单导出作品。';
      }
    },
  }));
}
