const colors = {
  ink: ['#302a24', '#f1ede7'], blue: ['#315a90', '#edf3fc'], teal: ['#266a62', '#e8f4ee'],
  gold: ['#94601c', '#fbf0dd'], rose: ['#a04350', '#fbebee'], slate: ['#565d67', '#edf0f4'],
};
const shapes = { box: 'rectangle', ellipse: 'ellipse', diamond: 'diamond' };

// Only the app's allow-listed shapes become Excalidraw skeletons. Never spread
// the model response into renderer options: no links, embeds, images or files.
export function diagramSkeleton(diagram, prefix, left, top) {
  const minX = Math.min(...diagram.nodes.map(node => node.col));
  const minY = Math.min(...diagram.nodes.map(node => node.row));
  const positions = new Map();
  const items = [{ id: `${prefix}title`, type: 'text', text: diagram.title, x: left, y: top,
    fontSize: 27, fontFamily: 2, strokeColor: '#302a24' }];
  for (const node of diagram.nodes) {
    const [strokeColor, backgroundColor] = colors[node.color];
    const diamond = node.shape === 'diamond';
    const width = diamond ? 220 : 202;
    const height = diamond ? 132 : 92;
    const fontSize = diamond && [...node.label].length > 11 ? 15 : 18;
    const shape = {
      id: `${prefix}node_${node.id}`, type: shapes[node.shape],
      x: left + (node.col - minX) * 274 + (220 - width) / 2,
      y: top + 66 + (node.row - minY) * 188 + (132 - height) / 2,
      width, height, strokeColor, backgroundColor, fillStyle: 'solid', strokeWidth: 2,
      roughness: 1, label: { text: node.label, fontSize, fontFamily: 2 },
    };
    if (node.shape === 'box') shape.roundness = { type: 3 };
    positions.set(node.id, shape);
    items.push(shape);
  }
  for (const [index, edge] of (diagram.edges ?? []).entries()) {
    const from = positions.get(edge.from);
    const to = positions.get(edge.to);
    const [x, y] = edgePoint(from, to);
    const [endX, endY] = edgePoint(to, from);
    const arrow = {
      id: `${prefix}edge_${index}`, type: 'arrow', x, y,
      points: [[0, 0], [endX - x, endY - y]], start: { id: from.id }, end: { id: to.id },
      endArrowhead: 'arrow', strokeWidth: 2, strokeColor: '#565d67', roughness: 1,
    };
    if (edge.label) arrow.label = { text: edge.label, fontSize: 14, fontFamily: 2 };
    items.push(arrow);
  }
  return items;
}

function edgePoint(from, toward) {
  const x = from.x + from.width / 2;
  const y = from.y + from.height / 2;
  const dx = toward.x + toward.width / 2 - x;
  const dy = toward.y + toward.height / 2 - y;
  const rx = Math.abs(dx) / (from.width / 2);
  const ry = Math.abs(dy) / (from.height / 2);
  const boundary = from.type === 'diamond' ? rx + ry : from.type === 'ellipse' ? Math.hypot(rx, ry) : Math.max(rx, ry);
  const distance = 1 / boundary + 8 / Math.hypot(dx, dy);
  return [x + distance * dx, y + distance * dy];
}
