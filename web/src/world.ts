// Places, landscapes and monsters in the four styles.
import { hero, outlined, oval, path, shade, type Style } from './heroes.ts';

type Table<T> = Record<string, T>;
type Paint = Table<string>;
/** Wall, roof, roof shade, wood, light, stone, stone shade, then tree, tree light, ink. */
const PAINT: Record<Style, Paint> = {
  dark: { wall: '#4a4a58', roof: '#5c2d2a', roof2: '#371a1c', wood: '#2a1a14', glow: '#ffc566', stone: '#565b6c', stone2: '#363a49', tree: '#1b2c33', tree2: '#2f4a52', ink: 'none' },
  story: { wall: '#f3e3bb', roof: '#b8584a', roof2: '#8a3a30', wood: '#7a5232', glow: '#f0c25a', stone: '#c9bda2', stone2: '#9d8f76', tree: '#8fa56c', tree2: '#c2cc97', ink: '#3a2417' },
  pixel: { wall: '#efdcb4', roof: '#c8443c', roof2: '#8f2c38', wood: '#7a4a2a', glow: '#ffd95a', stone: '#a8a0b2', stone2: '#6d6680', tree: '#1f6b47', tree2: '#46b062', ink: '#1c1226' },
  cute: { wall: '#fff0d0', roof: '#ff6b5a', roof2: '#d9433f', wood: '#a0643a', glow: '#ffd84d', stone: '#c3c9dc', stone2: '#949cba', tree: '#3fae5c', tree2: '#8be07c', ink: '#3b2145' },
};
const WIDTH: Record<Style, number> = { dark: 0, story: 1.7, pixel: 3, cute: 3 };

