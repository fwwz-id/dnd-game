// Every picture is drawn by our own code, in the style the player has chosen.
import { useEffect, useMemo, useRef } from 'preact/hooks';
import type { Game } from './api';
import { backdrop, hero as figure, type Look, type Style } from './heroes';
import { t } from './text';
import { MAP, building, buildingFor, foe, scene, terrain, vista } from './world';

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
export const FoeArt = ({ kind }: { kind: string }) => <Art art={foe(kind, style)} box={[-5, -5, 110, 102]} grid={44} class="beast" />;
export const TitleScene = () => <Art art={scene(style)} box={[0, 0, 1200, 390]} grid={400} class="scene" fill />;
export const ThemeArt = ({ theme }: { theme: string }) => <Art art={vista(theme, style)} box={[0, 0, 220, 100]} grid={110} class="vista" fill />;
export const D20Art = () => <svg viewBox="0 0 40 44" aria-hidden="true"><path d="M20 1 38 11v22L20 43 2 33V11Z" /><path d="M20 1 9 28h22ZM2 11l7 17-7 5m36-22-7 17 7 5M9 28l11 15 11-15" fill="none" stroke="#0004" stroke-width="1.5" /></svg>;

/** The adventure map. Places you can walk to right now are buttons. */
export function MapView({ g, canMove, onMove }: { g: Game; canMove: boolean; onMove: (place: string) => void }) {
  const { places, theme } = g.adventure, by = new Map(places.map(p => [p.id, p])), here = by.get(g.place)!;
  const at = (p: { x: number; y: number }): [number, number] => [p.x / 100 * MAP.width, p.y / 100 * MAP.height];
  const ground = useMemo(() => terrain(theme, style, places.map(at), places.flatMap(p => p.links.filter(l => by.has(l) && (p.id < l || !by.get(l)!.links.includes(p.id))).map(l => ({ from: at(p), to: at(by.get(l)!), known: g.seen.includes(p.id) || g.seen.includes(l) })))), [g.code, g.seen.join(), style]);
  return <div class="map"><Art art={ground} box={[0, 0, MAP.width, MAP.height]} grid={130} />
    {places.map(p => {
      const now = p.id === g.place, near = here.links.includes(p.id), go = near && canMove, name = p.name || t`Unknown`;
      return <button key={p.id} class={`spot ${now ? 'here' : g.seen.includes(p.id) ? 'seen' : near ? 'near' : 'far'}`} style={{ left: `${p.x}%`, top: `${p.y}%` }} disabled={!go} onClick={() => onMove(p.id)} aria-label={now ? t`You are at ${name}` : go ? t`Travel to ${name}` : name}>
        {p.name ? <Art art={building(buildingFor(p.id, p.name), style)} box={[-50, -80, 100, 92]} grid={34} class="site" /> : <i class="site">?</i>}
        {now && <i class="crew">{g.seats.slice(0, 5).map(s => <Portrait key={s.id} hero={s.hero} size={26} />)}</i>}<span>{g.cleared.includes(p.id) && '✓ '}{name}</span>
      </button>;
    })}
  </div>;
}
