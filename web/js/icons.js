// 图标与装饰性 SVG 资源（全部内联，无需外部请求）

const P = {
  home: '<path d="M3 10.8 12 3l9 7.8"/><path d="M5.2 9.5V21h13.6V9.5"/><path d="M9.5 21v-6.2h5V21"/>',
  book: '<path d="M12 6.6C10.2 4.7 6.7 4.4 3.5 5.4v13.2c3.2-1 6.7-.7 8.5 1.2 1.8-1.9 5.3-2.2 8.5-1.2V5.4c-3.2-1-6.7-.7-8.5 1.2Z"/><path d="M12 6.6v13.2"/>',
  bookClosed: '<path d="M6 3.5h11.5A1.5 1.5 0 0 1 19 5v15.5H6A2.5 2.5 0 0 1 3.5 18V6A2.5 2.5 0 0 1 6 3.5Z"/><path d="M6 18.5h13M8.5 8h6"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/>',
  calendar: '<rect x="3" y="5" width="18" height="16" rx="2.5"/><path d="M8 3v4M16 3v4M3 10h18"/><path d="M8 14h.01M12 14h.01M16 14h.01M8 17.5h.01M12 17.5h.01"/>',
  sparkles: '<path d="M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8L12 3Z"/><path d="M19 16l.7 2.3L22 19l-2.3.7L19 22l-.7-2.3L16 19l2.3-.7L19 16Z"/><path d="M5 15l.6 1.6L7 17l-1.4.4L5 19l-.6-1.6L3 17l1.4-.4L5 15Z"/>',
  landmark: '<path d="M3 21h18M5 21V10M9.5 21V10M14.5 21V10M19 21V10M2.5 10 12 3l9.5 7"/>',
  library: '<path d="M4 19.5V5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5Z"/><path d="M4 20.5A2.5 2.5 0 0 1 6.5 18H20v3H6.5A2.5 2.5 0 0 1 4 20.5Z"/>',
  bookmark: '<path d="M6.5 3.5h11a1 1 0 0 1 1 1V21L12 16.8 5.5 21V4.5a1 1 0 0 1 1-1Z"/>',
  note: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5h.01"/>',
  help: '<circle cx="12" cy="12" r="9"/><path d="M9.2 9a2.9 2.9 0 1 1 4.7 2.4c-1 .7-1.9 1.3-1.9 2.6"/><path d="M12 17.5h.01"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2.2M12 19.3v2.2M4.6 4.6l1.6 1.6M17.8 17.8l1.6 1.6M2.5 12h2.2M19.3 12h2.2M4.6 19.4l1.6-1.6M17.8 6.2l1.6-1.6"/>',
  moon: '<path d="M20.5 14.5A8.5 8.5 0 1 1 9.5 3.5a7 7 0 0 0 11 11Z"/>',
  chevronLeft: '<path d="m15 5-7 7 7 7"/>',
  chevronRight: '<path d="m9 5 7 7-7 7"/>',
  chevronDown: '<path d="m5 9 7 7 7-7"/>',
  chevronUp: '<path d="m5 15 7-7 7 7"/>',
  arrowRight: '<path d="M4 12h16M14 6l6 6-6 6"/>',
  arrowLeft: '<path d="M20 12H4M10 6l-6 6 6 6"/>',
  arrowUpRight: '<path d="M7 17 17 7M8 7h9v9"/>',
  copy: '<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
  share: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.6 10.5 6.8-4M8.6 13.5l6.8 4"/>',
  play: '<path d="M8 5.2v13.6a.6.6 0 0 0 .9.5l11-6.8a.6.6 0 0 0 0-1l-11-6.8a.6.6 0 0 0-.9.5Z" fill="currentColor" stroke="none"/>',
  pause: '<rect x="7" y="5" width="3.5" height="14" rx="1" fill="currentColor" stroke="none"/><rect x="13.5" y="5" width="3.5" height="14" rx="1" fill="currentColor" stroke="none"/>',
  volume: '<path d="M4 9.5v5h4l5 4.5v-14l-5 4.5H4Z"/><path d="M16.5 9a4.5 4.5 0 0 1 0 6M19 6.5a8 8 0 0 1 0 11"/>',
  type: '<path d="M4 7V5h16v2M12 5v14M8.5 19h7"/>',
  sliders: '<path d="M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0"/><circle cx="16" cy="6" r="2"/><circle cx="10" cy="12" r="2"/><circle cx="18" cy="18" r="2"/>',
  columns: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16M15 4v16"/>',
  panelLeft: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/>',
  panelRight: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16"/>',
  x: '<path d="M6 6l12 12M18 6 6 18"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  minus: '<path d="M5 12h14"/>',
  check: '<path d="m4.5 12.5 5 5 10-11"/>',
  trash: '<path d="M4 7h16M9.5 7V4.5h5V7M6.5 7l1 13h9l1-13M10 11v5.5M14 11v5.5"/>',
  download: '<path d="M12 3v12M7.5 10.5 12 15l4.5-4.5M4 20h16"/>',
  external: '<path d="M14 4h6v6M20 4l-9 9M18 13v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h6"/>',
  shuffle: '<path d="M16 3h5v5M4 20 21 3M21 16v5h-5M15 15l6 6M4 4l5 5"/>',
  mapPin: '<path d="M12 21s7-5.5 7-11a7 7 0 1 0-14 0c0 5.5 7 11 7 11Z"/><circle cx="12" cy="10" r="2.5"/>',
  users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20a6.5 6.5 0 0 1 13 0"/><path d="M16 4.6a3.5 3.5 0 0 1 0 6.8M17.5 14.2a6.5 6.5 0 0 1 4 5.8"/>',
  heart: '<path d="M12 20.5S3.5 15.4 3.5 9.3A4.8 4.8 0 0 1 12 6.3a4.8 4.8 0 0 1 8.5 3c0 6.1-8.5 11.2-8.5 11.2Z"/>',
  shield: '<path d="M12 3 4.5 6v6c0 4.5 3.2 7.8 7.5 9 4.3-1.2 7.5-4.5 7.5-9V6L12 3Z"/><path d="m8.8 12 2.2 2.2 4.3-4.4"/>',
  dove: '<path d="M21 5.5c-2.4.2-4.3 1.2-5.8 3.1-1.2-1.7-2.9-2.8-5.2-3.2.4 2 1.1 3.7 2.1 5-2.7-.3-5-.2-7.1.4 2.9 1.1 5 2.8 6.4 5 1.4 2.2 3.5 3.4 6.3 3.6-1.2-1-2-2.2-2.4-3.7 2.4-.3 4.2-1.8 5.4-4.4-1.6.6-2.9.7-4 .3 1.2-1.9 2.6-3.9 4.3-6.1Z"/><path d="M10.5 10.5c1 1.4 2.3 2.3 4 2.8"/>',
  flame: '<path d="M12 22c4 0 6.5-2.7 6.5-6.2 0-2.8-1.7-4.6-3.3-6.1-.5 1.4-1.2 2.4-2 3.1.2-3.3-1.2-6.4-4.2-9.8.2 3.7-1.3 5.9-2.7 8.1C5.2 12.9 5 14.4 5 15.8 5 19.3 7.8 22 12 22Z"/><path d="M12 22c-1.8 0-3-1.3-3-3 0-1.7 1.3-2.8 2.4-4.2.9 1.2 1.9 1.9 2.7 2.8.6.7.9 1.4.9 2.1 0 1.4-1.3 2.3-3 2.3Z"/>',
  lamp: '<path d="M4 13.5h11l3.5-3.5 1.5 1.5-2 2c-.8 3.3-3.3 5.5-7.5 5.5-4 0-6.5-2.2-6.5-5.5Z"/><path d="M9 19v2M15 19v2M10 9.5c0-2 1.4-3.3 1.4-5.5 2.3 1.6 3.3 3.4 2.6 5.5"/>',
  cross: '<path d="M12 3v18M7 8h10"/>',
  anchor: '<circle cx="12" cy="5" r="2.2"/><path d="M12 7.2V21M5 13.5c.8 4 3.6 6.5 7 7 3.4-.5 6.2-3 7-7M3 12h4M17 12h4"/>',
  star: '<path d="m12 3 2.7 5.6 6.1.9-4.4 4.3 1 6.1-5.4-2.9-5.4 2.9 1-6.1L3.2 9.5l6.1-.9L12 3Z"/>',
  starFill: '<path d="m12 3 2.7 5.6 6.1.9-4.4 4.3 1 6.1-5.4-2.9-5.4 2.9 1-6.1L3.2 9.5l6.1-.9L12 3Z" fill="currentColor" stroke="none"/>',
  quote: '<path d="M9.5 6C6.5 7.4 4.8 9.8 4.8 13.2V18h5.5v-5.2H7.4c.1-1.8 1-3 2.9-4.1L9.5 6ZM19 6c-3 1.4-4.7 3.8-4.7 7.2V18h5.5v-5.2h-2.9c.1-1.8 1-3 2.9-4.1L19 6Z" fill="currentColor" stroke="none"/>',
  filter: '<path d="M4 5h16l-6 7.3V19l-4 1.5v-8.2L4 5Z"/>',
  list: '<path d="M8 6h13M8 12h13M8 18h13M3.5 6h.01M3.5 12h.01M3.5 18h.01"/>',
  grid: '<rect x="3" y="3" width="7.5" height="7.5" rx="1.5"/><rect x="13.5" y="3" width="7.5" height="7.5" rx="1.5"/><rect x="3" y="13.5" width="7.5" height="7.5" rx="1.5"/><rect x="13.5" y="13.5" width="7.5" height="7.5" rx="1.5"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.5 2"/>',
  eye: '<path d="M2.5 12S6 5.8 12 5.8 21.5 12 21.5 12 18 18.2 12 18.2 2.5 12 2.5 12Z"/><circle cx="12" cy="12" r="3"/>',
  expand: '<path d="M8 3H3v5M16 3h5v5M8 21H3v-5M16 21h5v-5"/>',
  shrink: '<path d="M3 8h5V3M21 8h-5V3M3 16h5v5M21 16h-5v5"/>',
  keyboard: '<rect x="2.5" y="6" width="19" height="12" rx="2"/><path d="M6 10h.01M9.5 10h.01M13 10h.01M16.5 10h.01M6.5 14h11"/>',
  database: '<ellipse cx="12" cy="5.5" rx="8" ry="3"/><path d="M4 5.5v13c0 1.7 3.6 3 8 3s8-1.3 8-3v-13M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>',
  hardDrive: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M3 14h18"/><path d="M7 17.5h.01M10.5 17.5h.01"/>',
  feather: '<path d="M20 4c-5 0-9.5 2.4-13 7-1.5 2-2.2 4.4-2 7.3 2.9.2 5.3-.5 7.3-2 4.6-3.5 7-8 7.7-12.3Z"/><path d="M5 20 16 9M9.5 15.5H14M12 12.5h3.5"/>',
  scroll: '<path d="M6 4h12a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Z"/><path d="M8 8h8M8 12h8M8 16h5"/>',
  sprout: '<path d="M12 21v-8M12 13c0-3.5-2.5-6-6.5-6 0 3.5 2.5 6 6.5 6ZM12 10c0-3 2-5 5.5-5 0 3-2 5-5.5 5Z"/>',
  tree: '<path d="M12 22v-6M8 16h8M12 3 5.5 12h3L5 16h14l-3.5-4h3L12 3Z"/>',
  refresh: '<path d="M20 11a8 8 0 0 0-14.3-4.5L4 8M4 4v4h4M4 13a8 8 0 0 0 14.3 4.5L20 16M20 20v-4h-4"/>',
  checkCircle: '<circle cx="12" cy="12" r="9"/><path d="m8 12.3 2.7 2.7 5.3-5.5"/>',
  alert: '<path d="M12 3 2.5 20h19L12 3Z"/><path d="M12 9.5v4.5M12 17h.01"/>',
  compass: '<circle cx="12" cy="12" r="9"/><path d="m15.5 8.5-2 5-5 2 2-5 5-2Z"/>',
  crown: '<path d="M3 8l4.5 4L12 5l4.5 7L21 8l-2 11H5L3 8Z"/>',
  drop: '<path d="M12 3s6.5 6.5 6.5 11.2A6.5 6.5 0 0 1 5.5 14.2C5.5 9.5 12 3 12 3Z"/>',
  image: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><circle cx="8.5" cy="9.5" r="1.8"/><path d="m4 17 5-5 4 4 2.5-2.5L20 17"/>',
  send: '<path d="M21 3 3 10.5l7 2.8 2.8 7L21 3Z"/><path d="m10 13.3 4.8-4.8"/>',
  dot: '<circle cx="12" cy="12" r="5" fill="currentColor" stroke="none"/>',
  menu: '<path d="M4 6h16M4 12h16M4 18h16"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
  seed: '<path d="M12 21c0-6 3-11 8-14-1 7-3.5 11-8 14ZM12 21C12 15 9 10 4 7c1 7 3.5 11 8 14ZM12 21v-5"/>',
  wind: '<path d="M3 8h11a3 3 0 1 0-3-3M3 12h16a3 3 0 1 1-3 3M3 16h7a2.5 2.5 0 1 1-2.5 2.5"/>',
  lightbulb: '<path d="M9 18h6M10 21h4M12 3a6.5 6.5 0 0 0-4 11.6c.7.6 1 1.4 1 2.4h6c0-1 .3-1.8 1-2.4A6.5 6.5 0 0 0 12 3Z"/>',
  route: '<circle cx="6" cy="19" r="2.5"/><circle cx="18" cy="5" r="2.5"/><path d="M8.5 19H15a3 3 0 0 0 0-6H9a3 3 0 0 1 0-6h6.5"/>',
  layers: '<path d="m12 3 9 5-9 5-9-5 9-5Z"/><path d="m3 13 9 5 9-5M3 17.5l9 5 9-5"/>',
  textQuote: '<path d="M4 6h10M4 11h16M4 16h12M4 21h7"/>',
  circle: '<circle cx="12" cy="12" r="8"/>',
};