const box = (x: number, y: number, w: number, h: number) => `M${x} ${y}h${w}v${h}h${-w}Z`;
/** Buildings and landmarks, standing on 0,0. About 80 wide and 70 high. */
const BUILD: Table<(c: Paint, w: number) => string> = {
  inn: (c, w) => path('M-34 0V-28H30V0Z', c.wall, c.ink, w) + path(box(12, -46, 9, -22), c.stone, c.ink, w) + path('M-42 -26L-26 -56H24L40 -26Z', c.roof, c.ink, w) + path('M10 -55H23L38 -27H18Z', c.roof2) + path(box(-28, -20, 9, 10) + box(-14, -20, 9, 10) + box(16, -20, 9, 10), c.glow, c.ink, w) + path('M0 0V-18Q6 -24 12 -18V0Z', c.wood, c.ink, w) + path('M-34 -22H-46V-18', 'none', c.wood, 3) + oval(-46, -11, 6, 6, c.glow, c.ink, w),
  house: (c, w) => path('M-24 0V-26H24V0Z', c.wall, c.ink, w) + path('M-32 -24L0 -52L32 -24Z', c.roof, c.ink, w) + path('M0 -51L31 -25H8Z', c.roof2) + path(box(-17, -18, 10, 10), c.glow, c.ink, w) + path(box(4, -18, 12, 18), c.wood, c.ink, w),
  road: (c, w) => path('M0 0V-46', 'none', c.ink === 'none' ? c.wood : c.ink, 6 + w) + path('M0 0V-46', 'none', c.wood, 6) + path('M-6 -44H24L32 -36L24 -28H-6Z', c.wall, c.ink, w) + path('M6 -25H-24L-32 -17L-24 -9H6Z', c.roof, c.ink, w),
  cave: (c, w) => path('M-46 2L-36 -30L-14 -44L16 -40L38 -24L46 2Z', c.stone, c.ink, w) + path('M16 -39L37 -23L45 1H26L22 -18Z', c.stone2) + path('M-20 2L-15 -18L2 -26L18 -16L22 2Z', '#1b1516', c.ink, w) + path('M-42 4l6 -10h11l5 10ZM26 5l5 -11h11l4 11Z', c.stone, c.ink, w),
  mill: (c, w) => path('M-24 0L-16 -58H16L24 0Z', c.wall, c.ink, w) + path('M5 -1V-57H15L23 -1Z', shade(c.wall, 0.8)) + path('M-21 -56C-16 -78 16 -78 21 -56Z', c.roof, c.ink, w) + path(box(-5, -40, 9, 10), c.glow, c.ink, w) + path('M-6 0V-16Q0 -22 6 -16V0Z', c.wood, c.ink, w)
    + [20, 110, 200, 290].map(a => `<g transform="translate(0 -60) rotate(${a})">${path('M2 -12H14V-46H2Z', c.ink === 'none' ? '#7b7886' : '#fff6df', c.ink, w)}${path('M0 0V-48', 'none', c.wood, 4)}</g>`).join('') + oval(0, -60, 4.5, 4.5, c.wood, c.ink, w),
  barn: (c, w) => path('M-28 0V-34L0 -58L28 -34V0Z', c.roof, c.ink, w) + path('M0 -57L27 -34V-1H10V-40Z', c.roof2) + path('M-35 -30L0 -62L35 -30L28 -25L0 -51L-28 -25Z', c.wall, c.ink, w) + path(box(-11, -22, 22, 22), c.wood, c.ink, w) + path('M-10 -1L10 -21M-10 -21L10 -1', 'none', c.wall, 2.5) + path(box(-6, -42, 12, 10), c.glow, c.ink, w),
  cellar: (c, w) => path('M-36 2C-34 -44 34 -44 36 2Z', c.stone, c.ink, w) + path('M12 -30C28 -24 35 -12 35 1H20Z', c.stone2) + path('M-17 2V-14Q0 -30 17 -14V2Z', '#1b1516', c.ink, w) + path('M-17 2V-14L-9 -20V2ZM17 2V-14L9 -20V2Z', c.wood) + oval(0, -6, 3, 4, c.glow),
  graves: (c, w) => [[-22, 0, 1], [2, -8, 1.25], [26, 2, 0.95]].map(([x, y, k]) => `<g transform="translate(${x} ${y}) scale(${k})">${path('M-10 0V-20Q0 -32 10 -20V0Z', c.stone, c.ink, w)}${path('M0 -20V-7M-5 -15H5', 'none', c.stone2, 2.6)}</g>`).join('') + path('M-36 4Q0 -4 38 5', 'none', c.tree2, 3),
  chapel: (c, w) => path('M-26 0V-34L0 -56L26 -34V0Z', c.stone, c.ink, w) + path('M0 -55L25 -34V-1H12V-44Z', c.stone2) + path('M0 -56V-74M-7 -68H7', 'none', c.ink === 'none' ? c.glow : c.ink, 4) + path('M-7 0V-16Q0 -25 7 -16V0Z', c.wood, c.ink, w) + oval(0, -36, 6, 6, c.glow, c.ink, w),
  gate: (c, w) => path(box(-30, -44, 14, 44) + box(16, -44, 14, 44), c.stone, c.ink, w) + path('M-34 -42Q0 -76 34 -42L26 -38Q0 -60 -26 -38Z', c.stone2, c.ink, w) + path('M-10 0V-46M0 0V-50M10 0V-46M-15 -22H15', 'none', c.ink === 'none' ? '#1b1516' : c.ink, 3),
  tower: (c, w) => path('M-16 0L-13 -52H13L16 0Z', c.stone, c.ink, w) + path('M4 -1V-51H12L15 -1Z', c.stone2) + path('M-20 -50V-66H-10V-60H-5V-66H5V-60H10V-66H20V-50Z', c.stone, c.ink, w) + path('M-5 -34V-42Q0 -47 5 -42V-34Z', c.glow, c.ink, w) + path('M-6 0V-14Q0 -20 6 -14V0Z', c.wood, c.ink, w),
  harbour: (c, w) => path('M-42 0H20M-36 0V12M-20 0V12M-4 0V12M12 0V12', 'none', c.ink === 'none' ? c.wood : c.ink, 6) + `<g transform="translate(-14 -2) scale(.7)">${BUILD.house(c, w)}</g><g transform="translate(26 4) scale(.62)">${BUILD.ship(c, w)}</g>`,
  ship: (c, w) => path('M-34 -14H34Q28 8 14 8H-14Q-30 6 -34 -14Z', c.wood, c.ink, w) + path('M0 -14V-66', 'none', c.wood, 5) + path('M4 -62Q34 -44 30 -22H4Z', c.wall, c.ink, w) + path('M-4 -54Q-26 -40 -24 -22H-4Z', c.wall, c.ink, w) + path('M0 -66L16 -72L0 -78Z', c.roof, c.ink, w),
  reef: (c, w) => path('M-38 4L-28 -20L-18 -10L-8 -38L6 -14L16 -28L36 4Z', c.stone, c.ink, w) + path('M-8 -37L5 -14L15 -27L34 3H2Z', c.stone2) + path('M-46 6q8 -8 16 0t16 0t16 0t16 0t16 0', 'none', '#e8fbff', 3.5),
  bridge: (c, w) => path('M-42 0V-14Q0 -44 42 -14V0H26Q0 -26 -26 0Z', c.stone, c.ink, w) + path('M-42 -18Q0 -48 42 -18M-30 -20V-32M0 -32V-44M30 -20V-32', 'none', c.ink === 'none' ? c.stone2 : c.ink, 4),
  peak: (c, w) => path('M-44 2L-10 -54L6 -34L16 -46L44 2Z', c.stone, c.ink, w) + path('M-10 -53L5 -34L15 -45L42 1H4Z', c.stone2) + path('M-24 -31L-10 -54L4 -36L-4 -28L-11 -36L-17 -26Z', '#fff', c.ink, w),
};
/** A place is named by the story, so its picture is a guess from words in its id and name. */
const WORDS: [words: RegExp, art: string][] = [
  [/\binn\b|tavern|\bpub\b|alehouse|spoon|penginapan|kedai/, 'inn'], [/\bmill|kincir/, 'mill'], [/loft|barn|farm|stable|lumbung/, 'barn'], [/cellar|stairs|vault|tomb|crypt|deep|dungeon|makam/, 'cellar'], [/grave|barrow|cemetery|kubur/, 'graves'],
  [/chapel|church|temple|shrine|abbey|kuil/, 'chapel'], [/gate|door|gerbang/, 'gate'], [/tower|keep|castle|fort|lighthouse|menara/, 'tower'], [/harbou?r|dock|port\b|pier|pelabuhan/, 'harbour'], [/wreck|ship|boat|kapal/, 'ship'], [/reef|rock|shoal|karang/, 'reef'],
  [/bridge|jembatan/, 'bridge'], [/road|trail|path|cross|pass\b|jalan/, 'road'], [/cave|quarry|mine|tunnel|lair|hall|den\b|gua/, 'cave'], [/peak|mount|summit|ridge|gunung/, 'peak'],
];
export const buildingFor = (id: string, name: string) => { const text = `${id} ${name}`.toLowerCase().replace('thornwick mill', 'mill'); return (WORDS.find(([w]) => w.test(id.toLowerCase())) || WORDS.find(([w]) => w.test(text)))?.[1] || 'house'; };
export const building = (kind: string, style: Style) => BUILD[kind](PAINT[style], WIDTH[style]);

