import type { ComponentChildren } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import * as api from './api';
import { Portrait } from './art';
import { ABILITIES, ABILITY_KEYS, BACKGROUNDS, CLASSES, POINT_BUDGET, POINT_COST, SKILLS, SKILL_KEYS, SPECIES, SPELLS, STANDARD_ARRAY, WEAPONS, granted, mod, preview, signed, skillPicks, spellsFor, suggest, type Ability, type Draft, type Sheet } from './rules';
import { ABILITY_HELP, CLASS_HELP, SKILL_HELP, help, t } from './text';
import { Button, Feature, Glossary, Term, go, keep, picked, spellText, toast, who } from './ui';

const LAST = 6;
/** Fills in good choices for whatever race, class and background are set. */
const refill = (d: Omit<Draft, 'method' | 'base' | 'bonus' | 'skills' | 'cantrips' | 'spells'>): Draft => ({ ...d, ...suggest(d), method: 'array' });
const fresh = () => refill({ step: 0, species: 'human', lineage: 'skilled', cls: 'fighter', background: 'soldier', look: 0, name: '', bio: '' });
const spent = (d: Draft) => ABILITY_KEYS.reduce((sum, k) => sum + (POINT_COST[d.base[k]] ?? 99), 0);
const picks = (d: Draft) => { const p = skillPicks(d); return p.cls + p.extra; };
const toggle = (list: string[], id: string) => (list.includes(id) ? list.filter(x => x !== id) : [...list, id]);

/** Why the player cannot leave this step yet, or ''. */
function problem(d: Draft, step: number) {
  const c = CLASSES[d.cls];
  if (step === 3 && spent(d) > POINT_BUDGET && d.method === 'points') return t`Too many points spent.`;
  if (step === 4 && d.skills.length !== picks(d)) return t`Choose ${picks(d) - d.skills.length} more.`;
  if (step === 5 && (d.cantrips.length !== (c.cantrips || 0) || d.spells.length !== (c.spells || 0))) return t`Finish choosing your magic.`;
  if (step === LAST && !d.name.trim()) return t`Your hero needs a name.`;
  return '';
}
/** Would adding this skill still leave a legal split between class picks and race picks? */
function canAdd(d: Draft, k: string) {
  const p = skillPicks(d), all = [...d.skills, k];
  return all.length <= p.cls + p.extra && all.filter(x => !CLASSES[d.cls].skills.includes(x)).length <= p.extra && all.filter(x => !p.extraFrom.includes(x)).length <= p.cls;
}
/** Keeps the chosen background unless it cannot raise the class's main ability. */
function fitting(cls: string, current: string) {
  const [first, second] = CLASSES[cls].prime;
  const fits = (k: string) => { const b = BACKGROUNDS[k]; return Number(b.abilities.includes(first)) * 2 + Number(b.abilities.includes(second)) + Number(b.castWith === first); };
  return fits(current) >= 2 ? current : Object.keys(BACKGROUNDS).sort((a, b) => fits(b) - fits(a))[0];
}
function withLineage(d: Draft, lineage: string): Draft {
  const next = { ...d, lineage }, good = suggest(next);
  return { ...next, cantrips: good.cantrips, skills: SPECIES[d.species].lineages![lineage].extraSkills || d.skills.length !== picks(next) ? good.skills : d.skills };
}
function withScore(d: Draft, k: Ability, by: 1 | -1): Draft {
  const value = d.base[k];
  if (d.method === 'points') return { ...d, base: { ...d.base, [k]: value + by } };
  const to = STANDARD_ARRAY[STANDARD_ARRAY.indexOf(value) - by], other = ABILITY_KEYS.find(x => d.base[x] === to);
  return other ? { ...d, base: { ...d.base, [other]: value, [k]: to } } : d;
}

type Set = (next: Draft) => void;
type StepProps = { d: Draft; set: Set };
type OptProps = { on: boolean; title: ComponentChildren; text: string; art?: ComponentChildren; disabled?: boolean; pick: () => void };
const Opt = ({ on, title, text, art, disabled, pick }: OptProps) => <button class={`opt ${art ? '' : 'text'}`} aria-pressed={on} disabled={disabled} onClick={pick}>{art}<span><strong>{title}</strong><small>{text}</small></span></button>;
/** One choice from a list. The chosen card opens in place, so its details are never a long scroll away. */
const PickOne = ({ all, chosen, text, art, pick, children }: { all: Record<string, { name: string }>; chosen: string; text: (k: string) => string; art?: (k: string) => ComponentChildren; pick: (k: string) => void; children: ComponentChildren }) => <div class="opts">
  {Object.entries(all).map(([k, v]) => [<Opt key={k} on={k === chosen} title={t(v.name)} text={text(k)} art={art?.(k)} pick={() => pick(k)} />, k === chosen && <div key="more" class="more">{children}</div>])}</div>;