export function icon(name, size = 20, cls = '') {
  const p = P[name] || P.circle;
  return `<svg class="icon ${cls}" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">${p}</svg>`;
}

export function hasIcon(name) { return Boolean(P[name]); }

/** 品牌徽记：夜蓝印章上的新月抱星与灯盏 */
export function brandMark(size = 40, cls = '') {
  return `<svg class="brand-mark ${cls}" width="${size}" height="${size}" viewBox="0 0 64 64" aria-hidden="true" focusable="false">
    <rect x="2" y="2" width="60" height="60" rx="17" fill="#13203a"/>
    <rect x="2" y="2" width="60" height="60" rx="17" fill="none" stroke="#d8b36a" stroke-width="1.6" stroke-opacity=".85"/>
    <rect x="6.5" y="6.5" width="51" height="51" rx="13" fill="none" stroke="#f0d59c" stroke-width=".8" stroke-opacity=".3"/>
    <g stroke="#e6c481" stroke-width="1.25" stroke-linecap="round" opacity=".75">
      <path d="M32 12.5V8"/><path d="M24 15l-2.6-3.6"/><path d="M40 15l2.6-3.6"/><path d="M18.5 22 14 19.5"/><path d="M45.5 22 50 19.5"/>
    </g>
    <path d="M38.5 18.5a13.5 13.5 0 1 0 0 17.6 10.8 10.8 0 1 1 0-17.6Z" fill="#e8c17a"/>
    <path d="m46.5 27.5 1.7 3.4 3.8.5-2.8 2.7.7 3.8-3.4-1.8-3.4 1.8.7-3.8-2.8-2.7 3.8-.5 1.7-3.4Z" fill="#f0d59c"/>
    <path d="M20 44h24" stroke="#c7a05a" stroke-width="1.6" stroke-linecap="round"/>
    <path d="M24.5 41.5h15" stroke="#c9a25c" stroke-width="1.1" stroke-linecap="round" opacity=".8"/>
    <path d="M26 38.5h12" stroke="#c9a25c" stroke-width="1" stroke-linecap="round" opacity=".6"/>
    <path d="M32 41.5v8" stroke="#c7a05a" stroke-width="1.4" stroke-linecap="round"/>
    <path d="M28 49.5h8l-1.6 4h-4.8l-1.6-4Z" fill="#e8c17a" opacity=".9"/>
  </svg>`;
}

