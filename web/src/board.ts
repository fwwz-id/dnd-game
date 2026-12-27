// The ground of a fight, seen from above: 8 by 10 squares drawn from the letters in game/maps.txt.
import { oval, path, shade, type Style } from './heroes.ts';
import { PAINT, SAND, WIDTH, box, tree, type Paint } from './world.ts';

export const COLS = 8, ROWS = 10;
const Q = 44; // one square
export const BOARD = [0, 0, COLS * Q, ROWS * Q];

const FLOOR: Record<string, Record<Style, string>> = {
  wood: { dark: '#46342a', story: '#d9ba8c', pixel: '#b98556', cute: '#f0cc9b' },
  stone: { dark: '#3a3d49', story: '#dccba2', pixel: '#a99a94', cute: '#e9dcc4' },
  earth: { dark: '#3d352f', story: '#d2b88c', pixel: '#a5835f', cute: '#e8cba0' },
  grass: { dark: '#2c3f36', story: '#c9cc94', pixel: '#5dac57', cute: '#a8dd7e' },
  sand: SAND,
};
type Wall = 'brick' | 'planks' | 'rock';
const KIND: Record<string, [floor: string, wall: Wall]> = Object.fromEntries(([
  ['wood', 'planks', 'tavern house shop barn mill wreck harbour'], ['wood', 'brick', 'library hall'], ['stone', 'brick', 'dungeon cellar chapel temple crypt stairs gate tower castle bridge'],
  ['earth', 'rock', 'cave tunnel lair quarry pass'], ['earth', 'planks', 'market'], ['grass', 'brick', 'graveyard village shrine'], ['grass', 'planks', 'shed farm camp road forest swamp'], ['sand', 'rock', 'reef'],
] as [string, Wall, string][]).flatMap(([floor, wall, scenes]) => scenes.split(' ').map(s => [s, [floor, wall]])));
const WATER: Record<Style, [deep: string, shallow: string]> = { dark: ['#16303f', '#28505f'], story: ['#93b8b4', '#bcd4c4'], pixel: ['#2f6fc0', '#5aa6e0'], cute: ['#3fa9e0', '#8adcf6'] };

/** The dark look needs lighter things than a landscape does, or nobody sees what they can hide behind. */
const NIGHT: Paint = { ...PAINT.dark, wall: '#8a8276', wood: '#70503a', stone: '#838aa0', stone2: '#5c6378', tree: '#2f5f50', tree2: '#56947a', roof: '#8a3f38' };