const skillNames = (d: Draft) => BACKGROUNDS[d.background].skills.map(k => t(SKILLS[k][0])).join(', ');

function Race({ d, set }: StepProps) {
  const s = SPECIES[d.species];
  return <><h2>{t`Choose a race`}</h2><p class="note">{t`Your race is the people you were born into. It gives you a few natural gifts.`}</p>
    <PickOne all={SPECIES} chosen={d.species} text={k => t(SPECIES[k].blurb)} art={k => <Portrait hero={{ ...d, species: k }} size={56} />} pick={k => set(refill({ ...d, species: k, lineage: Object.keys(SPECIES[k].lineages || {})[0] ?? null }))}>
      <ul class="list">{s.traits.map(x => <li key={x}>{t(x)}</li>)}</ul>
      {s.lineages && <><h3>{t(s.lineageLabel!)}</h3><div class="opts">{Object.entries(s.lineages).map(([k, v]) => <Opt key={k} on={k === d.lineage} title={t(v.name)} text={v.note ? t(v.note) : v.cantrips ? t`Knows ${SPELLS[v.cantrips[0]].name}` : v.breath ? t`Breathes ${t(v.breath)}` : ''} pick={() => set(withLineage(d, k))} />)}</div></>}
    </PickOne></>;
}
function Class({ d, set }: StepProps) {
  const c = CLASSES[d.cls];
  return <><h2>{t`Choose a class`}</h2><p class="note">{t`Your class is your job in the party. It decides how you fight, so it matters most.`}</p>
    <PickOne all={CLASSES} chosen={d.cls} text={k => t(CLASSES[k].blurb)} art={k => <Portrait hero={{ ...d, cls: k }} size={56} />} pick={k => set(refill({ ...d, cls: k, background: fitting(k, d.background) }))}>
      <p>{help(CLASS_HELP[d.cls])}</p>
      <ul class="list"><li>{t`Most important abilities: ${c.prime.slice(0, 2).map(k => t(ABILITIES[k])).join(', ')}`}</li><li>{t`Starts with ${[...c.weapons.filter(w => w !== 'unarmed').map(w => WEAPONS[w].name), ...(c.items || [])].map(x => t(x)).join(', ')}`}</li></ul>
      {Object.entries(c.features).map(([level, list]) => <div key={level}><h3>{t`Level ${level}`}</h3><ul class="list">{list.map(f => <Feature key={f} name={f} />)}</ul></div>)}
    </PickOne></>;
}
function Background({ d, set }: StepProps) {
  const b = BACKGROUNDS[d.background];
  return <><h2>{t`Choose a background`}</h2><p class="note">{t`What you did before you became an adventurer. It gives you two skills and a talent.`}</p>
    <PickOne all={BACKGROUNDS} chosen={d.background} text={k => `${t(BACKGROUNDS[k].blurb)} ${skillNames({ ...d, background: k })}.`} pick={k => set(refill({ ...d, background: k }))}>
      <ul class="list">{b.skills.map(k => <li key={k}><b><Term name={SKILLS[k][0]} /></b>: {help(SKILL_HELP[k])}</li>)}<Feature name={b.feat} /></ul>
    </PickOne></>;
}
function Abilities({ d, set }: StepProps) {
  const c = CLASSES[d.cls], b = BACKGROUNDS[d.background], left = POINT_BUDGET - spent(d);
  const spreads: Partial<Record<Ability, number>>[] = [...b.abilities.flatMap(two => b.abilities.filter(one => one !== two).map(one => ({ [two]: 2, [one]: 1 }))), Object.fromEntries(b.abilities.map(k => [k, 1]))];
  return <><h2>{t`Set your abilities`}</h2><p class="note">{t`These six numbers describe your hero. The big number is added to your dice.`}</p><Glossary />
    <span class="seg"><button aria-pressed={d.method === 'array'} onClick={() => set({ ...d, method: 'array', base: suggest(d).base })}>{t`Standard scores`}</button><button aria-pressed={d.method === 'points'} onClick={() => set({ ...d, method: 'points' })}>{t`Point buy`}</button></span> {d.method === 'points' ? <b>{t`${left} points left`}</b> : <p class="note">{t`Raising one score swaps it with the next one up.`}</p>}
    <div class="abilities">{ABILITY_KEYS.map(k => {
      const base = d.base[k], bonus = d.bonus[k] || 0, name = t(ABILITIES[k]), dear = d.method === 'points' && POINT_COST[base + 1] - POINT_COST[base] > left;
      return <div key={k} class="ability"><div><strong><Term name={ABILITIES[k]} /></strong>{c.prime.indexOf(k) < 2 && <em>{t`Important for a ${c.name}`}</em>}<p>{help(ABILITY_HELP[k])}</p></div>
        <div class="score"><b>{signed(mod(base + bonus))}</b><small>{base + bonus}{bonus > 0 && ` (${base}+${bonus})`}</small><div class="stepper"><button aria-label={t`Lower ${name}`} disabled={base <= 8} onClick={() => set(withScore(d, k, -1))}>−</button><button aria-label={t`Raise ${name}`} disabled={base >= 15 || dear} onClick={() => set(withScore(d, k, 1))}>+</button></div></div></div>;
    })}</div>
    <h3>{t`${t(b.name)} bonus`}</h3><div class="opts">{spreads.map((s, i) => <Opt key={i} on={ABILITY_KEYS.every(k => (d.bonus[k] || 0) === (s[k] || 0))} title={ABILITY_KEYS.filter(k => s[k]).sort((x, y) => s[y]! - s[x]!).map(k => `+${s[k]} ${t(ABILITIES[k])}`).join(', ')} text="" pick={() => set({ ...d, bonus: s })} />)}</div></>;
}
function Skills({ d, set }: StepProps) {
  const c = CLASSES[d.cls], b = BACKGROUNDS[d.background], p = skillPicks(d);
  return <><h2>{t`Choose ${picks(d)} skills`}</h2><p class="note">{t`Things your hero is trained in, so the dice go better.`} {t`${t(b.name)} already gives you ${skillNames(d)}.`} {t`${picks(d) - d.skills.length} left to choose. Tap a chosen one to remove it.`}</p>
    <div class="opts">{SKILL_KEYS.filter(k => !b.skills.includes(k) && (c.skills.includes(k) || (p.extra && p.extraFrom.includes(k)))).map(k => <Opt key={k} on={d.skills.includes(k)} title={<Term name={SKILLS[k][0]} />} text={`${help(SKILL_HELP[k])} (${t(ABILITIES[SKILLS[k][1]])})`} disabled={!d.skills.includes(k) && !canAdd(d, k)} pick={() => set({ ...d, skills: toggle(d.skills, k) })} />)}</div></>;
}
function Magic({ d, set }: StepProps) {
  const c = CLASSES[d.cls];
  const list = (key: 'cantrips' | 'spells', level: number, title: string, note: string) => { const max = c[key]; return max ? <><h2>{title}</h2><p class="note">{note} {t`${max - d[key].length} left to choose. Tap a chosen one to remove it.`}</p><div class="opts">{spellsFor(d.cls, level).map(i => <Opt key={i} on={d[key].includes(i)} title={SPELLS[i].name} text={granted(d).includes(i) ? t`You already get this one from your race or background.` : spellText(SPELLS[i])} disabled={!d[key].includes(i) && d[key].length >= max} pick={() => set({ ...d, [key]: toggle(d[key], i) })} />)}</div></> : null; };
  if (!c.cantrips && !c.spells) return <><h2>{t`No spells to choose`}</h2><p>{t`A ${c.name} relies on skill and steel.`}</p></>;
  return <><Glossary />{list('cantrips', 0, t`Choose ${c.cantrips || 0} cantrips`, t`Small spells you can cast as often as you like.`)}{list('spells', 1, t`Choose ${c.spells || 0} spells`, t`Stronger spells. Each uses a spell slot. Rest to get slots back.`)}</>;
}
const Name = ({ d, set }: StepProps) => <><h2>{t`Who are they?`}</h2><br /><div class="writer">
  <label><span>{t`Name`}</span><input type="text" name="hero" maxLength={30} autocomplete="off" value={d.name} onInput={e => set({ ...d, name: e.currentTarget.value })} /></label>
  <label><span>{t`Story and personality (the narrator reads this)`}</span><textarea rows={4} maxLength={600} placeholder={t`Left the temple choir to find the song nobody would teach me.`} value={d.bio} onInput={e => set({ ...d, bio: e.currentTarget.value })} /></label>
  <b>{t`Look`}</b><div class="row looks">{[0, 1, 2, 3, 4, 5].map(look => <button key={look} class="tile" aria-label={t`Look ${look + 1}`} aria-pressed={d.look === look} onClick={() => set({ ...d, look })}><Portrait hero={{ ...d, look }} size={84} /></button>)}</div></div></>;

