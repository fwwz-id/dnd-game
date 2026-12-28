// The pages behind the menu bar at the bottom of a game: bag, skills, spells and party.
import { Fragment } from 'preact';
import { useState } from 'preact/hooks';
import type { Action, Game, Seat } from './api';
import { ItemArt, Portrait } from './art';
import { Choices } from './choices';
import { ARMOR, MONSTERS, SKILLS, SKILL_KEYS, SPELLS, WEAPONS, signed, type Kit, type Power, type Sheet, type Ware } from './rules';
import { SKILL_HELP, help, t } from './text';
import { Button, Term, spellText, states, toHit, toast } from './ui';

export type Act = (a: Action) => Promise<unknown>;
export const left = (n: number) => t`${n} left`;
export const hpOf = (s: Seat) => t`${s.hp} of ${s.sheet.hpMax} HP`;
export const Bar = ({ hp, max, hero }: { hp: number; max: number; hero?: boolean }) => <div class={`hp ${hero ? 'h' : ''} ${hp / max < 0.35 ? 'low' : ''}`}><i style={{ width: `${Math.max(0, Math.min(100, 100 * hp / max))}%` }} /></div>;

/** Animal shapes are named after the animal. */
export const powerName = (a: Power) => a.id.startsWith('form:') ? `Wild Shape: ${t(MONSTERS[a.id.slice(5)].name)}` : a.id.startsWith('react:') ? `${t`Reaction`}: ${SPELLS[a.id.slice(6)].name}` : t(a.name);

/** Gear sells for half its price. */
const pays = (id: string) => Math.floor(((WEAPONS[id] || ARMOR[id])?.cost || 0) / 2);

type Thing = { name: string; kind: 'gear' | 'potion' | 'gold' | 'item'; note: string; n: number; kit?: Kit };
/** What a piece of gear does, in words and numbers. */
function gearNote(k: Kit, s: Sheet) {
  const attack = s.attacks.find(a => a.id === k.id), a = ARMOR[k.id], w = WEAPONS[k.id];
  const ways = w && [w.two && t`Needs both hands`, w.reach && t`Hits two squares away`, w.range && t`Reach ${w.range / 5} squares.`.replace(/\.$/, ''), w.finesse && t`Works with Dexterity too`, w.light && t`Light, so good as a second weapon`].filter(Boolean);
  const does = w ? [attack ? toHit(attack) : t`${w.dmg} ${t(w.type)} damage`, ...ways].join('. ') : !a ? '' : a.kind === 'shield' ? t`+2 armor class, but it takes up one hand` : a.maxDex === 0 ? t`Armor class ${a.base!}` : t`Armor class ${a.base!}, and your Dexterity adds to it`;
  return [does && does + '.', k.off && t(k.off), k.note && t(k.note)].filter(Boolean).join(' ');
}