/** 装饰分隔线：细线、菱形与橄榄叶 */
export function ornament(cls = '') {
  return `<svg class="ornament ${cls}" viewBox="0 0 260 18" fill="none" aria-hidden="true" focusable="false">
    <path d="M12 9h80M168 9h80" stroke="currentColor" stroke-width="1" stroke-linecap="round" opacity=".45"/>
    <path d="M4 9 5.6 5.4 9.2 6.8 8.4 3.2 12 2 9.6 -0.6 12 -3.4 8.2 -4.2 9 -7.6 5.4 -6.4 4 -9.8 2.6 -6.4 -1 -7.6 -0.2 -4.2 -4 -3.4 -1.6 -0.6 -4 2 -0.2 3.2 -1 6.8 2.6 5.4Z" transform="translate(0 9) scale(.55)" fill="currentColor" opacity=".6"/>
    <path d="M256 9 257.6 5.4 261.2 6.8 260.4 3.2 264 2 261.6 -0.6 264 -3.4 260.2 -4.2 261 -7.6 257.4 -6.4 256 -9.8 254.6 -6.4 251 -7.6 251.8 -4.2 248 -3.4 250.4 -0.6 248 2 251.8 3.2 250.8 6.8 254.4 5.4Z" transform="translate(0 9) scale(.55)" fill="currentColor" opacity=".6"/>
    <path d="M130 1.5 137.5 9 130 16.5 122.5 9 130 1.5Z" stroke="currentColor" stroke-width="1.2"/>
    <path d="M130 5.2 133.2 9 130 12.8 126.8 9 130 5.2Z" fill="currentColor" opacity=".8"/>
    <path d="M114 9c-5-.2-9-1.6-12-4 3.8-.2 7.2.8 10 3M116 11c-4 1.8-8.2 2.2-12.6 1.2 3-2.2 6.4-2.8 10.2-2" stroke="currentColor" stroke-width="1.1" stroke-linecap="round" opacity=".7"/>
    <path d="M146 9c5-.2 9-1.6 12-4-3.8-.2-7.2.8-10 3M144 11c4 1.8 8.2 2.2 12.6 1.2-3-2.2-6.4-2.8-10.2-2" stroke="currentColor" stroke-width="1.1" stroke-linecap="round" opacity=".7"/>
  </svg>`;
}