const STEPS = [Race, Class, Background, Abilities, Skills, Magic, Name];
const stepNames = () => [t`Race`, t`Class`, t`Background`, t`Abilities`, t`Skills`, t`Magic`, t`Name`];

export function Create() {
  const [d, setDraft] = useState<Draft>(() => keep.get<Draft>('draft') || fresh()), [s, setSheet] = useState<Sheet | null>(null);
  const pressed = useRef<{ el: Element; top: number }>(null), tabs = useRef<HTMLElement>(null);
  const set: Set = next => { keep.set('draft', next); setDraft(next); }, step = (n: number) => set({ ...d, step: n });
  // Only choices change the numbers, so typing a name asks the server nothing.
  const { step: _step, name: _name, bio: _bio, look: _look, ...choices } = d, unfinished = STEPS.some((_, i) => i < LAST && problem(d, i));
  useEffect(() => { let here = true; if (unfinished) setSheet(null); else preview(d).then(x => here && setSheet(x), () => here && setSheet(null)); return () => { here = false; }; }, [JSON.stringify(choices)]);
  // Opening one card closes another above it. Keep the pressed one under the finger.
  useLayoutEffect(() => { const p = pressed.current; pressed.current = null; if (p?.el.isConnected) scrollBy(0, p.el.getBoundingClientRect().top - p.top); }, [d]);
  useLayoutEffect(() => { scrollTo(0, 0); tabs.current?.querySelector('[aria-current]')?.scrollIntoView({ block: 'nearest', inline: 'center' }); }, [d.step]);
  const save = async () => {
    const wrong = STEPS.findIndex((_, i) => problem(d, i));
    if (wrong >= 0) { step(wrong); throw new Error(problem(d, wrong)); }
    const h = await api.addHero(d); keep.set('draft', null); picked.hero = h.id; go('hero-' + h.id); toast(t`${h.name} joins your roster.`);
  };
  const Step = STEPS[d.step], last = d.step === LAST, stopper = problem(d, d.step);
  return <><div class="wrap maker" onClickCapture={e => { const el = (e.target as Element).closest('.opt'); pressed.current = el && { el, top: el.getBoundingClientRect().top }; }}>
    <aside class="sticky"><Portrait hero={d} size={240} /><div><h3>{d.name || t`New hero`}</h3><p>{who(d)}</p><p class="note">{s && t`${s.hpMax} HP, armor class ${s.ac}`}</p></div></aside>
    <div><button class="link" onClick={() => go('home')}>{t`Back to roster`}</button>
      <nav class="steps" ref={tabs} aria-label={t`Steps`}>{stepNames().map((name, i) => <button key={i} aria-current={i === d.step ? 'step' : undefined} class={i < d.step && !problem(d, i) ? 'ok' : ''} onClick={() => step(i)}>{name}</button>)}</nav>
      {d.step > 1 && !last && <p class="tip">{t`Good choices for a ${CLASSES[d.cls].name} are already filled in.`} <button class="link" onClick={() => step(LAST)}>{t`Skip to the name`}</button></p>}
      <Step d={d} set={set} /></div></div>
  <div class="foot"><div class="wrap"><button class="btn plain" disabled={!d.step} onClick={() => step(d.step - 1)}>{t`Back`}</button><span>{stopper}</span>{last ? <Button key="save" class="btn gold" busy={t`Saving…`} act={save}>{t`Save hero`}</Button> : <button key="next" class="btn gold" disabled={!!stopper} onClick={() => step(d.step + 1)}>{t`Next`}</button>}</div></div></>;
}
