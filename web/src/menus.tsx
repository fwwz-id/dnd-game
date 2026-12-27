// The pages behind the menu bar at the bottom of a game: bag, skills, spells and party.
import { Fragment } from 'preact';
import { useState } from 'preact/hooks';
import type { Action, Game, Seat } from './api';
import { ItemArt, Portrait } from './art';
import { SKILLS, SKILL_KEYS, SPELLS, signed } from './rules';
import { SKILL_HELP, help, t } from './text';
import { Button, Term, spellText, states, toHit } from './ui';

export type Act = (a: Action) => Promise<unknown>;
export const left = (n: number) => t`${n} left`;
export const hpOf = (s: Seat) => t`${s.hp} of ${s.sheet.hpMax} HP`;
export const Bar = ({ hp, max, hero }: { hp: number; max: number; hero?: boolean }) => <div class={`hp ${hero ? 'h' : ''} ${hp / max < 0.35 ? 'low' : ''}`}><i style={{ width: `${Math.max(0, Math.min(100, 100 * hp / max))}%` }} /></div>;

export function Bag({ me, act, canDrink }: { me: Seat; act: Act; canDrink: boolean }) {
  const { sheet: s, hero: h } = me, weapons = s.attacks.filter(a => a.id !== 'unarmed'), count: Record<string, number> = {};
  for (const i of h.items) count[i] = (count[i] || 0) + 1;
  const things = [...weapons.map(a => ({ name: a.name, note: toHit(a), worn: true, n: 0 })), { name: s.armorName, note: t`Armor class ${s.ac}. Foes need that much to hit you.`, worn: true, n: 0 },
    ...(h.potions ? [{ name: 'Healing potion', note: t`Gives back 2d4+2 hit points. Costs a bonus action in a fight.`, worn: false, n: h.potions }] : []), { name: 'Gold', note: t`Earned on adventures.`, worn: false, n: h.gold },
    ...Object.entries(count).map(([name, n]) => ({ name, note: t`Tell the narrator when you want to use it.`, worn: false, n: n > 1 ? n : 0 }))];
  const [name, pick] = useState(h.potions ? 'Healing potion' : things[0].name), one = things.find(x => x.name === name) || things[0];
  return <><h2>{t`${h.name}’s pack`}</h2><div class="worn"><Portrait hero={h} size={84} /><div><small>{t`In use`}</small>{things.filter(x => x.worn).map(x => <p key={x.name}>{t(x.name)}</p>)}</div></div>
    <div class="grid">{things.map(x => <button key={x.name} class="slot" aria-pressed={x === one} onClick={() => pick(x.name)}><ItemArt name={x.name} />{(x.n > 0 || x.name === 'Gold') && <em>{x.n}</em>}{x.worn && <i>✓</i>}<span>{t(x.name)}</span></button>)}</div>
    <div class="detail"><b>{t(one.name)}</b><p>{one.note}</p>{one.name === 'Healing potion' && <Button class="btn" disabled={!canDrink} act={() => act({ type: 'potion' })}>{t`Drink or give`}</Button>}</div></>;
}

export function Skills({ me }: { me: Seat }) {
  const s = me.sheet, keys = [...SKILL_KEYS].sort((a, b) => s.skills[b] - s.skills[a]), [open, pick] = useState(keys[0]);
  return <><h2>{t`${me.hero.name}’s skills`}</h2><p class="note">{t`The narrator picks the skill that fits what you do. The number is added to your d20.`}</p>
    <div class="lines">{keys.map(k => <button key={k} aria-pressed={k === open} onClick={() => pick(k)}><span><Term name={SKILLS[k][0]} />{s.trained.includes(k) && <small>{t`Trained`}</small>}{k === open && <small>{help(SKILL_HELP[k])}</small>}</span><strong>{signed(s.skills[k])}</strong></button>)}</div></>;
}

/** Fights have their own buttons for spells, so here a spell is cast only between fights. */
export function Spells({ me, cast, canCast }: { me: Seat; cast: (id: string) => Promise<unknown>; canCast: (id: string) => boolean }) {
  const s = me.sheet, all = [...s.cantrips, ...s.spells], [open, pick] = useState(all[0]), slots = me.slots.flatMap((n, i) => (s.slots[i] ? [t`level ${i + 1}, ${n} of ${s.slots[i]}`] : []));
  return <><h2>{t`${me.hero.name}’s spells`}</h2>{!all.length && <p class="note">{t`This hero does not use spells.`}</p>}{slots.length > 0 && <p class="note">{t`Spell slots`}: {slots.join('; ')}</p>}
    <div class="lines">{all.map(id => <button key={id} aria-pressed={id === open} onClick={() => pick(id)}><span><b>{SPELLS[id].name}</b><small>{SPELLS[id].level ? t`level ${SPELLS[id].level}` : t`Cantrip, as often as you like`}</small></span></button>)}</div>
    {open && <div class="detail"><b>{SPELLS[open].name}</b><p>{spellText(SPELLS[open])}</p>{canCast(open) && <Button class="btn" act={() => cast(open)}>{t`Cast ${SPELLS[open].name}`}</Button>}</div>}</>;
}

/** Everyone, under the place they are at. You cannot see how friends elsewhere are doing. */
export const Party = ({ g, turn }: { g: Game; turn?: string }) => <div class="party">{g.groups.map((x, i) => <Fragment key={x.heroes[0].id}>{g.groups.length > 1 && <h3>{g.adventure.places.find(p => p.id === x.place)?.name || t`Unknown`}{x.fighting && <small class="warn">{t`Fighting!`}</small>}</h3>}
  {i ? x.heroes.map(h => <div key={h.id} class="mate"><Portrait hero={h} size={48} /><div><b>{h.name}</b> <small>{h.player}</small><br /><small>{t`Out of sight`}</small></div></div>) : g.seats.map(s => <Mate key={s.id} s={s} on={turn === s.id} />)}</Fragment>)}</div>;
function Mate({ s: x, on }: { s: Seat; on: boolean }) {
  const st = states(x);
  return <div class={`mate ${x.hp <= 0 ? 'down' : ''} ${on ? 'turn' : ''}`}><Portrait hero={x.hero} size={48} /><div><b>{x.hero.name}</b> <small>{x.player}</small><br /><small>{x.dead ? t`Out of this adventure` : `${hpOf(x)}${x.temp ? ` +${x.temp}` : ''}, AC ${x.sheet.ac}, ${t`level ${x.hero.level}`}`}{st && `, ${st}`}</small><Bar hp={x.hp} max={x.sheet.hpMax} hero /></div></div>;
}