/** The same numbers every time, so a map does not change between visits. */
const dice = (seed: number) => () => { seed = seed + 0x6d2b79f5 | 0; let n = Math.imul(seed ^ seed >>> 15, 1 | seed); n = n + Math.imul(n ^ n >>> 7, 61 | n) ^ n; return ((n ^ n >>> 14) >>> 0) / 2 ** 32; };
const pine = (x: number, y: number, h: number, c: Paint, w: number) => path(`M${x} ${y}v${-h * 0.2}`, 'none', c.ink === 'none' ? '#1c1512' : c.ink, h * 0.09 + w / 2) + [0, 1, 2].map(i => { const b = y - h * 0.12 - i * h * 0.24, r = h * (0.3 - 0.065 * i); return path(`M${x - r} ${b}Q${x} ${b + h * 0.07} ${x + r} ${b}L${x} ${b - h * 0.42}Z`, c.tree, c.ink, w) + path(`M${x - r * 0.8} ${b - 1}H${x - r * 0.1}L${x} ${b - h * 0.36}Z`, c.tree2); }).join('');
const puff = (x: number, y: number, h: number, c: Paint, w: number) => path(`M${x} ${y}v${-h * 0.4}`, 'none', c.ink, h * 0.1 + 1.5) + path(`M${x - h * 0.3} ${y - h * 0.3}C${x - h * 0.5} ${y - h * 0.6} ${x - h * 0.2} ${y - h * 1.05} ${x} ${y - h}C${x + h * 0.25} ${y - h * 1.05} ${x + h * 0.5} ${y - h * 0.6} ${x + h * 0.3} ${y - h * 0.3}C${x + h * 0.1} ${y - h * 0.2} ${x - h * 0.1} ${y - h * 0.2} ${x - h * 0.3} ${y - h * 0.3}Z`, c.tree, c.ink, w) + oval(x - h * 0.1, y - h * 0.72, h * 0.16, h * 0.13, c.tree2);
const tree = (x: number, y: number, h: number, style: Style, c = PAINT[style]) => (style === 'dark' || style === 'pixel' ? pine : puff)(x, y, h, c, WIDTH[style] * (style === 'pixel' ? 0.6 : 1));
const grow = (kind: string, x: number, y: number, h: number, style: Style) => {
  const c = PAINT[style];
  return kind === 'tree' ? tree(x, y, h, style) : kind === 'wave' ? path(`M${x - 9} ${y}q4.500 -6 9 0t9 0`, 'none', style === 'dark' ? '#4d7a94' : '#e8fbff', 2.6)
    : `<g transform="translate(${x} ${y}) scale(${h / 74})">${kind === 'stone' ? path('M-12 0V-26Q0 -40 12 -26V0Z', c.stone, c.ink, WIDTH[style] * 1.6) + path('M0 -26V-9M-6 -19H6', 'none', c.stone2, 3) : BUILD.peak(c, WIDTH[style] * 1.3)}</g>`;
};

