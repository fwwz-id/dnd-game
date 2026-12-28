// The decisions a class leaves to its player, such as a fighting style or which spells to prepare.
import { useState } from 'preact/hooks';
import { ABILITIES, MONSTERS, OPTIONS, SKILLS, SPELLS, type Ability, type Decision } from './rules';
import { CHOICE_HELP, SKILL_HELP, help, t } from './text';
import { Button, Opt, Term, spellText } from './ui';

/** The name of a skill, spell, animal or option, and what it does. */
function about(id: string) {
  const score = ABILITIES[id.slice(0, 3) as Ability]; // str, or str2 for a second point
  if (score && /^...\d*$/.test(id)) return { name: <Term name={score} />, text: id.length > 3 ? t`Another +1` : '+1' };
  const sp = SPELLS[id], m = MONSTERS[id], o = OPTIONS[id];
  if (SKILLS[id]) return { name: <Term name={SKILLS[id][0]} />, text: help(SKILL_HELP[id]) };
  if (sp) return { name: sp.name, text: `${sp.level ? `${t`level ${sp.level}`}. ` : ''}${spellText(sp)}` };
  if (m) return { name: <Term name={m.name} />, text: `${t(`AC ${m.ac}, ${(m.speed || 30) / 5} squares, ${m.attack.dmg.replace(/d1$/, '')} damage`)}.` };
  return { name: o.name, text: t(o.text) };
}

/** The points on offer and the ones taken, for each ability. */
const byAbility = (d: Decision, picks: string[]) => (Object.keys(ABILITIES) as Ability[]).map(k => ({ k, of: d.from.filter(id => id.startsWith(k)), on: picks.filter(id => id.startsWith(k)) })).filter(x => x.of.length);

function One({ d, choose }: { d: Decision; choose?: (picks: string[]) => Promise<unknown> }) {
  const [picks, set] = useState(d.got), [open, show] = useState(false), left = d.n - picks.length, can = d.open && !!choose;
  const same = picks.length === d.got.length && picks.every(id => d.got.includes(id));
  // With one to pick, a tap on another one swaps them.
  // The strongest spells first. The server knows only what it would pick itself.
  const from = [...d.from].sort((a, b) => (SPELLS[b]?.level || 0) - (SPELLS[a]?.level || 0));
  const tap = (id: string) => set(picks.includes(id) ? picks.filter(x => x !== id) : d.n === 1 ? [id] : [...picks, id]);
  return <div class="choice"><div class="row between"><h4>{t(d.name)}</h4>{can && !open && <button class={d.new ? 'btn' : 'btn plain'} onClick={() => { set(d.got); show(true); }}>{d.new ? t`Choose` : t`Change`}</button>}</div>
    <p class="note">{help(CHOICE_HELP[d.id])} {!open && !d.open && d.from.length > d.n && (d.when === 'rest' ? t`You can change this after a long rest, before the next fight.` : d.when ? t`You can change this when you reach a new level.` : t`This one is for good.`)}</p>
    {!open ? <ul class="list">{d.id === 'asi' ? byAbility(d, d.got).filter(x => x.on.length).map(x => <li key={x.k}><b><Term name={ABILITIES[x.k]} /></b>: +{x.on.length}</li>) : d.got.map(id => { const a = about(id); return <li key={id}><b>{a.name}</b>: {a.text}</li>; })}</ul> : <>
      <p class="note">{d.id === 'asi' ? t`${left} left to spend.` : t`${left} left to choose. Tap a chosen one to remove it.`} {!d.when && t`This one is for good.`}</p>
      {d.id === 'asi' ? <div class="points">{byAbility(d, picks).map(({ k, of, on }) => <div key={k} class="row between"><b><Term name={ABILITIES[k]} /></b><span class="row">
        <button class="btn plain" disabled={!on.length} aria-label={t`One point less for ${t(ABILITIES[k])}`} onClick={() => set(picks.filter(id => id !== on.at(-1)))}>−</button><b>+{on.length}</b>
        <button class="btn plain" disabled={!left || on.length === of.length} aria-label={t`One point more for ${t(ABILITIES[k])}`} onClick={() => set([...picks, of.find(id => !on.includes(id))!])}>+</button></span></div>)}</div>
      : <div class="opts">{from.map(id => { const a = about(id), on = picks.includes(id); return <Opt key={id} on={on} title={a.name} text={a.text} disabled={!on && !left && d.n > 1} pick={() => tap(id)} />; })}</div>}
      <div class="row"><Button class="btn" disabled={left !== 0} act={async () => { if (d.new || !same) await choose!(picks); show(false); }}>{t`Save this choice`}</Button><button class="btn plain" onClick={() => show(false)}>{t`Cancel`}</button></div></>}</div>;
}

/** Without `choose` they can only be read, as in the middle of a fight. */
export const Choices = ({ list, choose }: { list: Decision[]; choose?: (id: string, picks: string[]) => Promise<unknown> }) => list.length ? <><h3>{t`Your choices`}</h3>{list.some(d => d.new && d.open) && <p class="tip">{t`Good picks are already filled in. Look through them once, or leave them as they are.`}</p>}
  {list.map(d => <One key={d.id + d.got.join() + d.open} d={d} choose={choose && (picks => choose(d.id, picks))} />)}</> : null;
