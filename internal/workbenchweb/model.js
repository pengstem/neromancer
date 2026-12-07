import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js';

function makeCube() {
  const group = new THREE.Group();
  const pieces = new THREE.InstancedMesh(
    new RoundedBoxGeometry(0.965, 0.965, 0.965, 2, 0.065),
    new THREE.MeshStandardMaterial({ color: '#25262b', roughness: 0.65 }), 26,
  );
  const tile = new THREE.Shape();
  const a = 0.395;
  const b = a - 0.082;
  tile.moveTo(-b, -a);
  tile.lineTo(b, -a);
  tile.quadraticCurveTo(a, -a, a, -b);
  tile.lineTo(a, b);
  tile.quadraticCurveTo(a, a, b, a);
  tile.lineTo(-b, a);
  tile.quadraticCurveTo(-a, a, -a, b);
  tile.lineTo(-a, -b);
  tile.quadraticCurveTo(-a, -a, -b, -a);
  const stickers = new THREE.InstancedMesh(
    new THREE.ShapeGeometry(tile, 5),
    new THREE.MeshStandardMaterial({ roughness: 0.58 }), 54,
  );
  const faces = [
    [[1, 0, 0], '#2066b1'], [[-1, 0, 0], '#22884f'],
    [[0, 1, 0], '#f3efe4'], [[0, -1, 0], '#ebbc23'],
    [[0, 0, 1], '#ce3f34'], [[0, 0, -1], '#e8772a'],
  ].map(([normal, color]) => [new THREE.Vector3(...normal), new THREE.Color(color)]);
  const origin = new THREE.Vector3();
  const front = new THREE.Vector3(0, 0, 1);
  const instance = new THREE.Object3D();
  let piece = 0, sticker = 0;
  for (let x = -1; x <= 1; x++) {
    for (let y = -1; y <= 1; y++) {
      for (let z = -1; z <= 1; z++) {
        if (x === 0 && y === 0 && z === 0) continue;
        origin.set(x, y, z);
        instance.position.copy(origin);
        instance.quaternion.identity();
        instance.updateMatrix();
        pieces.setMatrixAt(piece++, instance.matrix);
        for (const [normal, color] of faces) {
          if (origin.dot(normal) !== 1) continue;
          instance.position.copy(origin).addScaledVector(normal, 0.484);
          instance.quaternion.setFromUnitVectors(front, normal);
          instance.updateMatrix();
          stickers.setMatrixAt(sticker, instance.matrix);
          stickers.setColorAt(sticker++, color);
        }
      }
    }
  }
  group.add(pieces, stickers);
  return group;
}

export function mount(root, notice) {
  const renderer = new THREE.WebGLRenderer({ antialias: true });
  renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
  const scene = new THREE.Scene();
  scene.background = new THREE.Color('#f5f3ef');
  const camera = new THREE.OrthographicCamera(-2, 2, 2, -2, 0.1, 40);
  camera.position.set(4.5, 3.4, 6.2);
  const controls = new OrbitControls(camera, renderer.domElement);
  controls.minZoom = 0.75;
  controls.maxZoom = 2.4;
  controls.enablePan = false;
  controls.saveState();
  scene.add(makeCube());
  scene.add(new THREE.HemisphereLight(0xffffff, 0xc3bfc2, 2.0));
  const light = new THREE.DirectionalLight(0xfff4e3, 1.85);
  light.position.set(-3, 6, 5);
  scene.add(light);
  root.innerHTML = '<main class="viewer"><div class="stage"></div><div class="tools"><button type="button">还原视角</button><span>三阶魔方 · 拖动旋转，双指缩放</span></div></main>';
  const stage = root.querySelector('.stage');
  stage.append(renderer.domElement);
  const draw = () => renderer.render(scene, camera);
  controls.addEventListener('change', draw);
  root.querySelector('button').onclick = () => controls.reset();
  new ResizeObserver(() => {
    const { clientWidth: w, clientHeight: h } = stage;
    if (!w || !h) return;
    const half = 2.65;
    camera.left = -half * Math.max(1, w / h);
    camera.right = -camera.left;
    camera.top = half * Math.max(1, h / w);
    camera.bottom = -camera.top;
    camera.updateProjectionMatrix();
    renderer.setSize(w, h);
    draw();
  }).observe(stage);
  renderer.domElement.addEventListener('webglcontextlost', () => {
    notice.textContent = '3D 预览已中断，请退出工作台后重试。';
  });
}