export const MAP = { width: 390, height: 488 };
/** Ground, water and what grows there, for each kind of story. */
const LAND: Table<{ ground: Record<Style, string>; grows: string; size: number; gap: number; also?: string }> = {
  forest: { ground: { dark: '#34454f', story: '#efdfb4', pixel: '#58b368', cute: '#8fd66a' }, grows: 'tree', size: 38, gap: 24 },
  crypt: { ground: { dark: '#33303f', story: '#ded3bd', pixel: '#5f5878', cute: '#b9a9dc' }, grows: 'stone', size: 40, gap: 34, also: 'tree' },
  coast: { ground: { dark: '#1d3c4d', story: '#bcd4c4', pixel: '#3f8fd8', cute: '#59c4ee' }, grows: 'wave', size: 20, gap: 32 },
  mountain: { ground: { dark: '#2d3646', story: '#e8dfc8', pixel: '#c4d8e8', cute: '#dff1fb' }, grows: 'peak', size: 42, gap: 42, also: 'tree' },
};
const SAND: Record<Style, string> = { dark: '#4a453d', story: '#efdfb4', pixel: '#e8d48e', cute: '#ffe3a3' };
const land = (theme: string) => LAND[theme] || LAND.forest;
type Point = [x: number, y: number];

/** The ground of an adventure map, with roads, keeping trees off the places and the roads. */
export function terrain(theme: string, style: Style, places: Point[], roads: { from: Point; to: Point; known: boolean }[]) {
  const { width: W, height: H } = MAP, L = land(theme), roll = dice(theme.length * 7 + places.length), gap = L.gap * (L.grows === 'tree' && (style === 'story' || style === 'cute') ? 1.4 : 1), base = L.ground[style], w = WIDTH[style], ink = PAINT[style].ink;
  const curve = ([a, b]: Point, [c, d]: Point): Point => [(a + c) / 2 + (d - b) * 0.14, (b + d) / 2 - (c - a) * 0.12];
  const road = roads.map(r => { const [x, y] = curve(r.from, r.to); return { ...r, d: `M${r.from}Q${x} ${y} ${r.to}`, dots: Array.from({ length: 13 }, (_, i): Point => { const t = i / 12, u = 1 - t; return [u * u * r.from[0] + 2 * u * t * x + t * t * r.to[0], u * u * r.from[1] + 2 * u * t * y + t * t * r.to[1]]; }) }; });
  let art = path(box(0, 0, W, H), base);
  for (let i = 0; i < 9; i++) art += oval(roll() * W, roll() * H, 50 + roll() * 70, 26 + roll() * 30, shade(base, i % 2 ? 1.06 : 0.95));
  if (theme === 'coast') art += path(`M-20 -20H76C110 70 56 130 84 210C104 290 60 340 96 420L84 ${H + 20}H-20Z`, SAND[style], ink, w);
  if (theme === 'forest') art += path(`M${W + 10} 206C330 214 318 262 262 256C214 250 190 286 214 306C250 330 330 290 ${W + 10} 306Z`, { dark: '#1d3346', story: '#bcd4c4', pixel: '#3f8fd8', cute: '#59c4ee' }[style], ink, w);
  for (const r of road) art += theme === 'coast' && style !== 'story' ? `<path d="${r.d}" fill="none" stroke="${r.known ? '#fff3cf' : '#ffffff66'}" stroke-width="4" stroke-dasharray="${r.known ? '10 8' : '4 10'}"/>` : style === 'story' ? path(r.d, 'none', shade(base, 1.08), 12) + `<path d="${r.d}" fill="none" stroke="${r.known ? '#8c2f22' : '#a58c66'}" stroke-width="${r.known ? 4 : 3}" stroke-dasharray="${r.known ? '9 8' : '3 9'}"/>`
    : (w ? path(r.d, 'none', style === 'pixel' ? '#8a6238' : ink, 20) : path(r.d, 'none', '#0f141b', 18)) + path(r.d, 'none', { dark: r.known ? '#8f7a58' : '#3c4048', pixel: r.known ? '#e3c07e' : '#a5946c', cute: r.known ? '#ffe3a3' : '#d8cfa8' }[style], style === 'dark' ? 11 : 14);
  const grown: Point[] = [];
  for (let i = 0; i < 2600; i++) {
    const x = roll() * W, y = 24 + roll() * (H - 24);
    if (places.some(([a, b]) => Math.abs(x - a) < 58 && y > b - 58 && y < b + 66) || road.some(r => r.dots.some(([a, b]) => Math.hypot(x - a, y - 12 - b) < 26)) || grown.some(([a, b]) => Math.hypot(x - a, (y - b) * 1.3) < gap) || (theme === 'coast' && x < 112) || (theme === 'forest' && x > 195 && y > 214 && y < 340)) continue;
    grown.push([x, y]);
  }
  return art + grown.sort((a, b) => a[1] - b[1]).map(([x, y], i) => grow(L.also && i % 4 === 0 ? L.also : L.grows, x, y, L.size * (0.85 + roll() * 0.4), style)).join('');
}

