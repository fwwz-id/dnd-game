// A fight on squares. The server says which squares, foes and areas are possible; this only shows them and asks.
import { useEffect, useMemo, useState } from 'preact/hooks';
import type { Action, Area, Foe, Game, Seat } from './api';
import { FoeArt, Ground, Icon, Portrait, Standing } from './art';
import { COLS } from './board';
import { Bar, left, powerName, type Act } from './menus';
import { MONSTERS, SPELLS, forFights } from './rules';
import { t } from './text';
import { Button, harm, spellText, states, toast } from './ui';

/** What the player is doing: walking unless they picked something to use. */
type Mode = { is: 'walk'; to?: number } | { is: 'attack' | 'spells' | 'powers' | 'words' } | { is: 'aim'; key: string; name: string; note: string; act: Action; roll?: boolean; range: number } | { is: 'area'; key: string; name: string; act: Action; pick: number };
const WALK: Mode = { is: 'walk' };
const standing = (f: Foe) => f.hp > 0 && !f.fled;
const apart = (a: number, b: number) => Math.max(Math.abs(a % COLS - b % COLS), Math.abs(Math.floor(a / COLS) - Math.floor(b / COLS)));
const names = (list: string[]) => list.length < 2 ? list.join('') : list.slice(0, -1).join(', ') + t` and ` + list.at(-1);
const squares = (feet: number) => feet / 5;
/** 1.5 m a square, written the way the language does it. */
const metres = (n: number) => t`${Math.floor(n * 1.5)}${n % 2 ? t`.5` : ''} m`;

export function useFight(g: Game | undefined, me: Seat | undefined, act: Act, send: Act) {
  const [mode, setMode] = useState<Mode>(WALK), [aimed, aim] = useState<string>(), [begun, begin] = useState('');
  const c = g?.combat, turn = c?.turn, mine = !!turn && turn.id === me?.id, now = c ? `${c.round}:${c.at}` : '';
  useEffect(() => setMode(WALK), [now]);
  if (!g || !me || !c) return null;
  const foes = c.foes.filter(standing), aims = mode.is === 'aim' ? g.board?.aims[mode.key] || {} : null, areas = mode.is === 'area' ? g.board?.areas[mode.key] || [] : [];
  // Aim at the chosen foe, or at the first one in reach.
  const target = foes.find(f => f.id === aimed && (!aims || aims[f.id])) || (aims ? foes.find(f => aims[f.id]) : undefined);
  const area: Area | undefined = mode.is === 'area' ? areas[mode.pick % areas.length] : undefined;
  return { g, me, c, turn: mine ? turn : null, mode, setMode, foes, aims, areas, area, target, aim, act, send, begun: begun === now, begin: () => begin(now) };
}
/** A hero as they look now, which can be an animal. */
export function Shape({ s }: { s: Seat }) {
  const form = s.effects.find(e => e.id === 'form')?.src;
  return form ? <FoeArt kind={MONSTERS[form].kind} /> : <Standing hero={s.hero} off={s.hp <= 0} />;
}
type Fight = NonNullable<ReturnType<typeof useFight>>;