type Draw = (x: number, y: number, c: Paint, w: number, s: Style, n: number) => string;
/** What stands on a square. The long ones get the width of the whole row they fill. */
const THING: Record<string, Draw> = {
  T: (x, y, c, _, s) => oval(x + 22, y + 38, 16, 6, '#0003') + tree(x + 22, y + 42, 56, s, c),
  P: (x, y, c, w) => oval(x + 22, y + 38, 18, 6, '#0004') + path(`M${x + 9} ${y + 38}V${y}H${x + 35}V${y + 38}Z`, c.stone, c.ink, w) + path(`M${x + 24} ${y + 37}V${y + 1}H${x + 34}V${y + 37}Z`, c.stone2) + path(box(x + 5, y - 6, 34, 9) + box(x + 5, y + 34, 34, 7), c.stone, c.ink, w),
  S: (x, y, c, w) => path(box(x + 2, y - 8, 40, 48), c.wood, c.ink, w) + [0, 1, 2].map(i => path(box(x + 6, y - 4 + i * 14, 32, 10), shade(c.wood, 0.55)) + [0, 1, 2, 3].map(j => path(box(x + 8 + j * 7, y - 2 + i * 14 + (i + j) % 2, 5, 8 - (i + j) % 2), [c.roof, c.glow, c.tree2, c.wall][(i + j) % 4])).join('')).join(''),
  X: (x, y, c, w) => path(box(x + 4, y + 8, 36, 32), c.wood, c.ink, w) + path(box(x + 4, y + 8, 36, 9), shade(c.wood, 1.35), c.ink, w) + path(`M${x + 8} ${y + 20}L${x + 36} ${y + 38}M${x + 36} ${y + 20}L${x + 8} ${y + 38}`, 'none', shade(c.wood, 1.5), 3) + path(box(x + 11, y - 9, 22, 18), shade(c.wood, 1.15), c.ink, w),
  C: (x, y, c, w, _, n) => { const r = x + n * Q; return oval(x + n * 22, y + 41, n * 20, 5, '#0003') + path(`M${x + 3} ${y + 14}H${r - 3}L${r - 8} ${y + 34}H${x + 8}Z`, c.wood, c.ink, w) + path(`M${x + 5} ${y + 15}Q${x + 5} ${y - 14} ${x + n * 22} ${y - 14}Q${r - 5} ${y - 14} ${r - 5} ${y + 15}Z`, c.wall, c.ink, w) + Array.from({ length: n }, (_, i) => path(box(x + 14 + i * Q, y - 11, 9, 25), c.roof)).join('') + oval(x + 14, y + 36, 8, 8, c.stone2, c.ink, w) + oval(r - 14, y + 36, 8, 8, c.stone2, c.ink, w); },
  D: (x, y, c, w) => path(box(x, y, Q, Q), '#17101a') + path(box(x, y, Q, 7), c.wood, c.ink, w) + path(`M${x + 8} ${y + 44}L${x + 14} ${y + 26}H${x + 30}L${x + 36} ${y + 44}Z`, '#2e2430'),
  A: (x, y, c, w, _, n) => path(box(x + 5, y + 26, 6, 15) + box(x + n * Q - 11, y + 26, 6, 15), shade(c.wood, 0.7), c.ink, w) + path(box(x + 2, y + 6, n * Q - 4, 24), shade(c.wood, 1.35), c.ink, w) + Array.from({ length: n }, (_, i) => oval(x + 16 + i * Q, y + 17, 7, 5, c.wall, c.ink, w * 0.7) + path(box(x + 29 + i * Q, y + 9, 6, 9), c.glow, c.ink, w * 0.7)).join(''),
  B: (x, y, c, w, _, n) => path(box(x + 5, y + 28, 5, 11) + box(x + n * Q - 10, y + 28, 5, 11), shade(c.wood, 0.7), c.ink, w) + path(box(x + 2, y + 8, n * Q - 4, 9), c.wood, c.ink, w) + path(box(x + 2, y + 19, n * Q - 4, 11), shade(c.wood, 1.35), c.ink, w),
  F: (x, y, c, w, _, n) => path(box(x, y + 13, n * Q, 6) + box(x, y + 26, n * Q, 6), shade(c.wood, 1.3), c.ink, w) + Array.from({ length: n * 2 }, (_, i) => path(box(x + 7 + i * 22, y + 5, 7, 34), c.wood, c.ink, w)).join(''),
  G: (x, y, c, w) => path(`M${x + 9} ${y + 39}V${y + 13}Q${x + 22} ${y - 6} ${x + 35} ${y + 13}V${y + 39}Z`, c.stone, c.ink, w) + path(`M${x + 22} ${y + 12}V${y + 28}M${x + 15} ${y + 18}H${x + 29}`, 'none', c.stone2, 4) + path(`M${x + 4} ${y + 40}q8 -7 12 0q8 -6 12 0q6 -6 12 0`, 'none', c.tree2, 3),
  r: (x, y, c, w) => ([[11, 16, 7], [30, 12, 8], [20, 31, 9], [36, 33, 6]] as const).map(([p, q, n], i) => path(`M${x + p - n} ${y + q + n * .6}l${n * .4} ${-n * 1.1}l${n * .9} ${-n * .2}l${n * .7} ${n * 1.3}Z`, i % 2 ? c.stone2 : c.stone, c.ink, w * 0.8)).join(''),
  b: (x, y, c, w) => path(`M${x + 6} ${y + 36}Q${x} ${y + 22} ${x + 11} ${y + 19}Q${x + 14} ${y + 6} ${x + 25} ${y + 13}Q${x + 40} ${y + 10} ${x + 37} ${y + 24}Q${x + 44} ${y + 34} ${x + 34} ${y + 36}Z`, c.tree, c.ink, w) + oval(x + 17, y + 22, 5, 4, c.tree2) + oval(x + 29, y + 27, 5, 4, c.tree2) + oval(x + 29, y + 18, 3, 3, c.tree2),
  m: (x, y, _c, _w, s) => { const mud = { dark: '#2a211c', story: '#a88657', pixel: '#76502f', cute: '#c49a68' }[s]; return path(`M${x + 2} ${y + 25}Q${x + 4} ${y + 6} ${x + 22} ${y + 7}Q${x + 42} ${y + 6} ${x + 42} ${y + 24}Q${x + 40} ${y + 40} ${x + 21} ${y + 38}Q${x + 4} ${y + 40} ${x + 2} ${y + 25}Z`, mud) + path(`M${x + 10} ${y + 20}q6 -4 12 0M${x + 20} ${y + 30}q6 -4 12 0`, 'none', shade(mud, 1.4), 2.6); },
  h: (x, y, c, w, s) => { const hay = { dark: '#8a7440', story: '#d8b65c', pixel: '#e2b84a', cute: '#ffd873' }[s]; return path(`M${x + 4} ${y + 37}Q${x + 6} ${y + 12} ${x + 22} ${y + 10}Q${x + 39} ${y + 12} ${x + 40} ${y + 37}Z`, hay, c.ink, w) + path(`M${x + 12} ${y + 34}l5 -14M${x + 22} ${y + 34}v-18M${x + 32} ${y + 34}l-5 -14`, 'none', shade(hay, 0.72), 2.6); },
};
const LONG = 'CABF';
export const LETTERS = new Set(['.', '#', 'O', 'w', ...Object.keys(THING)]);