/** `use` tells the narrator, `give` asks for whom. Both are missing while they are not possible. */
export function Bag({ me, act, canDrink, ready, use, give, shop }: { me: Seat; shop?: Ware[] | null; act: Act; canDrink: boolean; /** The hero can handle things now. */ ready: boolean; use?: (a: { item: string }) => Promise<unknown>; give?: (a: { kind?: string; item?: string }, name: string) => Promise<unknown> }) {
  const { sheet: s, hero: h } = me, things: Thing[] = [];
  const add = (x: Thing) => { const same = things.find(y => y.name === x.name && y.kind === x.kind); if (!same) things.push(x); else { same.n++; if (x.kit?.on) same.kit = x.kit; } };
  for (const k of s.kit) add({ name: k.name, kind: 'gear', note: gearNote(k, s), n: 1, kit: k });
  if (h.potions) add({ name: 'Healing potion', kind: 'potion', note: t`Gives back 2d4+2 hit points. Costs a bonus action in a fight.`, n: h.potions });
  add({ name: 'Gold', kind: 'gold', note: t`Earned on adventures.`, n: h.gold });
  for (const i of h.items) add({ name: i, kind: 'item', note: '', n: 1 });
  const id = (x: Thing) => x.kind + x.name, [open, pick] = useState(h.potions ? 'potionHealing potion' : id(things[0])), one = things.find(x => id(x) === open) || things[0], k = one.kit;
  const wear = k && !!ARMOR[k.id], equip = k && (wear ? k.on || !k.off : !k.on && !k.off);
  return <><h2>{t`${h.name}’s pack`}</h2><div class="worn"><Portrait hero={h} size={84} /><div><small>{t`In use`}</small>{things.filter(x => x.kit?.on).map(x => <p key={x.name}>{t(x.name)}</p>)}<p>{t`Armor class ${s.ac}`}</p></div></div>
    <div class="grid">{things.map(x => <button key={id(x)} class="slot" aria-pressed={x === one} onClick={() => pick(id(x))}><ItemArt name={x.kit ? (WEAPONS[x.kit.id] || ARMOR[x.kit.id]).name : x.name} />{(x.n > 1 || x.kind === 'potion' || x.kind === 'gold') && <em>{x.n}</em>}{x.kit?.on && <i>✓</i>}<span>{t(x.name)}</span></button>)}</div>
    <div class="detail"><b>{t(one.name)}</b>{one.note && <p>{one.note}</p>}<div class="row">
      {one.kind === 'potion' && <Button class="btn" disabled={!canDrink} act={() => act({ type: 'potion' })}>{t`Drink, or feed it to a friend`}</Button>}
      {equip && <Button class="btn" disabled={!ready} act={() => act({ type: 'equip', item: one.name })}>{!wear ? t`Hold this` : k.on ? t`Take off` : t`Put on`}</Button>}
      {one.kind === 'item' && <Button class="btn" disabled={!use} act={() => use!({ item: one.name })}>{t`Use it`}</Button>}
      {k?.id !== 'unarmed' && !(one.kind === 'gold' && !h.gold) && <Button class="btn plain" disabled={!give} act={() => give!(one.kind === 'potion' || one.kind === 'gold' ? { kind: one.kind } : { item: one.name }, t(one.name))}>{t`Give to a friend`}</Button>}
      {shop && k && pays(k.id) > 0 && <Button class="btn plain" disabled={!ready} act={() => act({ type: 'sell', item: one.name })}>{t`Sell for ${pays(k.id)} gold`}</Button>}</div></div>
    {shop && <><h3>{t`Shop`}</h3><p class="note">{t`You have ${h.gold} gold. What suits you best comes first.`}</p><div class="arms">
      {[{ id: 'potion', name: 'Healing potion', price: 50, note: '' }, ...shop].map(w => <Button key={w.id} class={w.price > h.gold ? 'off' : ''} disabled={!ready} act={() => w.price > h.gold ? toast('You do not have that much gold.') : act({ type: 'buy', item: w.id })}><b>{t(w.name)}: {t`${w.price} gold`}</b><small>{w.id === 'potion' ? t`Gives back 2d4+2 hit points. Costs a bonus action in a fight.` : gearNote(w as Ware, s)}</small></Button>)}</div></>}</>;
}

export function Skills({ me, use, act }: { me: Seat; use?: (a: { skill: string }) => Promise<unknown>; /** Only between fights, which have their own buttons for powers. */ act?: Act }) {
  const s = me.sheet, keys = [...SKILL_KEYS].sort((a, b) => s.skills[b] - s.skills[a]), [open, pick] = useState(keys[0]);
  const fresh = me.choices.some(d => d.new && d.open), choices = <Choices list={me.choices} choose={act && ((id, picks) => act({ type: 'choose', id, picks }))} />;
  return <>{fresh && choices}{act && me.abilities.length > 0 && <><h2>{t`Powers`}</h2><div class="arms">{me.abilities.map(a => <Button key={a.id} class={!a.left || a.off ? 'off' : a.on ? 'on' : ''} disabled={!a.left} act={() => a.off ? toast(a.off) : act({ type: 'ability', id: a.id })}><b>{powerName(a)}</b><small>{t(a.note)}. {a.id.startsWith('react:') ? (a.on ? t`Now: on` : t`Now: off`) : left(a.left)}</small></Button>)}</div></>}
    <h2>{t`${me.hero.name}’s skills`}</h2><p class="note">{t`Pick a skill to use it, or just say what you do and the narrator picks one. The number is added to your d20.`}</p>
    <div class="lines">{keys.map(k => <Fragment key={k}><button aria-pressed={k === open} onClick={() => pick(k)}><span><Term name={SKILLS[k][0]} />{s.trained.includes(k) && <small>{t`Trained`}</small>}{k === open && <small>{help(SKILL_HELP[k])}</small>}</span><strong>{signed(s.skills[k])}</strong></button>{k === open && <Button class="btn" disabled={!use} act={() => use!({ skill: k })}>{t`Use ${t(SKILLS[k][0])}`}</Button>}</Fragment>)}</div>
    {!fresh && choices}</>;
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