/** A small landscape for an adventure's card, 220 by 100. */
export function vista(theme: string, style: Style) {
  const L = land(theme), roll = dice(theme.length), base = L.ground[style], mark = { crypt: 'chapel', coast: 'ship', mountain: 'tower' }[theme] || 'mill';
  const sky = { dark: '#1d2638', story: '#d5dfc9', pixel: '#6d3f94', cute: '#a9e7f7' }[style];
  return path(box(0, 0, 220, 100), sky) + oval(176, 26, 13, 13, style === 'dark' ? '#e9eefb' : '#ffe08a', PAINT[style].ink, WIDTH[style] * 0.7) + path('M-10 78L40 36L72 60L112 28L150 62L186 44L232 78V104H-10Z', shade(base, style === 'dark' ? 1.4 : 0.8)) + path('M-10 76Q60 56 120 74T232 70V104H-10Z', base, PAINT[style].ink, WIDTH[style] * 0.7)
    + `<g transform="translate(86 86) scale(.78)">${building(mark, style)}</g>` + [14, 38, 132, 156, 180, 206].map(x => grow(L.grows, x, 90 + roll() * 8, L.size * (0.9 + roll() * 0.3), style)).join('');
}

/** The title picture, 1200 by 390. The middle 330 must work alone, because that is what a phone shows. */
export function scene(style: Style) {
  const roll = dice(6), c = PAINT[style], w = WIDTH[style], far = (d: string, fill: string) => path(d, fill, c.ink, w);
  const sky = { dark: ['#141a2a', '#1f2940', '#303d5a', '#4b5470'], story: ['#cfdcc8', '#cfdcc8', '#d8dfc6', '#e4e2c2'], pixel: ['#2b1f56', '#6d3f94', '#e0688a', '#ffb070'], cute: ['#6fd0f2', '#6fd0f2', '#8fdcf5', '#b4e9f8'] }[style];
  const hill = { dark: ['#33405a', '#222b3e', '#10131c'], story: ['#c3ba93', '#a9bb7e', '#8ea467'], pixel: ['#7a3680', '#4a2f70', '#2c2050'], cute: ['#6cc7a0', '#8fd66a', '#6cc44f'] }[style];
  let art = `<defs><linearGradient id="sky-${style}" x1="0" y1="0" x2="0" y2="1">${sky.map((s, i) => (style === 'pixel' ? `<stop offset="${i / 5}" stop-color="${s}"/><stop offset="${(i + 1) / 5}" stop-color="${s}"/>` : `<stop offset="${i / 3.6}" stop-color="${s}"/>`)).join('')}</linearGradient><radialGradient id="lamp"><stop offset="0" stop-color="#ffb04d" stop-opacity=".75"/><stop offset="1" stop-color="#ffb04d" stop-opacity="0"/></radialGradient><radialGradient id="moon"><stop offset=".3" stop-color="#dfe8ff" stop-opacity=".45"/><stop offset="1" stop-color="#dfe8ff" stop-opacity="0"/></radialGradient></defs>` + path(box(0, 0, 1200, 390), `url(#sky-${style})`);
  if (style === 'dark') art += oval(690, 158, 130, 130, 'url(#moon)') + oval(690, 158, 40, 40, '#eef2ff') + oval(702, 148, 10, 8, '#d3dcf2') + oval(678, 170, 7, 6, '#d3dcf2');
  else art += oval(690, 172, 34, 34, { story: '#e9b65a', pixel: '#fff0b0', cute: '#ffd84d' }[style], c.ink, style === 'pixel' ? 0 : w);
  if (style === 'dark' || style === 'pixel') for (let i = 0; i < 90; i++) art += path(box(Math.round(roll() * 400) * 3, Math.round(roll() * 45) * 3, 2.4, 2.4), '#ffffff');
  else for (const [x, y] of [[150, 150], [470, 142], [590, 190], [900, 130], [1090, 180]]) art += far(`M${x - 40} ${y}C${x - 48} ${y - 20} ${x - 22} ${y - 30} ${x - 12} ${y - 20}C${x - 6} ${y - 42} ${x + 26} ${y - 38} ${x + 25} ${y - 17}C${x + 46} ${y - 20} ${x + 48} ${y} ${x + 36} ${y}Z`, style === 'story' ? '#fbf2d8' : '#fff');
  art += far('M-10 300L70 214L150 268L250 180L340 260L420 230L470 194L520 238L590 168L660 244L715 196L805 268L890 190L980 262L1070 206L1210 290V400H-10Z', hill[0]) + far('M-10 310C120 250 250 320 380 304C460 244 520 240 590 282C670 316 740 276 830 292C950 316 1060 250 1210 300V400H-10Z', hill[1]);
  if (style === 'dark') art += oval(492, 228, 62, 56, 'url(#lamp)');
  art += `<g transform="translate(492 274) scale(1.4)">${building('mill', style)}</g>`;
  const trees = style === 'pixel' ? { ...c, tree: '#1c1638', tree2: '#2a2150', ink: 'none' } : style === 'dark' ? { ...c, tree: '#131927', tree2: '#1d2638' } : c;
  for (let x = 6; x < 1200; x += style === 'dark' || style === 'pixel' ? 25 : 46) { const middle = x > 440 && x < 760; if (!middle || style === 'dark') art += tree(x + roll() * 14, 352 + roll() * 14, (middle ? 56 : 92) + roll() * 46, style, trees); }
  art += far('M-10 350C250 326 460 340 600 338C760 334 960 330 1210 352V400H-10Z', hill[2]);
  const party = [{ species: 'dwarf', cls: 'fighter', look: 4 }, { species: 'tiefling', cls: 'wizard', look: 2 }, { species: 'elf', cls: 'ranger', look: 1 }];
  if (style === 'dark') return art + oval(706, 330, 62, 52, 'url(#lamp)') + [[628, 1.1], [655, 0.95], [684, 1.15]].map(([x, k]) => `<g transform="translate(${x} 354) scale(${k})">${path('M-11 0C-10 -24 -7 -32 0 -34C7 -32 10 -24 11 0ZM-7 -36C-7 -50 7 -50 7 -36L4 -31H-4Z', '#07080c')}${path('M11 0C10 -24 7 -32 2 -34', 'none', '#ffae5c', 1.6)}</g>`).join('') + path('M694 330H706V336', 'none', '#07080c', 2) + oval(706, 341, 4, 5, '#ffe0a0');
  return art + party.map((look, i) => { const h = hero(look, style), k = 116 / h.box[2]; return `<g transform="translate(${[532, 650, 590][i]} ${style === 'pixel' ? 262 : 258}) scale(${k})">${h.art}</g>`; }).join('');
}

