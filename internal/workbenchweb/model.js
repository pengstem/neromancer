import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';

export function mount(root, notice) {
  const renderer = new THREE.WebGLRenderer({ antialias: true });
  renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
  const scene = new THREE.Scene();
  scene.background = new THREE.Color('#f0ebe4');
  const camera = new THREE.PerspectiveCamera(42, 1, 0.1, 40);
  camera.position.set(3, 2, 4);
  const controls = new OrbitControls(camera, renderer.domElement);
  controls.minDistance = 2;
  controls.maxDistance = 9;
  controls.saveState();
  const geometry = new THREE.TorusKnotGeometry(0.85, 0.27, 96, 16);
  const material = new THREE.MeshStandardMaterial({ color: '#386b68', roughness: 0.4 });
  scene.add(new THREE.Mesh(geometry, material));
  scene.add(new THREE.HemisphereLight(0xffffff, 0x726657, 2));
  const light = new THREE.DirectionalLight(0xffffff, 3);
  light.position.set(3, 5, 4);
  scene.add(light);
  root.innerHTML = '<main class="viewer"><div class="stage"></div><div class="tools"><button type="button">还原视角</button><span>内置样例 · 拖动旋转，双指缩放</span></div></main>';
  const stage = root.querySelector('.stage');
  stage.append(renderer.domElement);
  const draw = () => renderer.render(scene, camera);
  controls.addEventListener('change', draw);
  root.querySelector('button').onclick = () => controls.reset();
  new ResizeObserver(() => {
    const { clientWidth: w, clientHeight: h } = stage;
    if (!w || !h) return;
    camera.aspect = w / h;
    camera.updateProjectionMatrix();
    renderer.setSize(w, h);
    draw();
  }).observe(stage);
  renderer.domElement.addEventListener('webglcontextlost', () => {
    notice.textContent = '3D 预览已中断，请退出工作台后重试。';
  });
}