/** 首页主视觉：伊斯兰八角星纹样、拱门、新月与灯盏 */
export function heroArt() {
  // 八角星几何纹（两重正方形旋转叠成）
  const star = (() => {
    let g = '';
    for (let i = 0; i < 2; i++) {
      const rot = i * 45;
      g += `<rect x="-46" y="-46" width="92" height="92" transform="rotate(${rot})" fill="${['#e4bd75', '#2c6a76'][i]}" fill-opacity=".88"/>`;
    }
    g += `<rect x="-30" y="-30" width="60" height="60" transform="rotate(22.5)" fill="#a5543b" fill-opacity=".85"/>`;
    for (let i = 0; i < 8; i++) {
      const a = i * 45 * Math.PI / 180;
      const x = 280 + Math.cos(a) * 66, y = 286 + Math.sin(a) * 66;
      g += `<circle cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" r="9.5" fill="#e9cb88"/>`;
    }
    return g;
  })();
  const rays = Array.from({ length: 16 }).map((_, i) => {
    const a = (i * 180 / 16 - 90) * Math.PI / 180;
    const x1 = 280 + Math.cos(a) * 108, y1 = 286 + Math.sin(a) * 108;
    const x2 = 280 + Math.cos(a) * 300, y2 = 286 + Math.sin(a) * 300;
    return `<path d="M${x1.toFixed(1)} ${y1.toFixed(1)}L${x2.toFixed(1)} ${y2.toFixed(1)}"/>`;
  }).join('');
  const tiles = Array.from({ length: 10 }).map((_, i) => {
    const x = 60 + (i % 5) * 110, y = i < 5 ? 60 : 108;
    return `<rect x="${x}" y="${y}" width="34" height="34" rx="4" transform="rotate(45 ${x + 17} ${y + 17})" fill="${['#d9a44e', '#2c6a76', '#a5543b', '#e4bd75', '#7b3f45'][i % 5]}" opacity=".8"/>`;
  }).join('');
  return `<svg class="hero-art-svg" viewBox="0 0 560 660" fill="none" aria-hidden="true" focusable="false">
    <defs>
      <radialGradient id="qHalo" cx="50%" cy="42%" r="55%">
        <stop offset="0%" stop-color="#f7e3ae" stop-opacity=".55"/>
        <stop offset="55%" stop-color="#caa45e" stop-opacity=".18"/>
        <stop offset="100%" stop-color="#caa45e" stop-opacity="0"/>
      </radialGradient>
      <linearGradient id="qArch" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#13203a"/><stop offset="100%" stop-color="#1d2f4e"/>
      </linearGradient>
      <linearGradient id="qGlass" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stop-color="#f7e3ae"/><stop offset="100%" stop-color="#c98d3f"/>
      </linearGradient>
      <filter id="qBlur" x="-60%" y="-60%" width="220%" height="220%"><feGaussianBlur stdDeviation="26"/></filter>
    </defs>
    <ellipse cx="280" cy="300" rx="250" ry="230" fill="url(#qHalo)"/>
    <!-- 星空 -->
    ${Array.from({ length: 26 }).map((_, i) => `<circle cx="${(i * 97 + 31) % 520 + 20}" cy="${(i * 61 + 23) % 300 + 30}" r="${1 + (i % 3) * 0.6}" fill="#e9cb88" opacity="${0.25 + (i % 5) * 0.1}"/>`).join('')}
    <!-- 拱门 -->
    <path d="M280 30C392 92 460 188 460 300V616H100V300C100 188 168 92 280 30Z" fill="url(#qArch)" fill-opacity=".92"/>
    <path d="M280 30C392 92 460 188 460 300V616H100V300C100 188 168 92 280 30Z" stroke="#e0bd7a" stroke-width="3.4"/>
    <path d="M280 42C384 100 448 192 448 300V604H112V300C112 192 176 100 280 42Z" stroke="#e0bd7a" stroke-opacity=".3" stroke-width="1.2"/>
    <g stroke="#e0bd7a" stroke-opacity=".16" stroke-width="1">${rays}</g>
    <!-- 八角星主视觉 -->
    <g transform="translate(280 286)" filter="url(#qBlur)" opacity=".5"><rect x="-52" y="-52" width="104" height="104" fill="#e8c17a"/></g>
    <g transform="translate(280 286)">${star}</g>
    <circle cx="280" cy="286" r="18" fill="#f5ecd9"/>
    <path d="M291 276a14 14 0 1 0 0 18.2 11.4 11.4 0 1 1 0-18.2Z" fill="#13203a" transform="translate(-11 -8) scale(.9)"/>
    <path d="m300 268 1.6 3.2 3.5.5-2.6 2.5.6 3.5-3.1-1.7-3.1 1.7.6-3.5-2.6-2.5 3.5-.5 1.6-3.2Z" fill="#13203a" opacity=".85"/>
    <!-- 悬挂灯盏 -->
    <g transform="translate(430 150)">
      <path d="M0 0v34" stroke="#c7a05a" stroke-width="1.6"/>
      <path d="M-8 34h16l4 10c3 8 3 20-4 27-3 3-4 6-4 10h-8c0-4-1-7-4-10-7-7-7-19-4-27l4-10Z" fill="url(#qGlass)" stroke="#a97c3d" stroke-width="1.5"/>
      <ellipse cx="0" cy="52" rx="5" ry="7" fill="#fff3d6" opacity=".85" filter="url(#qBlur)"/>
      <path d="M-6 58h12" stroke="#13203a" stroke-width="1.2" opacity=".55"/>
    </g>
    <g transform="translate(128 168)">
      <path d="M0 0v26" stroke="#c7a05a" stroke-width="1.4"/>
      <path d="M-6 26h12l3 8c2.5 6.5 2.5 16-3 22-2.5 2.5-3.5 5-3.5 8h-5c0-3-1-5.5-3.5-8-5.5-6-5.5-15.5-3-22l3-8Z" fill="url(#qGlass)" stroke="#a97c3d" stroke-width="1.3"/>
    </g>
    <!-- 顶部菱形饰带 -->
    <g>${tiles}</g>
    <!-- 拱门基座 -->
    <path d="M100 616h360" stroke="#d8b36a" stroke-width="3" stroke-linecap="round"/>
    <path d="M84 630h392" stroke="#d8b36a" stroke-opacity=".6" stroke-width="2" stroke-linecap="round"/>
    <path d="M280 14l5 7-5 7-5-7 5-7Z" fill="#d8b36a"/>
  </svg>`;
}

