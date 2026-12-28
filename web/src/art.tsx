// Every picture is drawn by our own code, in the style the player has chosen.
import { useEffect, useMemo, useRef } from 'preact/hooks';
import type { Game } from './api';
import { backdrop, hero as figure, type Look, type Style } from './heroes';
import { isNight, lasting } from './split';
import { t } from './text';
import { BOARD, ground } from './board';
import { backdropOf, iconOf, sceneFor } from './scenes';
import { MAP, building, foe, scene, terrain, vista } from './world';

export const STYLES: Record<Style, string> = { dark: 'Dark fantasy', story: 'Storybook', pixel: 'Pixel art', cute: 'Cartoon' };
export let style: Style = 'dark';
export const setStyle = (s: string | null) => { style = s && s in STYLES ? s as Style : 'dark'; document.documentElement.dataset.look = style; };

type Picture = { art: string; box: number[]; /** Squares across, in the pixel style. */ grid: number; as?: Style; class?: string; css?: Record<string, string>; fill?: boolean };

/** Draws the picture very small, gives it a dark edge, and lets the browser enlarge the squares. */
function Pixels({ art, box, grid, class: name = '', css }: Picture) {
  const ref = useRef<HTMLCanvasElement>(null), w = grid, h = Math.round(grid * box[3] / box[2]);
  useEffect(() => {
    let here = true; const img = new Image();
    img.onload = () => {
      const g = here && ref.current?.getContext('2d', { willReadFrequently: true }); if (!g) return;
      g.clearRect(0, 0, w, h); g.drawImage(img, 0, 0, w, h);
      const d = g.getImageData(0, 0, w, h), solid = Uint8Array.from({ length: w * h }, (_, i) => +(d.data[i * 4 + 3] > 127));
      for (let i = 0; i < w * h; i++) {
        const edge = !solid[i] && ((i % w > 0 && solid[i - 1]) || (i % w < w - 1 && solid[i + 1]) || solid[i - w] || solid[i + w]);
        if (edge) d.data.set([28, 18, 38, 255], i * 4); else d.data[i * 4 + 3] = solid[i] * 255;
      }
      g.putImageData(d, 0, 0);
    };
    img.src = 'data:image/svg+xml,' + encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="${box.join(' ')}" width="${w}" height="${h}" shape-rendering="crispEdges">${art}</svg>`);
    return () => { here = false; };
  }, [art, w, h]);
  return <canvas ref={ref} class={`pixels ${name}`} width={w} height={h} style={css} aria-hidden="true" />;
}
/** The only raw markup in the app: drawings from our own code. Never pass text from a player, the server or the AI. */
const Art = (p: Picture) => (p.as || style) === 'pixel' ? <Pixels {...p} /> : <svg aria-hidden="true" class={p.class} style={p.css} viewBox={p.box.join(' ')} preserveAspectRatio={p.fill ? 'xMidYMid slice' : undefined} dangerouslySetInnerHTML={{ __html: p.art }} />;

export function Portrait({ hero, size, as = style }: { hero: Look; size: number; as?: Style }) {
  const { art, box } = figure(hero, as);
  return <Art as={as} art={art} box={box} grid={60} class="portrait" css={{ width: `${size}px`, height: `${Math.round(size * 7 / 6)}px`, background: backdrop(hero.cls, as) }} />;
}
/** A hero without a card behind them, for standing in a scene. */
export function Standing({ hero, off }: { hero: Look; off: boolean }) {
  const { art, box } = figure(hero, style);
  return <Art art={art} box={box} grid={60} class={off ? 'stand off' : 'stand'} />;
}
/** The floor of a fight, seen from above. */
export const Ground = ({ map, scene }: { map: string[]; scene: string }) => <Art art={ground(map, scene, style)} box={BOARD} grid={176} class="ground" />;
/** The place where the story is, filling the screen. */
export function Backdrop({ g }: { g: Game }) {
  const { places, theme } = g.adventure, here = sceneFor(places.find(p => p.id === g.place)!, theme);
  const art = useMemo(() => backdropOf(here, style, theme), [here, theme, style]);
  return <Art key={here} art={art} box={[0, 0, 1200, 844]} grid={400} class={isNight(g.at) ? 'room night' : 'room'} fill />;
}
const ITEMS: [words: RegExp, art: string][] = [
  [/bow\b|blowgun|sling|musket|pistol/, '<path d="M10 6q28 18 0 36M10 6v36M6 24h32m-6-5 6 5-6 5" fill="none" stroke="#c98a4b" stroke-width="4"/>'],
  [/axe|mace|flail|sickle|club|hammer|maul|morningstar|pick|halberd|whip/, '<path d="M14 44 30 10" stroke="#8a5a36" stroke-width="5"/><path d="M22 8q14-8 20 4 0 12-12 14Z" fill="#cfd8de"/>'],
  [/staff|spear|javelin|dart|glaive|lance|pike|trident/, '<path d="M10 42 36 12" stroke="#a86b3a" stroke-width="5"/><path d="M32 16 42 4 38 20Z" fill="#cfd8de"/>'],
  [/sword|dagger|scimitar|blade|rapier/, '<path d="M20 34 38 6l4 4-16 28Z" fill="#dfe7ee"/><path d="m14 30 14 10M18 36l-8 8" stroke="#c98a4b" stroke-width="5"/>'],
  [/^shield$/, '<path d="M24 4 40 10v13q0 14-16 21Q8 37 8 23V10Z" fill="#a86b3a"/><path d="M24 10 34 14v9q0 9-10 14Z" fill="#cfd8de"/><path d="M24 10 14 14v9q0 9 10 14Z" fill="#8d9aa3"/>'],
  [/armor|leather|chain|mail|breastplate|half plate/, '<path d="m10 10 8-4q6 6 12 0l8 4-4 10v20H14V20Z" fill="#a86b3a"/><path d="M24 12v28" stroke="#6b3f24" stroke-width="3"/>'],
  [/potion|elixir|ramuan/, '<path d="M19 6h10v10l9 18q0 8-8 8H18q-8 0-8-8l9-18Z" fill="#e0483f"/><path d="M17 5h14v6H17Z" fill="#c98a4b"/>'],
  [/gold|coin|emas/, '<ellipse cx="24" cy="32" rx="16" ry="8" fill="#d9a441"/><ellipse cx="24" cy="25" rx="16" ry="8" fill="#ffcc4d"/><ellipse cx="24" cy="18" rx="16" ry="8" fill="#ffe08a"/>'],
  [/book|journal|letter|map|scroll|note|buku|surat|peta/, '<path d="M10 8h26v32H10Z" fill="#4c6fc4"/><path d="M14 8h4v32h-4Z" fill="#2f4a8a"/><path d="M22 16h10v5H22Z" fill="#ffe08a"/>'],
  [/key|kunci/, '<circle cx="16" cy="16" r="8" fill="none" stroke="#ffcc4d" stroke-width="5"/><path d="M22 22 40 40m-10-10 6-5m-1 10 6-5" fill="none" stroke="#ffcc4d" stroke-width="4"/>'],
  [/\bring|amulet|symbol|necklace|cincin|kalung/, '<circle cx="24" cy="28" r="12" fill="none" stroke="#ffcc4d" stroke-width="5"/><path d="m24 6 7 7-7 8-7-8Z" fill="#7ad7f0"/>'],
  [/crystal|gem|orb|focus|kristal|permata/, '<path d="M24 4 38 18 24 44 10 18Z" fill="#7ad7f0"/><path d="M24 4 38 18H24Zm0 14h14L24 44Z" fill="#46a8cc"/>'],
  [/lute|flute|whistle|drum|horn|seruling|peluit/, '<path d="M26 24 40 8" stroke="#8a5a36" stroke-width="5"/><ellipse cx="18" cy="31" rx="12" ry="11" fill="#d08a3e"/><circle cx="20" cy="29" r="4" fill="#5a3216"/>'],
  [/rope|tali\b/, '<circle cx="24" cy="25" r="13" fill="none" stroke="#d9b071" stroke-width="8"/>'], [/torch|lantern|obor|lentera/, '<path d="M22 20h8l-2 24h-4Z" fill="#8a5a36"/><path d="M26 2q12 10 4 19h-8q-8-9 4-19Z" fill="#ff8a3a"/>'],
  [/./, '<path d="M8 18h32v22H8Z" fill="#8a5a36"/><path d="M8 18q16-16 32 0Z" fill="#a86b3a"/><path d="M20 24h8v8h-8Z" fill="#ffcc4d"/>'],
];
/** Only our own drawing is inserted; the item's name just decides which one. */
export const ItemArt = ({ name }: { name: string }) => <Art art={ITEMS.find(([w]) => w.test(name.toLowerCase() || '-'))![1]} box={[0, 0, 48, 48]} grid={24} class="item" />;
const ICON = {
  story: 'M4 5q4-2 8 0v14q-4-2-8 0ZM12 5q4-2 8 0v14q-4-2-8 0Z', bag: 'M6 9h12l2 11H4ZM9 9V7q0-3 3-3t3 3v2', skills: 'M12 3l2.600 6 6.400.500-5 4 1.700 6.500L12 16.500 6.300 20 8 13.500 3 9.500 9.400 9Z',
  spells: 'M5 20 15 9M17 3v5M14.500 5.500h5M19 11v3M17.500 12.500h3', map: 'M4 6l5-2 6 2 5-2v14l-5 2-6-2-5 2ZM9 4v14M15 6v14', party: 'M8 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM2.500 20q0-7 5.500-7t5.500 7M16 11a2.500 2.500 0 1 0 0-5M16 13q5 0 5.500 7',
  clock: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM12 7v5l4 2',
  hit: 'M5 19l3-3M4 15l5 5M8 16 19 5l1-1-1 5L10 18', dash: 'M4 6l6 6-6 6M12 6l6 6-6 6', free: 'M11 5H8a4 4 0 0 0 0 8h1M13 19h3a4 4 0 0 0 0-8h-1M4 21 20 3', disengage: 'M12 3l7 3v6q0 6-7 9-7-3-7-9V6ZM15 12H9m2.500-3L9 12l2.500 3', dodge: 'M12 3l7 3v6q0 6-7 9-7-3-7-9V6Z', help: 'M8 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM2.500 20q0-7 5.500-7t5.500 7M18 8v8M14 12h8',
  hide: 'M3 12q9-10 18 0-9 10-18 0ZM5 20 19 4', potion: 'M10 3h4v5l4 9q0 4-4 4h-4q-4 0-4-4l4-9ZM8 15h8', words: 'M4 5h16v11h-9l-5 4v-4H4Z',
  back: 'M15 4 7 12l8 8', options: 'M4 6h16M4 12h16M4 18h16',
};
export const Icon = ({ of }: { of: keyof typeof ICON }) => <svg viewBox="0 0 24 24" aria-hidden="true"><path d={ICON[of]} /></svg>;
export const FoeArt = ({ kind }: { kind: string }) => <Art art={foe(kind, style)} box={[-5, -5, 110, 102]} grid={44} class="beast" />;
export const TitleScene = () => <Art art={scene(style)} box={[0, 0, 1200, 390]} grid={400} class="scene" fill />;
export const ThemeArt = ({ theme }: { theme: string }) => <Art art={vista(theme, style)} box={[0, 0, 220, 100]} grid={110} class="vista" fill />;
export const D20Art = () => <svg viewBox="0 0 40 44" aria-hidden="true"><path d="M20 1 38 11v22L20 43 2 33V11Z" /><path d="M20 1 9 28h22ZM2 11l7 17-7 5m36-22-7 17 7 5M9 28l11 15 11-15" fill="none" stroke="#0004" stroke-width="1.5" /></svg>;

/** The adventure map. Places you can walk to right now are buttons. */
export function MapView({ g, canMove, onMove, chosen }: { g: Game; canMove: boolean; onMove: (place: string) => void; chosen?: string }) {
  const { places, theme } = g.adventure, by = new Map(places.map(p => [p.id, p])), here = by.get(g.place)!;
  const at = (p: { x: number; y: number }): [number, number] => [p.x / 100 * MAP.width, p.y / 100 * MAP.height];
  const land = places.filter(p => p.id !== 'camp'); // a camp is not part of the landscape
  const ground = useMemo(() => terrain(theme, style, land.map(at), land.flatMap(p => p.links.filter(l => (p.id < l || !by.get(l)!.links.includes(p.id))).map(l => ({ from: at(p), to: at(by.get(l)!), known: g.seen.includes(p.id) || g.seen.includes(l) })))), [g.code, g.seen.join(), style]);
  return <div class="map"><Art art={ground} box={[0, 0, MAP.width, MAP.height]} grid={130} />
    {places.map(p => {
      const now = p.id === g.place, near = here.links.includes(p.id), who = g.groups.filter(x => x.place === p.id), road = g.roads?.find(r => r.to === p.id), go = near && canMove, name = p.name || t`Unknown`;
      return <button key={p.id} class={`spot ${p.id === chosen ? 'chosen' : ''} ${now ? 'here' : g.seen.includes(p.id) ? 'seen' : near ? 'near' : 'far'}`} style={{ left: `${p.x}%`, top: `${p.y}%` }} disabled={!go} onClick={() => onMove(p.id)} aria-label={now ? t`You are at ${name}` : go ? t`Travel to ${name}` : name}>
        {p.name ? <Art art={building(iconOf(sceneFor(p, theme)), style)} box={[-50, -80, 100, 92]} grid={34} class="site" /> : <i class="site">?</i>}
        {who.map(x => <i key={x.heroes[0].id} class={`crew ${now ? '' : 'other'}`}>{x.heroes.slice(0, 5).map(h => <Portrait key={h.id} hero={h} size={30} />)}{x.fighting && <em>!</em>}</i>)}<span>{g.cleared.includes(p.id) && '✓ '}{p.id === 'camp' ? t`Camp` : name}{road && <small>{lasting(road.minutes)}</small>}</span>
      </button>;
    })}
  </div>;
}