export function Board({ f }: { f: Fight }) {
  const { g, me, c, mode, area, aims, target } = f, art = useMemo(() => <Ground map={c.map} scene={c.scene} />, [c.map.join(), c.scene, document.documentElement.dataset.look]);
  const free = !!f.turn && !g.busy, reach = free && mode.is === 'walk' ? g.board?.reach || [] : [], goal = mode.is === 'walk' && reach.find(q => q.at === mode.to), here = c.spots[me.id];
  const at = (sq: number) => ({ left: `${sq % COLS * 12.5}%`, top: `${Math.floor(sq / COLS) * 10}%` });
  const middle = (sq: number) => `${sq % COLS + .5} ${Math.floor(sq / COLS) + .5}`;
  const near = mode.is === 'aim' && mode.range <= 6 ? c.map.flatMap((row, y) => [...row].flatMap((k, x) => { const sq = y * COLS + x; return !/[#A-Z]/.test(k) && apart(sq, here) <= mode.range && sq !== here ? [sq] : []; })) : [];
  const tapFoe = (id: string) => {
    f.aim(id); if (!free) return;
    if (mode.is === 'area') { const i = f.areas.findIndex(a => a.hits.includes(id)); if (i >= 0) f.setMode({ ...mode, pick: i }); return; }
    if (mode.is === 'aim') { if (!aims![id]) toast('That foe is out of reach.'); return; }
    if (!f.turn!.action && !f.turn!.attacks) return;
    const weapon = me.sheet.attacks.find(a => g.board?.aims[a.id]?.[id]);
    if (weapon) f.setMode(weaponMode(weapon)); else toast('That foe is out of reach.');
  };
  const heroes = g.seats.filter(s => !s.dead && c.spots[s.id] !== undefined);
  const steps = mode.is === 'area' && landing(mode.key);
  const thorns = new Set(Object.values(c.spikes || {}).flat());
  return <div class="board8">{art}
    {[...thorns].map(sq => <i key={sq} class="sq thorn" style={at(sq)}>✹</i>)}
    {[...new Set((c.fields || []).flatMap(z => z.cells))].map(sq => <i key={sq} class="sq zone" style={at(sq)} />)}
    {reach.map(q => <button key={q.at} class="sq go" style={at(q.at)} aria-label={t`Walk ${q.cost} squares`} onClick={() => { f.begin(); f.setMode({ is: 'walk', to: q.at }); }} />)}
    {near.map(sq => <i key={sq} class="sq reach" style={at(sq)} />)}
    {area?.cells.map(sq => <i key={sq} class={`sq ${steps ? 'goal' : 'area'}`} style={at(sq)} />)}
    {mode.is === 'area' && c.map.flatMap((_, y) => Array.from({ length: COLS }, (_, x) => y * COLS + x)).filter(sq => !area?.cells.includes(sq) && f.areas.some(a => a.cells.includes(sq))).map(sq => <button key={sq} class={`sq ${steps ? 'go' : ''}`} style={at(sq)} aria-label={t`Aim here`} onClick={() => f.setMode({ ...mode, pick: f.areas.findIndex(a => a.cells.includes(sq)) })} />)}
    {goal && <><svg class="way" viewBox="0 0 8 10" aria-hidden="true"><path d={`M${[here, ...goal.via].map(middle).join('L')}`} /></svg><i class="sq goal" style={at(goal.at)}><b>{goal.cost}</b></i></>}
    {f.foes.map(x => <button key={x.id} class={`tok bad ${target === x || area?.hits.includes(x.id) ? 'aim' : ''} ${aims && !aims[x.id] ? 'far' : ''}`} style={{ ...at(c.spots[x.id]), zIndex: Math.floor(c.spots[x.id] / COLS) + 2 }} onClick={() => tapFoe(x.id)} aria-label={t`${x.name}, ${x.hp} of ${x.max} HP`}><u /><FoeArt kind={MONSTERS[x.type].kind} /><Bar hp={x.hp} max={x.max} />{/\d+$/.test(x.name) && <em>{x.name.match(/\d+$/)![0]}</em>}</button>)}
    {heroes.map(s => <div key={s.id} class={`tok ok ${s.id === c.turn?.id ? 'me' : ''} ${area?.hits.includes(s.id) ? 'hurt' : ''} ${s.effects.some(e => e.id === 'hidden') ? 'far' : ''}`} style={{ ...at(c.spots[s.id]), zIndex: Math.floor(c.spots[s.id] / COLS) + 2 }}><u /><Shape s={s} /><Bar hp={s.hp} max={s.sheet.hpMax} hero /></div>)}</div>;
}

const weaponMode = (a: Seat['sheet']['attacks'][0], smite = '', spell = ''): Mode => ({ is: 'aim', key: a.id, name: smite || t(a.name), note: '', act: { type: 'attack', weapon: a.id, ...(smite && { smite: true, spell }) }, roll: true, range: a.range });
/** What bare hands can do in place of an attack. */
const GRIPS = [['grab', 'Grab', 'Hold a foe next to you. It cannot walk, and it hits others less often'], ['trip', 'Trip', 'A foe next to you falls down'], ['shove', 'Shove', 'Push a foe next to you back one square']];
/** Ways to be somewhere else at once, so the squares are where to land. */
const landing = (key: string) => key === 'blinksteps' || SPELLS[key.replace('again:', '')]?.kind === 'step';
const reachOf = (n: number) => n > 1 ? t`Reach ${n} squares.` : t`Reach 1 square.`;

function Card({ name, note, off, on, act }: { name: string; note: string; off?: string | boolean; on?: boolean; act: () => unknown }) {
  return <Button class={off ? 'off' : on ? 'on' : ''} act={() => off ? toast(off === true ? 'You cannot use that now.' : off) : act()}><b>{name}</b><small>{note}</small></Button>;
}

/** Everything a hero can do on their turn, one question at a time. */
export function Moves({ f, say, inspiration }: { f: Fight; say: preact.ComponentChildren; inspiration: preact.ComponentChildren }) {
  const { g, me, mode, setMode, target, aims, area } = f, turn = f.turn!, s = me.sheet, board = g.board, strike = turn.action > 0 || turn.attacks > 0, spent = 'You have used your action.';
  if (!board) return null;
  const back = <button class="btn plain" onClick={() => setMode(WALK)}>{t`Cancel`}</button>;
  const does = async (a: Action, act = f.act) => { await act(a); setMode(now => a.type === 'attack' && turn.attacks !== 1 && s.attacksPerTurn > 1 ? now : WALK); };
  const end = <Button class={turn.action || turn.steps ? 'btn plain' : 'btn'} act={() => f.send({ type: 'end' })}>{t`End turn`}</Button>;
  const fightSpells = [...s.cantrips, ...s.spells].map(id => ({ id, sp: SPELLS[id] })).filter(({ sp }) => forFights(sp));
  const basic = ['free', 'dash', 'disengage', 'dodge', 'help', 'hide'], by = Object.fromEntries(me.abilities.map(a => [a.id, a])), powers = me.abilities.filter(a => !basic.includes(a.id));
  const has = (effect: string) => me.effects.some(e => e.id === effect), quick = by['meta:quickened']?.on;
  const cost = (a: { cost: string }) => a.cost === 'free' ? '' : a.cost === 'bonus' ? t`Bonus.` : t`Action.`;
  const why = (a: Seat['abilities'][0]) => a.left <= 0 ? 'Used up. Rest to get it back.' : a.cost === 'action' && !turn.action ? spent : a.cost === 'bonus' && !turn.bonus ? 'You have used your bonus action.' : a.off;

  /** Why a spell cannot be cast now. */
  const barred = (id: string, bonus?: boolean) => has('rage') ? 'You are too angry to cast spells.' : has('form') && !(me.hero.cls === 'druid' && me.hero.level >= 18) ? 'Animals cannot cast spells. Return to your own shape first.' : !me.castable.includes(id) ? 'No spell slots left. Rest to get them back.' : bonus && !turn.bonus ? 'You have used your bonus action.' : !bonus && !turn.action ? spent : !bonus && turn.surged ? 'Your extra action is not for magic.' : SPELLS[id].level > 0 && turn.cast && !me.free[id] ? 'Only one spell slot per turn.' : SPELLS[id].effect === 'stable' && !g.seats.some(x => !x.dead && x.hp <= 0) ? 'That friend is not dying.' : '';

  if (mode.is === 'attack') {
    const smite = me.hero.cls === 'paladin' && me.hero.level >= 2 && turn.bonus > 0 && (me.uses.smite > 0 || me.slots.some(n => n > 0)), blade = s.attacks.find(a => !a.ranged);
    return <><div class="arms">{s.attacks.map(a => <Card key={a.id} name={t(a.name)} note={`${reachOf(a.range)} ${harm(a)}`} act={() => setMode(weaponMode(a))} />)}
      {smite && blade && <Card name="Divine Smite" note={t`Attack, then +2d8 on a hit`} act={() => setMode(weaponMode(blade, 'Divine Smite'))} />}
      {s.spells.filter(id => SPELLS[id].kind === 'smite').map(id => { const a = id === 'ensnaring-strike' ? s.attacks[0] : blade; return a && <Card key={id} name={SPELLS[id].name} note={`${t(a.name)}. ${t(SPELLS[id].text)}`} off={barred(id, true)} act={() => setMode(weaponMode(a, SPELLS[id].name, id))} />; })}
      {!has('form') && GRIPS.map(([id, name, note]) => <Card key={id} name={t(name)} note={t(note)} act={() => setMode({ is: 'aim', key: id, name: t(name), note: t(note), act: { type: 'attack', weapon: id }, range: 1 })} />)}</div><div class="yes">{back}</div></>;
  }
  if (mode.is === 'spells') return <><div class="arms">{fightSpells.map(({ id, sp }) => {
    const bonus = sp.bonus || (quick && !turn.cast), off = barred(id, bonus);
    const n = squares(sp.range || 0), cast = { type: 'cast', spell: id };
    return <Card key={id} name={sp.name} note={`${bonus ? t`Bonus.` : ''} ${n && sp.range! < 150 ? reachOf(n) : ''} ${spellText(sp)}`.trim()} off={off} act={() => ['heal', 'ward', 'time'].includes(sp.kind) ? does(cast) : setMode(sp.area ? { is: 'area', key: id, name: sp.name, act: cast, pick: 0 } : { is: 'aim', key: id, name: sp.name, note: t(sp.text), act: cast, roll: sp.kind === 'attack', range: n })} />;
  })}</div><div class="yes">{back}</div></>;
  if (mode.is === 'powers') return <><div class="arms">{inspiration}{powers.map(a => <Card key={a.id} name={powerName(a)} note={`${cost(a)} ${t(a.note)}${a.id.startsWith('react:') ? `. ${a.on ? t`Now: on` : t`Now: off`}` : ''}`.trim()} on={a.on} off={why(a)} act={() => board.areas[a.id] !== undefined ? setMode({ is: 'area', key: a.id, name: t(a.name), act: { type: 'ability', id: a.id }, pick: 0 }) : does({ type: 'ability', id: a.id, ...(target && { target: target.id }) })} />)}</div><div class="yes">{back}</div></>;
  if (mode.is === 'words') return <>{say}<div class="yes">{back}</div></>;

  if (mode.is === 'aim') {
    const a = target && aims?.[target.id];
    return <><p class="tip8"><b>{target ? `${target.name}. ` : ''}</b>{!a ? t`No foe is in reach. Move closer first.` : <>{mode.roll ? t`${mode.name} hits on ${a.need!} or more on the die.` : `${mode.name}. ${mode.note}`}{mode.roll && a.adv ? ` ${a.adv > 0 ? t`Two dice, the higher one counts` : t`Two dice, the lower one counts`}.` : ''}{mode.roll && a.cover! > 0 ? ` ${t`Something is in the way, so it is harder.`}` : ''}{states(target!) && ` (${states(target!)})`}</>}</p>
      <div class="yes">{a && <Button class="btn" act={() => does({ ...mode.act, target: target!.id }, f.send)}>{mode.act.type === 'attack' && mode.roll ? t`Attack ${target!.name}` : mode.act.type === 'attack' ? `${mode.name}: ${target!.name}` : t`Cast on ${target!.name}`}</Button>}{back}</div></>;
  }
  if (mode.is === 'area') {
    const foes = f.foes.filter(x => area?.hits.includes(x.id)), spell = SPELLS[mode.key.replace('again:', '')], step = landing(mode.key), friends = step || mode.key === 'land' || ['control', 'push'].includes(spell?.kind) ? [] : g.seats.filter(x => x.hp > 0 && area?.hits.includes(x.id));
    return <><p class="tip8"><b>{mode.name}.</b> {step ? t`Tap a blue square to go there.` : area ? t`Hits ${names(foes.map(x => x.name))}.` : t`No foe is in reach. Move closer first.`}</p>
      {friends.length > 0 && <p class="warn">{friends.some(x => x === me) && friends.length === 1 ? t`Careful, it hits you too!` : t`Careful, it hits ${names(friends.map(x => x.hero.name))} too!`}</p>}
      <div class="yes">{area && <Button class="btn" act={() => does({ ...mode.act, at: area.at }, f.send)}>{t`Use it`}</Button>}{f.areas.length > 1 && !step && <button class="btn plain" onClick={() => setMode({ ...mode, pick: (mode.pick + 1) % f.areas.length })}>{t`Aim elsewhere`}</button>}{back}</div></>;
  }

  const goal = board.reach.find(q => mode.is === 'walk' && q.at === mode.to), risk = goal?.risk?.map(id => f.c.foes.find(x => x.id === id)!.name), walk = () => does({ type: 'walk', at: goal!.at }, f.send), slip = by.disengage;
  const Do = ({ of, name, note, off, act }: { of: Parameters<typeof Icon>[0]['of']; name: string; note: string; off?: string | false; act: () => unknown }) => <Button class={off ? 'off' : ''} act={() => off ? toast(off) : act()}><Icon of={of} /><b>{name}</b><small>{note}</small></Button>;
  const Basic = ({ id }: { id: string }) => by[id] ? <Do of={id as 'dash'} name={t(by[id].name)} note={`${cost(by[id])} ${t(by[id].note)}`} off={why(by[id])} act={() => does({ type: 'ability', id, ...(id === 'help' && target && apart(f.c.spots[target.id], f.c.spots[me.id]) <= 1 && { target: target.id }) }, f.send)} /> : null;
  return <>{risk ? <><p class="warn">{t`If you go, ${names(risk)} may hit you once.`}</p>
      <div class="yes">{slip && !why(slip) && <Button class="btn" act={async () => { await f.send({ type: 'ability', id: 'disengage' }); }}>{t`Slip away`} <small>({slip.cost === 'bonus' ? t`Bonus` : t`Action`})</small></Button>}<Button class="btn plain" act={walk}>{t`Go anyway`}</Button></div></>
    : <><p class="tip8">{goal ? <><b>{t`Walk ${goal.cost} squares`}</b> ({metres(goal.cost)}), {t`${turn.steps - goal.cost} left`}.{goal.cost > goal.via.length && ` ${t`Rough ground takes 2 steps.`}`}{goal.via.some(sq => Object.values(f.c.spikes || {}).some(cells => cells.includes(sq))) && <b> {t`The thorns there will hurt you!`}</b>}</> : by.free ? t`You cannot walk until you break free.` : turn.steps ? t`Tap a blue square to walk, or pick what to do.` : t`You have no steps left. Pick what to do, or end your turn.`}</p>
      <div class="yes">{goal && <Button class="btn" act={walk}>{t`Walk here`}</Button>}{end}</div></>}
    <div class="act8"><Do of="hit" name={t`Attack`} note={names(s.attacks.map(a => t(a.name)))} off={!strike && spent} act={() => setMode({ is: 'attack' })} />
      {fightSpells.length > 0 && <Do of="spells" name={t`Spells`} note={t`${fightSpells.length} you can use in a fight`} act={() => setMode({ is: 'spells' })} />}
      {(powers.length > 0 || inspiration) && <Do of="skills" name={t`Powers`} note={names(powers.slice(0, 2).map(powerName))} act={() => setMode({ is: 'powers' })} />}
      {basic.map(id => <Basic key={id} id={id} />)}
      {me.hero.potions > 0 && <Do of="potion" name={t`Potion`} note={`${t`Bonus.`} ${left(me.hero.potions)}`} off={!turn.bonus && 'You have used your bonus action.'} act={() => does({ type: 'potion' })} />}
      <Do of="words" name={t`Something else`} note={t`Say it in your own words`} act={() => setMode({ is: 'words' })} /></div></>;
}

type Who = { id: string; name: string; hp: number; max: number; now: string; seat?: Seat; foe?: Foe };
/** Everyone in the order they act, starting with who acts now. */
const inOrder = (g: Game): Who[] => {
  const c = g.combat!, i = Math.max(0, c.at);
  return [...c.order.slice(i), ...c.order.slice(0, i)].flatMap((o): Who[] => {
    const s = o.hero && g.seats.find(x => x.id === o.id && !x.dead), x = !o.hero && c.foes.find(f => f.id === o.id && standing(f));
    return s ? [{ id: o.id, name: s.hero.name, hp: s.hp, max: s.sheet.hpMax, now: states(s), seat: s }] : x ? [{ id: o.id, name: x.name, hp: x.hp, max: x.max, now: states(x), foe: x }] : [];
  });
};
const Face = ({ who, size }: { who: Who; size: number }) => who.seat ? <Portrait hero={who.seat.hero} size={size} /> : <span class="face" style={{ width: `${size}px`, height: `${Math.round(size * 7 / 6)}px` }}><FoeArt kind={MONSTERS[who.foe!.type].kind} /></span>;
export const OrderLine = ({ g }: { g: Game }) => <span class="line order">{inOrder(g).map((w, i) => <span key={w.id + i} class={w.id === g.combat!.turn?.id ? 'now' : ''}><Face who={w} size={26} /></span>)}</span>;
export const OrderList = ({ g }: { g: Game }) => <div class="party"><h3>{t`Turn order`}</h3>{inOrder(g).map((w, i) => <div key={w.id + i} class={`mate ${w.id === g.combat!.turn?.id ? 'turn' : ''}`}><Face who={w} size={40} /><div><b>{w.name}</b>{w.now && <small> {w.now}</small>}<Bar hp={w.hp} max={w.max} hero={!!w.seat} /></div></div>)}</div>;
export const Pips = ({ turn }: { turn: NonNullable<Fight['turn']> }) => <span class="pips"><span class={turn.steps ? 'on' : ''}>{t`${turn.steps} squares`}</span><span class={turn.action || turn.attacks ? 'on' : ''}>{t`Action`}</span><span class={turn.bonus ? 'on' : ''}>{t`Bonus`}</span></span>;