/** 侧栏及页面底部的橄榄枝线稿 */
export function oliveBranch(cls = '') {
  return `<svg class="olive-branch ${cls}" viewBox="0 0 180 90" fill="none" aria-hidden="true" focusable="false">
    <path d="M8 82C48 74 96 52 166 12" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
    <path d="M40 72c-4-13 2-24 15-29 3 13-4 24-15 29ZM62 62c-2-14 6-24 20-27 1 14-7 24-20 27ZM86 50c-1-14 8-23 22-25 0 14-9 23-22 25ZM110 38c0-13 9-21 22-22-1 13-10 21-22 22Z" fill="currentColor" fill-opacity=".14"/>
    <path d="M42 74c1-15 8-25 19-30M64 64c3-15 11-24 23-28M88 52c3-14 12-22 25-25M112 40c4-13 13-20 25-22" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/>
    <path d="M55 66c8 1 15 6 18 14-9 0-15-5-18-14ZM79 55c8 1 15 6 18 14-9 0-16-5-18-14ZM103 43c8 1 15 6 18 14-9 0-16-5-18-14Z" fill="currentColor" fill-opacity=".1"/>
    <path d="M57 68c6 3 13 8 18 14M81 57c6 3 13 8 17 13M105 45c6 3 12 8 16 13" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/>
    <circle cx="50" cy="77" r="3" fill="currentColor" opacity=".55"/><circle cx="74" cy="66" r="3" fill="currentColor" opacity=".5"/><circle cx="98" cy="54" r="3" fill="currentColor" opacity=".45"/><circle cx="121" cy="41" r="2.6" fill="currentColor" opacity=".4"/>
  </svg>`;
}

/** 主题图标映射 */
export const TOPIC_ICONS = {
  comfort: 'heart', strength: 'shield', peace: 'dove', hope: 'anchor', faith: 'mustard',
  love: 'flame', wisdom: 'lamp', gratitude: 'sun', repentance: 'drop', prayer: 'hands',
  christmas: 'star', resurrection: 'sunrise', work: 'compass', family: 'home', grace: 'drop',
};

export function topicIcon(key) {
  const map = {
    comfort: 'heart', strength: 'shield', peace: 'dove', hope: 'anchor', faith: 'sprout',
    love: 'flame', wisdom: 'lamp', gratitude: 'sun', repentance: 'drop', prayer: 'feather',
    christmas: 'star', resurrection: 'sunrise', work: 'compass', family: 'home', grace: 'wind',
  };
  return map[key] || 'sparkles';
}