/** Monsters, on 100 by 92. */
const FOE: Table<string> = {
  undead: '<path d="M22 44q0-26 28-26t28 26q0 12-8 18v12H30V62q-8-6-8-18Z" fill="#efe8d6"/><path d="M50 18q28 0 28 26 0 12-8 18v12H50Z" fill="#cfc5ab"/><circle cx="39" cy="46" r="8" fill="#2a1b20"/><circle cx="61" cy="46" r="8" fill="#2a1b20"/><circle cx="40" cy="46" r="2.500" fill="#7dffb2"/><circle cx="62" cy="46" r="2.500" fill="#7dffb2"/><path d="m50 54-4 8h8ZM38 66v8m8-8v8m8-8v8m8-8v8" stroke="#2a1b20" stroke-width="2"/>',
  goblin: '<path d="M26 46 2 30l18 30Zm48 0 24-16-18 30Z" fill="#7d9b45"/><path d="M22 46q4-26 28-26t28 26q-2 32-28 36-26-4-28-36Z" fill="#92b052"/><path d="M50 20q24 0 28 26-2 32-28 36Z" fill="#7d9b45"/><path d="m30 42 14 6-13 5Zm40 0-14 6 13 5Z" fill="#ffdf57"/><path d="M36 64q14 10 28 0" stroke="#3a2413" stroke-width="3" fill="none"/><path d="m40 66 3-7 3 9Zm14 2 3-9 3 7Z" fill="#fff"/>',
  beast: '<path d="M22 38 18 10l20 16Zm56 0 4-28-20 16Z" fill="#5d5552"/><path d="M20 40q6-18 30-18t30 18l-10 20-12 24H42L30 60Z" fill="#7b716c"/><path d="M50 22q24 0 30 18l-10 20-12 24h-8Z" fill="#625955"/><path d="m32 44 12 5-10 3Zm36 0-12 5 10 3Z" fill="#ffcf4a"/><path d="M42 74h16l-8 9Z" fill="#241a1a"/>',
  spider: '<path d="M34 50 10 26M32 58 6 54m28 14L12 84m54-34 24-24M68 58l26-4M66 68l22 16" stroke="#2c2030" stroke-width="6" fill="none"/><ellipse cx="50" cy="58" rx="22" ry="25" fill="#43304a"/><path d="M50 33q22 0 22 25T50 83Z" fill="#2c2030"/><g fill="#ff5a4d"><circle cx="42" cy="50" r="4.500"/><circle cx="58" cy="50" r="4.500"/><circle cx="37" cy="41" r="2.500"/><circle cx="63" cy="41" r="2.500"/></g><path d="m44 70 3 9m9-9-3 9" stroke="#efe8d6" stroke-width="3"/>',
  person: '<path d="M18 88q-4-74 32-74t32 74Z" fill="#6d2430"/><path d="M50 14q36 0 32 74H50Z" fill="#4c1822"/><path d="M34 48q0-16 16-16t16 16q0 24-16 28-16-4-16-28Z" fill="#d8a479"/><path d="M33 56q17 8 34 0v14q-17 14-34 0Z" fill="#2a1b20"/><circle cx="43" cy="48" r="3" fill="#221"/><circle cx="57" cy="48" r="3" fill="#221"/>',
  armor: '<path d="M22 86V40q0-26 28-26t28 26v46L50 78Z" fill="#aebbc4"/><path d="M50 14q28 0 28 26v46L50 78Z" fill="#81909b"/><path d="M28 46h44v9H28z" fill="#1e1a22"/><circle cx="41" cy="50" r="3" fill="#78e3ff"/><circle cx="59" cy="50" r="3" fill="#78e3ff"/><path d="M50 58v20M40 62v10m20-10v10" stroke="#1e1a22" stroke-width="3"/>',
  ooze: '<path d="M14 40h72v44H14z" fill="#8a5a2f"/><path d="M14 40q4-20 36-20t36 20Z" fill="#a8713d"/><path d="M18 44h64l-6 10-6-10-6 10-6-10-6 10-6-10-6 10-6-10-6 10Z" fill="#fff"/><path d="M34 58q16 6 30 24-22 6-30-24Z" fill="#d1475f"/><circle cx="50" cy="32" r="7" fill="#ffe27a"/><circle cx="50" cy="32" r="3" fill="#221"/>',
  sea: '<path d="M50 6 40 26H18l10 12-12 8 14 8-6 14 16 0 10 20 10-20h16l-6-14 14-8-12-8 10-12H60Z" fill="#1f7f86"/><path d="M26 48q2-24 24-24t24 24q-4 26-24 32-20-6-24-32Z" fill="#46b0a8"/><circle cx="39" cy="46" r="6" fill="#f6ffb0"/><circle cx="61" cy="46" r="6" fill="#f6ffb0"/><path d="M39 41v10m22-10v10" stroke="#113" stroke-width="2.500"/><path d="m36 62 4 6 5-6 5 6 5-6 5 6 4-6" stroke="#fff" stroke-width="3" fill="none"/>',
  dragon: '<path d="M30 34 16 6l26 18Zm40 0L84 6 58 24Z" fill="#54707f"/><path d="M22 40q8-20 28-20t28 20l-8 22q-6 24-20 26-14-2-20-26Z" fill="#dcebf0"/><path d="M50 20q20 0 28 20l-8 22q-6 24-20 26Z" fill="#a7c5d1"/><path d="m30 44 15 6-14 4Zm40 0-15 6 14 4Z" fill="#2aa7d8"/><circle cx="44" cy="72" r="2.500" fill="#234"/><circle cx="56" cy="72" r="2.500" fill="#234"/><path d="M40 80q10 6 20 0" stroke="#345" stroke-width="2.500" fill="none"/>',
};
export const foe = (kind: string, style: Style) => outlined(FOE[kind] || FOE.beast, PAINT[style].ink, { dark: 0, story: 3, pixel: 4, cute: 6 }[style]);
