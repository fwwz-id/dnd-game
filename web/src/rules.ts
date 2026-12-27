// The one door to the game rules. The browser only shows them; the server decides.
import * as R from '../../public/rules.js';
import * as E from '../../public/engine.js';
import type { Game, Seat } from './api';

export type Ability = 'str' | 'dex' | 'con' | 'int' | 'wis' | 'cha';
type Scores = Record<Ability, number>;
type Lineage = { name: string; note?: string; breath?: string; cantrips?: string[]; extraSkills?: number };
type Species = { name: string; blurb: string; traits: string[]; lineageLabel?: string; lineages?: Record<string, Lineage> };
type Class = { name: string; blurb: string; prime: Ability[]; skills: string[]; weapons: string[]; items?: string[]; cast?: Ability; cantrips?: number; spells?: number; features: Record<string, string[]> };
type Background = { name: string; blurb: string; abilities: Ability[]; skills: string[]; castWith?: Ability; feat: string };
export type Spell = { name: string; level: number; kind: string; text: string; type?: string; dmg?: string; bonus?: boolean; party?: boolean; self?: boolean; effect?: string };
export type Attack = { id: string; name: string; hit: number; dmg: string; bonus: number; type: string };
export type Power = { id: string; name: string; cost: 'free' | 'bonus' | 'action'; left: number; note: string };
export type Draft = { step: number; species: string; lineage: string | null; cls: string; background: string; look: number; name: string; bio: string; method: 'array' | 'points'; base: Scores; bonus: Partial<Scores>; skills: string[]; cantrips: string[]; spells: string[] };
export type Hero = Omit<Draft, 'step' | 'method'> & { id: string; level: number; xp: number; gold: number; potions: number; items: string[]; victories: number };
export type Sheet = { hpMax: number; ac: number; init: number; spellDC: number; mods: Scores; scores: Scores; saves: Scores; skills: Record<string, number>; trained: string[]; attacks: Attack[]; cantrips: string[]; spells: string[]; slots: number[]; features: string[]; armorName: string };
type Build = Pick<Draft, 'species' | 'lineage' | 'cls' | 'background'>;
type Suggestion = Pick<Draft, 'base' | 'bonus' | 'skills' | 'cantrips' | 'spells'>;

export const SPECIES = R.SPECIES as unknown as Record<string, Species>;
export const CLASSES = R.CLASSES as unknown as Record<string, Class>;
export const BACKGROUNDS = R.BACKGROUNDS as unknown as Record<string, Background>;
export const SPELLS = R.SPELLS as unknown as Record<string, Spell>;
export const SKILLS = R.SKILLS as unknown as Record<string, [name: string, ability: Ability]>;
export const WEAPONS = R.WEAPONS as Record<string, { name: string }>;
export const MONSTERS = R.MONSTERS as Record<string, { kind: string }>;
export const ABILITIES = R.ABILITIES as Record<Ability, string>;
export const ABILITY_KEYS = R.ABILITY_KEYS as Ability[];
export const POINT_COST = R.POINT_COST as Record<number, number>;
export const { SKILL_KEYS, STANDARD_ARRAY, POINT_BUDGET, XP_FOR, MAX_LEVEL } = R;

export const mod: (score: number) => number = R.mod;
export const signed: (n: number) => string = R.signed;
export const suggest = R.suggest as (b: Build) => Suggestion;
export const granted = R.granted as (b: Build) => string[];
export const spellsFor: (cls: string, level: number) => string[] = R.spellsFor;
export const skillPicks = R.skillPicks as (b: Build) => { cls: number; extra: number; extraFrom: string[] };

export const sheet = R.sheet as unknown as (h: Hero) => Sheet;
/** The numbers of a hero who is not saved yet. Rejects while choices are unfinished. */
export const preview = async (d: Draft): Promise<Sheet> => sheet(R.buildHero({ ...d, name: d.name || 'x' }) as unknown as Hero);
export const seatSheet = E.seatSheet as unknown as (s: Seat) => Sheet;
export const abilities = E.abilities as unknown as (g: Game, s: Seat) => Power[];
export const canCast: (s: Seat, spell: string) => boolean = E.canCast;
export const isTurn: (g: Game, s: Seat) => boolean = E.isTurn;
