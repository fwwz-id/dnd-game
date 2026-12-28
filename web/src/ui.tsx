// Small shared pieces: buttons, dialogs, messages, and the names of things.
import { render, type ComponentChildren, type JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { ApiError } from './api';
import { Portrait, STYLES, setStyle, style } from './art';
import type { Look, Style } from './heroes';
import { CLASSES, SPECIES, signed, type Attack, type Hero, type Spell } from './rules';
import { FEATURE_HELP, LANGS, STATES, TERMS, help, lang, setLang, t } from './text';

export const keep = {
  get<T>(key: string): T | null { try { return JSON.parse(localStorage.getItem('dn-' + key)!); } catch { return null; } },
  set(key: string, value: unknown) { try { localStorage.setItem('dn-' + key, JSON.stringify(value)); } catch { /* private window */ } },
};
/** What the player picked last, kept while they move between screens. */
export const picked: { hero?: string; tale?: string } = {};

/** Draws the current screen again; every screen follows the address. */
export const refresh = () => dispatchEvent(new Event('hashchange'));
export const go = (page: string) => { if (location.hash === '#' + page) refresh(); else location.hash = page; };
export const speakIn = (l: string | null) => { setLang(l); document.documentElement.lang = lang === 'English' ? 'en' : 'id'; };

let hideToast = 0;
export function toast(text: string) {
  let el = document.getElementById('toast');
  if (!el) { el = document.createElement('div'); el.id = 'toast'; el.setAttribute('role', 'status'); document.body.append(el); }
  el.textContent = t(text); el.classList.add('on');
  clearTimeout(hideToast); hideToast = setTimeout(() => el.classList.remove('on'), 4500);
}
export function fail(err: unknown) {
  if (err instanceof ApiError && err.status === 401) dispatchEvent(new Event('signed-out'));
  toast(err instanceof Error ? err.message : 'Something went wrong.');
}

type ButtonProps = Omit<JSX.IntrinsicElements['button'], 'onClick'> & { act: () => unknown; busy?: string };
/** A button that shows errors as a message and, with `busy`, waits visibly. */
export function Button({ act, busy, disabled, children, ...rest }: ButtonProps) {
  const [waiting, wait] = useState(false);
  const press = async () => { wait(true); try { await act(); } catch (err) { fail(err); } finally { wait(false); } };
  return <button type="button" disabled={disabled || (!!busy && waiting)} onClick={press} {...rest}>{busy && waiting ? busy : children}</button>;
}

/** Loads data for a screen. Undefined until it arrives; a failure returns home. */
export function useLoad<T>(load: () => Promise<T>, key?: string) {
  const [data, set] = useState<T>();
  useEffect(() => {
    let here = true;
    load().then(d => here && set(() => d), err => { if (here) { fail(err); if (key !== 'home') go('home'); } });
    return () => { here = false; };
  }, [key]);
  return data;
}

/** Opens a dialog and resolves with the value it was closed with, or null. */
function open(content: (close: (value: string) => void) => ComponentChildren) {
  return new Promise<string | null>(done => {
    const d = document.createElement('dialog');
    d.addEventListener('click', e => { if (e.target === d) d.close(''); });
    d.addEventListener('close', () => { render(null, d); d.remove(); done(d.returnValue || null); });
    render(content(v => d.close(v)), d); document.body.append(d); d.showModal();
  });
}
export const confirm = (title: string, text: string, yes: string) => open(close => <><h2>{title}</h2><p>{text}</p><div class="row"><button class="btn" onClick={() => close('yes')}>{yes}</button><button class="link" onClick={() => close('')}>{t`Cancel`}</button></div></>);
export type Choice = [value: string, name: string, note: string, off?: boolean];
export const menu = (title: string, items: Choice[]) => open(close => <><h2>{title}</h2><div class="moves">{items.map(([value, name, note, off]) => <button key={value} disabled={off} onClick={() => close(value)}>{name}<small>{note}</small></button>)}</div><div class="row"><button class="link" onClick={() => close('')}>{t`Cancel`}</button></div></>);
/** Asks for a line of text, or for a number from 1 to `most`. Null when cancelled, '' when left empty. */
export async function askText(title: string, label: string, yes: string, most?: number) {
  let text = ''; const onInput = (e: { currentTarget: { value: string } }) => { text = e.currentTarget.value; };
  const answer = await open(close => <><h2>{title}</h2><label><span>{label}</span>{most ? <input type="number" inputMode="numeric" min={1} max={most} onInput={onInput} /> : <textarea rows={2} maxLength={300} onInput={onInput} />}</label><div class="row"><button class="btn" onClick={() => close('yes')}>{yes}</button><button class="link" onClick={() => close('')}>{t`Cancel`}</button></div></>);
  return answer && text;
}

export const LangSwitch = () => <span class="seg">{LANGS.map(l => <button key={l} type="button" aria-pressed={lang === l} onClick={() => { speakIn(l); keep.set('lang', l); refresh(); }}>{l.replace('Bahasa ', '')}</button>)}</span>;
/** Lets the player choose how the whole game looks, with a preview of each style. Kept on this device. */
export async function pickLook() {
  const hero: Look = { species: 'elf', cls: 'ranger', look: 1 };
  const chosen = await open(close => <><h2>{t`Choose a look`}</h2><div class="roster">{(Object.keys(STYLES) as Style[]).map(s => <button key={s} class="tile" aria-pressed={s === style} onClick={() => close(s)}><Portrait hero={hero} size={150} as={s} /><div><strong>{t(STYLES[s])}</strong></div></button>)}</div><div class="row"><button class="link" onClick={() => close('')}>{t`Cancel`}</button></div></>);
  if (chosen) { setStyle(chosen); keep.set('look', style); refresh(); }
}
export const LookSwitch = () => <button type="button" class="link" onClick={pickLook}>{t`Look: ${t(STYLES[style])}`}</button>;
type OptProps = { on: boolean; title: ComponentChildren; text: string; art?: ComponentChildren; disabled?: boolean; pick: () => void };
export const Opt = ({ on, title, text, art, disabled, pick }: OptProps) => <button class={`opt ${art ? '' : 'text'}`} aria-pressed={on} disabled={disabled} onClick={pick}>{art}<span><strong>{title}</strong><small>{text}</small></span></button>;
/** An Indonesian name with the D&D word beside it, so players learn both. */
export const Term = ({ name }: { name: string }) => <>{t(name)}{t(name) === name ? '' : <> <i lang="en">{name}</i></>}</>;
export const Feature = ({ name }: { name: string }) => <li><b>{t(name)}</b>{FEATURE_HELP[name] ? `: ${help(FEATURE_HELP[name])}` : ''}</li>;
export const Glossary = () => <details><summary>{t`What do these words mean?`}</summary><dl>{TERMS.map(([name, meaning]) => <><dt>{help(name)}</dt><dd>{help(meaning)}</dd></>)}</dl></details>;

const race = (h: Pick<Hero, 'species' | 'lineage'>) => { const s = SPECIES[h.species]; return t(['elf', 'gnome'].includes(h.species) && h.lineage ? s.lineages![h.lineage].name : s.name); };
export const who = (h: Pick<Hero, 'species' | 'lineage' | 'cls'>) => t`${race(h)} ${CLASSES[h.cls].name}`;
export const harm = (a: Attack) => a.dmg.replace(/1d1$/, '1') + (a.bonus ? signed(a.bonus) : '');
export const toHit = (a: Attack) => t`${signed(a.hit)} to hit, ${harm(a)} damage`;
export const purse = (h: Hero) => t`Gold: ${h.gold}. Healing potions: ${h.potions}.`;
/** What a spell does, in words and numbers. */
export function spellText(s: Spell) {
  const numbers = s.kind === 'story' ? t`For the story, not for fights.` : s.dmg && s.type && s.kind !== 'heal' ? t`Damage: ${s.dmg} ${t(s.type)}.` : '';
  return `${t(s.text)} ${numbers}`.trim();
}
export const states = (x: { effects: { id: string }[] }) => [...new Set(x.effects.filter(e => STATES[e.id]).map(e => help(STATES[e.id])))].join(', ');

export const HeroTile = ({ hero: h, ...rest }: { hero: Hero; onClick: () => void; 'aria-pressed'?: boolean }) => <button class="tile" {...rest}><Portrait hero={h} size={150} /><div><strong>{h.name}</strong>{t`Level ${h.level} ${who(h)}`}</div></button>;

/** Tiles for picking which hero to play. */
export function HeroPicker({ heroes }: { heroes: Hero[] }) {
  const [id, set] = useState(picked.hero = heroes.find(h => h.id === picked.hero)?.id ?? heroes[0].id);
  return <div class="roster">{heroes.map(h => <HeroTile key={h.id} hero={h} aria-pressed={h.id === id} onClick={() => set(picked.hero = h.id)} />)}</div>;
}
