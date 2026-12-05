const root = document.querySelector('#root');
const notice = document.querySelector('#notice');
window.EXCALIDRAW_ASSET_PATH = new URL('./', document.baseURI).href;
const load = location.hash === '#model' ? import('./model.js') : import('./sketch.js');
load.then(({ mount }) => mount(root, notice)).catch(error => {
  console.error(error);
  notice.textContent = '工作台没能打开，请退出后重试。';
});
