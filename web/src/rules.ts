// The game rules as the browser needs them: the data, and help with choosing.
// Every sheet, roll and hero comes from the server.
import R from '../../game/rules.json';

export type Ability = 'str' | 'dex' | 'con' | 'int' | 'wis' | 'cha';
type Scores = Record<Ability, number>;
type Lineage = { name: string; note?: string; breath?: string; cantrips?: string[]; extraSkills?: number };
type Species = { name: string; blurb: string; traits: string[]; lineageLabel?: string; lineages?: Record<string, Lineage>; extraSkills?: number; extraSkillFrom?: string[] };
type Class = { name: string; blurb: string; prime: Ability[]; pick: number; skills: string[]; weapons: string[]; items?: string[]; cast?: Ability; cantrips?: number; prepared?: number[]; features: Record<string, string[]> };
type Background = { name: string; blurb: string; abilities: Ability[]; skills: string[]; cantrips?: string[]; free?: Record<string, number>; castWith?: Ability; feat: string };
export type Spell = { name: string; level: number; classes: string[]; kind: string; text: string; type?: string; dmg?: string; bonus?: boolean; party?: boolean; self?: boolean; effect?: string; /** In feet, five to a square. */ range?: number; area?: string; ritual?: boolean; /** Of use outside fights too. */ long?: boolean; /** Takes minutes, so not in a fight. */ slow?: boolean };
export type Attack = { id: string; name: string; hit: number; dmg: string; bonus: number; type: string; /** In squares. */ range: number; ranged: boolean };
/** Something for sale, with its price in gold. */
export type Ware = Kit & { price: number };
/** A weapon or piece of armor in the pack. */
export type Kit = { id: string; name: string; /** In hand or worn. */ on: boolean; /** Why it cannot be used. */ off?: string; note?: string };
export type Power = { id: string; name: string; cost: 'free' | 'bonus' | 'action'; left: number; note: string; /** Why it cannot be used now. */ off?: string; /** Waits for the next spell. */ on?: boolean };
/** Something a class lets the player pick. */
export type Decision = { id: string; name: string; when: string; from: string[]; n: number; got: string[]; open: boolean; /** Not looked at yet. */ new: boolean };
export type Draft = { step: number; species: string; lineage: string | null; cls: string; background: string; look: number; name: string; bio: string; method: 'array' | 'points'; base: Scores; bonus: Partial<Scores>; skills: string[]; cantrips: string[]; spells: string[] };
export type Hero = Omit<Draft, 'step' | 'method'> & { id: string; level: number; xp: number; gold: number; potions: number; items: string[]; victories: number };
export type Sheet = { hpMax: number; ac: number; init: number; spellDC: number; mods: Scores; scores: Scores; saves: Scores; skills: Record<string, number>; trained: string[]; attacks: Attack[]; attacksPerTurn: number; cantrips: string[]; spells: string[]; slots: number[]; features: string[]; kit: Kit[] };
type Build = Pick<Draft, 'species' | 'lineage' | 'cls' | 'background'>;
type Suggestion = Pick<Draft, 'base' | 'bonus' | 'skills' | 'cantrips' | 'spells'>;

export const SPECIES: Record<string, Species> = R.SPECIES;
export const CLASSES = R.CLASSES as unknown as Record<string, Class>;
export const BACKGROUNDS = R.BACKGROUNDS as unknown as Record<string, Background>;
export const SPELLS: Record<string, Spell> = R.SPELLS;
export const SKILLS = R.SKILLS as unknown as Record<string, [name: string, ability: Ability]>;
export const WEAPONS: Record<string, { name: string; dmg: string; type: string; cost?: number; two?: boolean; versatile?: string; finesse?: boolean; light?: boolean; reach?: boolean; range?: number }> = R.WEAPONS;
export const ARMOR: Record<string, { name: string; kind: string; cost: number; base?: number; maxDex?: number }> = R.ARMOR;
export const MONSTERS: Record<string, { name: string; kind: string; ac: number; speed?: number; attack: { dmg: string } }> = R.MONSTERS;
export const OPTIONS: Record<string, { name: string; text: string }> = R.OPTIONS;
export const POINT_COST: Record<number, number> = R.POINT_COST;
export const { ABILITIES, STANDARD_ARRAY, POINT_BUDGET, XP_FOR, MAX_LEVEL } = R;
export const ABILITY_KEYS = Object.keys(ABILITIES) as Ability[], SKILL_KEYS = Object.keys(SKILLS);

export const mod = (score: number) => Math.floor((score - 10) / 2);
/** Whether a spell has a button of its own in a fight. */
export const forFights = (s: Spell) => !s.slow && !['story', 'smite', 'reaction'].includes(s.kind);
export const signed = (n: number) => (n >= 0 ? '+' : '−') + Math.abs(n);
export const spellsFor = (cls: string, level: number) => Object.keys(SPELLS).filter(id => SPELLS[id].level === level && SPELLS[id].classes.includes(cls));
const lineageOf = (b: Build) => SPECIES[b.species].lineages?.[b.lineage ?? ''];

/** How many skills this combination may pick on top of the background's two. */
export function skillPicks(b: Build) {
  const s = SPECIES[b.species];
  return { cls: CLASSES[b.cls].pick, extra: (s.extraSkills || 0) + (lineageOf(b)?.extraSkills || 0), extraFrom: s.extraSkillFrom || SKILL_KEYS };
}

/** Magic that comes with the lineage or background, so nobody spends a choice on it. */
export const granted = (b: Build) => [...(lineageOf(b)?.cantrips || []), ...(BACKGROUNDS[b.background].cantrips || []), ...Object.keys(BACKGROUNDS[b.background].free || {})];

/** Sensible defaults for a class, used by the "Pick for me" buttons. */
export function suggest(b: Build): Suggestion {
  const c = CLASSES[b.cls], bg = BACKGROUNDS[b.background], rank = (k: Ability) => c.prime.indexOf(k), skills: string[] = [];
  const [first, second] = [...bg.abilities].sort((x, y) => rank(x) - rank(y));
  const base = Object.fromEntries(c.prime.map((k, i) => [k, STANDARD_ARRAY[i]])) as Scores;
  const bonus = Object.fromEntries(ABILITY_KEYS.map(k => [k, k === first ? 2 : k === second ? 1 : 0])) as Scores;
  const picks = skillPicks(b), score = (s: string) => rank(SKILLS[s][1]) - (['perception', 'stealth', 'persuasion', 'athletics', 'investigation'].includes(s) ? 1.5 : 0);
  const take = (from: string[], n: number) => { skills.push(...from.filter(s => !bg.skills.includes(s) && !skills.includes(s)).sort((x, y) => score(x) - score(y)).slice(0, n)); };
  take(c.skills, picks.cls); take(picks.extraFrom, picks.extra);
  const order: Record<string, number> = { control: 1, save: 1, ward: 2, smite: 2, reaction: 2, story: 3 }, useful = (id: string) => order[SPELLS[id].kind] || 0, known = granted(b);
  const best = (level: number, n = 0) => spellsFor(b.cls, level).sort((x, y) => +known.includes(x) - +known.includes(y) || useful(x) - useful(y)).slice(0, n);
  return { base, bonus, skills, cantrips: best(0, c.cantrips), spells: best(1, c.prepared?.[1]) };
}