function wall(kind: Wall, x: number, y: number, c: Paint, w: number, open: boolean) {
  if (kind === 'rock') return path(`M${x - 1} ${y + 44}V${y + 13}L${x + 9} ${y - 3}L${x + 32} ${y - 6}L${x + 45} ${y + 10}V${y + 44}Z`, c.stone, c.ink, w) + path(`M${x + 32} ${y - 5}L${x + 44} ${y + 10}V${y + 43}H${x + 26}L${x + 22} ${y + 14}Z`, c.stone2);
  const [face, top, line] = kind === 'brick' ? [c.stone2, c.stone, shade(c.stone2, 0.75)] : [shade(c.wood, 0.9), shade(c.wood, 1.3), shade(c.wood, 0.6)];
  if (!open) return path(box(x, y, Q, Q), line);
  return path(box(x, y, Q, 20), top) + path(box(x, y + 18, Q, 26), face, c.ink, w) + (kind === 'brick' ? path(`M${x} ${y + 31}H${x + Q}M${x + 15} ${y + 19}V${y + 31}M${x + 32} ${y + 31}V${y + 43}`, 'none', line, 2) : path(`M${x + 11} ${y + 19}V${y + 43}M${x + 22} ${y + 19}V${y + 43}M${x + 33} ${y + 19}V${y + 43}`, 'none', line, 2));
}

/** The floor of a kind of place, with the squares marked and everything that stands on it. */
export function ground(map: string[], scene: string, style: Style) {
  const [floor, walls] = KIND[scene] || KIND.forest, base = FLOOR[floor][style], edge = shade(base, style === 'dark' ? 0.68 : 0.8), w = WIDTH[style] * 0.9, at = (x: number, y: number) => map[y]?.[x] || '#', wet = (k: string) => k === 'O' || k === 'w';
  // Broken furniture instead of stones on a wooden floor.
  const c = style === 'dark' ? NIGHT : PAINT[style], litter = floor === 'wood' ? { ...c, stone: shade(c.wood, 1.35), stone2: c.wood } : c;
  let art = path(box(0, 0, COLS * Q, ROWS * Q), base), tops = '';
  for (let y = 0; y < ROWS; y++) for (let x = 0; x < COLS; x++) {
    const X = x * Q, Y = y * Q, k = at(x, y), r = (x * 7 + y * 13) % 5;
    if (wet(k)) { art += path(box(X, Y, Q, Q), WATER[style][+(k === 'w')]) + (r % 2 ? path(`M${X + 8} ${Y + 20}q7 -6 14 0t14 0`, 'none', shade(WATER[style][1], 1.25), 2.6) : ''); continue; }
    if ((x + y) % 2) art += path(box(X, Y, Q, Q), shade(base, 0.93));
    if (floor === 'wood') art += path(`M${X} ${Y + 15}H${X + Q}M${X} ${Y + 30}H${X + Q}`, 'none', shade(base, 0.87), 1.6);
    else if (r === 2) art += floor === 'grass' ? path(`M${X + 12} ${Y + 32}l-3 -9M${X + 14} ${Y + 32}l1 -11M${X + 17} ${Y + 32}l4 -8`, 'none', shade(base, 0.72), 2.4) : path(`M${X + 10} ${Y + 30}l7 -5l6 4M${X + 27} ${Y + 12}l6 4`, 'none', edge, 2);
    if (k === '#') tops += wall(walls, X, Y, c, w, at(x, y + 1) !== '#' && y + 1 < ROWS);
    else if (k !== '.' && !(LONG.includes(k) && at(x - 1, y) === k && x > 0)) {
      let n = 1; while (LONG.includes(k) && x + n < COLS && at(x + n, y) === k) n++;
      tops += THING[k](X, Y, k === 'r' ? litter : c, w, style, n);
    }
  }
  const lines = Array.from({ length: COLS + 1 }, (_, i) => `M${i * Q} 0V${ROWS * Q}`).join('') + Array.from({ length: ROWS + 1 }, (_, i) => `M0 ${i * Q}H${COLS * Q}`).join('');
  return art + path(lines, 'none', edge, 1.6) + tops;
}
