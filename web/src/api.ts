import type { Decision, Draft, Hero, Power, Sheet, Ware } from './rules';

export type User = { id: string; name: string };
export type Session = { user: User | null; narrator: 'ai' | 'practice'; needsInvite: boolean };
export type SavedHero = Hero & { sheet: Sheet; choices: Decision[] };
export type Tale = { id: string; title: string; tagline: string; theme: string; level: number; length: string; custom: boolean };
export type GameCard = { code: string; title: string; theme: string; status: Game['status']; place: string; heroes: (Pick<Hero, 'name' | 'species' | 'cls' | 'look'>)[] };
type Effects = { effects: { id: string; src?: string }[] };
export type Seat = Effects & { id: string; player: string; hero: Hero; sheet: Sheet; abilities: Power[]; choices: Decision[]; uses: Record<string, number>; castable: string[]; hp: number; temp: number; slots: number[]; free: Record<string, number>; dead: boolean; inspiration: boolean; armed: boolean; /** Rolls their own dice. */ manual?: boolean };
export type Foe = Effects & { id: string; type: string; name: string; hp: number; max: number; fled?: boolean };
export type Turn = { id: string; action: number; bonus: number; attacks: number; cast: boolean; /** On an extra action, which is not for magic. */ surged: boolean; /** Squares left to walk. */ steps: number };
/** How an attack on a foe looks from here: the die needed, two dice or one, and the cover. */
export type Aim = { need?: number; adv?: number; cover?: number };
/** One way to aim a spell that fills several squares. */
export type Area = { at: number; cells: number[]; hits: string[] };
/** What the acting player can do on the board. A square is row times 8 plus column. */
export type Board = { reach: { at: number; cost: number; via: number[]; /** Foes that may hit once on the way. */ risk?: string[] }[]; aims: Record<string, Record<string, Aim>>; areas: Record<string, Area[] | null>; /** Friends close enough to touch. */ near: string[] | null };
export type Entry = { id: number } & (
  | { t: 'narration'; text: string }
  | { t: 'say'; who: string; text: string; /** The skill or thing they use. */ with?: string }
  | { t: 'roll'; who: string; label: string; why?: string; rolls: number[]; pick: number; bonus: number; total: number; dc: number; ok: boolean; adv: number; crit?: boolean; attack?: boolean; dmg?: number }
  | { t: 'event' | 'error'; text: string; tone?: string; /** A thing named in the text, to translate. */ with?: string });
/** Heroes who are together. Times are minutes since the first midnight of the story. */
export type Group = { heroes: ({ id: string; player: string } & Pick<Hero, 'name' | 'species' | 'cls' | 'look'>)[]; place: string; at: number; busy: boolean; fighting: boolean; /** Minutes on foot from the player. */ away: number; /** Too far back in time: the player waits for them before travelling or resting. */ behind: boolean };
/** A trip the player's group could make now. */
export type Road = { to: string; km: number; minutes: number; arrive: number; /** It takes a night on the way. */ camp: boolean };
/** What one player may see: their own group in full, and only the whereabouts of the others. */
export type Game = {
  /** The player's own group first. */
  groups: Group[]; roads: Road[] | null; at: number; /** Minutes walked since the last sleep. */ walked: number;
  code: string; title: string; status: 'playing' | 'won' | 'lost'; busy: boolean; stuck?: boolean; epilogue?: string; options?: string[]; rests?: { short: number; long: number };
  seats: Seat[]; place: string; seen: string[]; cleared: string[]; log: Entry[]; combat: { foes: Foe[]; order: { id: string; hero: boolean }[]; at: number; round: number; turn: Turn | null; scene: string; map: string[]; spots: Record<string, number>; /** Squares full of thorns, by who keeps them there. */ spikes: Record<string, number[]> | null; zones?: Record<string, number[]> | null } | null; board?: Board | null; /** What the player can buy here. */ shop?: Ware[] | null;
  /** Whose turn it is outside a fight. Null when anyone may act. */
  turn?: { id: string; action: number } | null;
  /** A die the game is waiting for a player to roll. */
  roll?: { id: string; label: string; why?: string; bonus: number; adv: number; dc?: number } | null;
  adventure: { theme: string; goal: string; places: { id: string; name: string | null; scene?: string; x: number; y: number; links: string[] }[] };
};
export type Action = { type: string; target?: string; [detail: string]: unknown };
export type Credentials = { name: string; password: string; invite?: string };

export class ApiError extends Error { constructor(message: string, readonly status: number) { super(message); } }

async function call<T>(method: string, path: string, body?: object): Promise<T> {
  const r = await fetch('/api/' + path, body ? { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : { method }).catch(() => { throw new Error('Cannot reach the server. Check your connection.'); });
  const data = await r.json().catch(() => ({}));
  if (!r.ok) throw new ApiError(data.error || 'Something went wrong.', r.status);
  return data;
}
const get = <T>(path: string) => call<T>('GET', path), post = <T = object>(path: string, body: object = {}) => call<T>('POST', path, body), enc = encodeURIComponent;

export const me = () => get<Session>('me');
export const login = (c: Credentials) => post<{ user: User }>('login', c);
export const signup = (c: Credentials) => post<{ user: User }>('signup', c);
export const logout = () => post('logout');
export const heroes = () => get<SavedHero[]>('heroes');
export const addHero = (d: Draft) => post<SavedHero>('heroes', d);
/** The numbers of a hero who is not saved yet. Rejects while choices are unfinished. */
export const preview = (d: Draft) => post<Sheet>('preview', { ...d, name: d.name || 'x' });
export const choose = (hero: string, id: string, picks: string[]) => post(`heroes/${enc(hero)}/choose`, { id, picks });
export const dropHero = (id: string) => call('DELETE', 'heroes/' + enc(id));
export const adventures = () => get<Tale[]>('adventures');
export const write = (idea: string, level: number) => post<Tale>('adventures', { idea, level });
export const games = () => get<GameCard[]>('games');
export const start = (b: { heroId: string; adventureId: string; lang: string }) => post<{ code: string }>('games', b);
export const join = (code: string, heroId: string) => post(`games/${enc(code)}/join`, { heroId });
export const act = (code: string, a: Action) => post(`games/${enc(code)}/act`, a);
export const skip = (code: string) => post(`games/${enc(code)}/skip`);
export const leave = (code: string) => post(`games/${enc(code)}/leave`);

/** Follows a live game until the returned function is called. */
export function watch(code: string, on: { game(g: Game): void; speak(text: string): void; lost(forGood: boolean): void; back(): void }) {
  const stream = new EventSource(`/api/games/${enc(code)}/stream`);
  stream.addEventListener('game', e => on.game(JSON.parse(e.data)));
  stream.addEventListener('speak', e => on.speak(JSON.parse(e.data).text));
  stream.onerror = () => on.lost(stream.readyState === EventSource.CLOSED);
  stream.onopen = () => on.back();
  return () => stream.close();
}
