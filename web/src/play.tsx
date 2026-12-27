import type { ComponentChildren } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import * as api from './api';
import type { Action, Entry, Foe, Game, Seat } from './api';
import { D20Art, FoeArt, MapView, Portrait } from './art';
import { MONSTERS, SKILLS, SKILL_KEYS, SPELLS, signed } from './rules';
import { t } from './text';
import { Button, askText, confirm, fail, go, menu, pickLook, purse, spellText, states, toHit, toast, type Choice } from './ui';

type Act = (a: Action) => Promise<unknown>;
const left = (n: number) => t`${n} left`;
const hpOf = (s: Seat) => t`${s.hp} of ${s.sheet.hpMax} HP`;

/** Who a kind spell, potion or ability is for. Null when the player backs out. */
async function chooseFriend(g: Game) {
  const list = g.seats.filter(s => !s.dead);
  return list.length === 1 ? list[0].id : menu(t`For whom?`, list.map(s => [s.id, s.hero.name, hpOf(s)]));
}

const Bar = ({ hp, max, hero }: { hp: number; max: number; hero?: boolean }) => <div class={`hp ${hero ? 'h' : ''} ${hp / max < 0.35 ? 'low' : ''}`}><i style={{ width: `${Math.max(0, Math.min(100, 100 * hp / max))}%` }} /></div>;

function LogEntry({ e, fresh }: { e: Entry; fresh: boolean }) {
  if (e.t === 'narration') return <p class="n">{e.text}</p>;
  if (e.t === 'say') return <p class="s"><b>{e.who}</b>{e.text}</p>;
  if (e.t !== 'roll') return <p class={`e ${e.t === 'error' ? 'bad' : e.tone || ''}`}>{t(e.text)}</p>;
  const result = !e.attack ? (e.ok ? t`Success` : t`Failure`) : !e.ok ? t`Miss` : (e.crit ? t`Critical hit` : t`Hit`) + (e.dmg != null ? `, ${t`${e.dmg} damage`}` : '');
  return <div class={`r ${e.ok ? '' : 'no'} ${e.crit ? 'crit' : ''} ${fresh ? 'new' : ''}`}><div class="die"><D20Art /><b>{e.pick}</b></div>
    <div><strong>{e.who}: {t(e.label)}</strong><small>{e.why}{e.rolls.length > 1 && ` (${e.adv > 0 ? t`advantage` : t`disadvantage`}: ${e.rolls.join(', ')})`}</small>{e.pick} {signed(e.bonus)} = <b>{e.total}</b> {!e.attack && t`against ${e.dc}`} <em>{result}</em></div></div>;
}

/** The story so far. Follows new text unless the player has scrolled up to read. */
function Log({ g, live, shown }: { g: Game; live: string; shown: boolean }) {
  const box = useRef<HTMLDivElement>(null), follow = useRef(true), opened = useRef(g.log.at(-1)?.id ?? 0);
  useLayoutEffect(() => { if (follow.current) box.current!.scrollTop = box.current!.scrollHeight; }, [g, live, shown]);
  return <div class="tale-log" ref={box} tabIndex={0} aria-label={t`Story`} onScroll={e => { const b = e.currentTarget; if (b.clientHeight) follow.current = b.scrollHeight - b.scrollTop - b.clientHeight < 140; }}>
    {g.log.map(e => <LogEntry key={e.id} e={e} fresh={e.id > opened.current} />)}{g.busy && <p key="live" class="n live" aria-label={live ? undefined : t`The narrator is thinking`}>{live}</p>}</div>;
}

function Party({ g, me }: { g: Game; me: Seat }) {
  const s = me.sheet, h = me.hero, slots = me.slots.flatMap((n, i) => (s.slots[i] ? [t`level ${i + 1}, ${n} of ${s.slots[i]}`] : []));
  return <><div class="party">{g.seats.map(x => { const q = x.sheet, st = states(x); return <div key={x.id} class={`mate ${x.hp <= 0 ? 'down' : ''} ${g.combat?.turn?.id === x.id ? 'turn' : ''}`}><Portrait hero={x.hero} size={48} /><div><b>{x.hero.name}</b> <small>{x.player}</small><br /><small>{x.dead ? t`Out of this adventure` : `${hpOf(x)}${x.temp ? ` +${x.temp}` : ''}, AC ${q.ac}, ${t`level ${x.hero.level}`}`}{st && `, ${st}`}</small><Bar hp={x.hp} max={q.hpMax} hero /></div></div>; })}</div>
    <div class="pack"><h3>{t`${h.name}’s pack`}</h3><p>{[...s.attacks.filter(a => a.id !== 'unarmed').map(a => a.name), s.armorName, ...h.items].map(x => t(x)).join(', ')}</p><p>{purse(h)}</p>{slots.length > 0 && <p>{t`Spell slots`}: {slots.join('; ')}</p>}
      <h3>{t`Best skills`}</h3><p>{[...SKILL_KEYS].sort((a, b) => s.skills[b] - s.skills[a]).slice(0, 7).map(k => `${t(SKILLS[k][0])} ${signed(s.skills[k])}`).join(', ')}</p></div></>;
}

/** Everything a hero can do on their turn in a fight. */
function Moves({ g, me, act }: { g: Game; me: Seat; act: Act }) {
  const turn = g.combat!.turn!, s = me.sheet, strike = turn.action > 0 || turn.attacks > 0;
  const Move = ({ a, name, note, off }: { a: Action; name: string; note: string; off: boolean }) => <Button disabled={off} act={() => act(a)}>{name}<small>{note}</small></Button>;
  const smite = me.hero.cls === 'paladin' && me.hero.level >= 2 && turn.bonus > 0 && me.slots.some(n => n > 0);
  return <div class="moves">
    {s.attacks.map(a => <Move key={a.id} a={{ type: 'attack', weapon: a.id }} name={t(a.name)} note={toHit(a)} off={!strike} />)}
    {smite && <Move a={{ type: 'attack', weapon: s.attacks[0].id, smite: true }} name="Divine Smite" note={t`Attack, then +2d8 on a hit`} off={!strike} />}
    {[...s.cantrips, ...s.spells].map(id => ({ id, sp: SPELLS[id] })).filter(({ sp }) => sp.kind !== 'story').map(({ id, sp }) => <Move key={id} a={{ type: 'cast', spell: id }} name={sp.name} note={`${sp.bonus ? t`Bonus.` : ''} ${spellText(sp)}`} off={!(sp.bonus ? turn.bonus : turn.action) || !me.castable.includes(id) || (sp.level > 0 && turn.cast && !me.free[id])} />)}
    {me.abilities.map(a => <Move key={a.id} a={{ type: 'ability', id: a.id }} name={t(a.name)} note={`${a.cost === 'free' ? '' : a.cost === 'bonus' ? t`Bonus.` : t`Action.`} ${t(a.note)}`} off={a.left <= 0 || (a.cost !== 'free' && !turn[a.cost])} />)}
    {me.hero.potions > 0 && <Move a={{ type: 'potion' }} name={t`Healing potion`} note={`${t`Bonus.`} ${left(me.hero.potions)}`} off={!turn.bonus} />}
    <Move a={{ type: 'dodge' }} name={t`Dodge`} note={t`Foes have a harder time`} off={!turn.action} /><Button class="end" act={() => act({ type: 'end' })}>{t`End turn`}</Button></div>;
}

function Fight({ g, me, foe, aim, act, children }: { g: Game; me: Seat; foe?: string; aim: (id: string) => void; act: Act; children: ComponentChildren }) {
  const { foes, turn } = g.combat!, mine = turn?.id === me.id, whose = g.seats.find(x => x.id === turn?.id);
  return <div class="fight"><div class="foes">{foes.map(f => { const out = !standing(f), st = states(f); return <button key={f.id} class="foe" aria-pressed={f.id === foe && !out} disabled={out} onClick={() => aim(f.id)}><FoeArt kind={MONSTERS[f.type].kind} /><br />{f.name}<Bar hp={f.hp} max={f.max} />{st && <small>{st}</small>}</button>; })}</div>
    <p class="status"><span>{me.hp <= 0 ? <><b>{t`You are down.`}</b> {t`Death saves roll on your turn.`}</> : mine ? <b>{t`Your turn`}</b> : t`Waiting for ${whose?.hero.name || t`the foes`}`}</span>
      {mine ? <span class="pips"><span class={turn!.action || turn!.attacks ? 'on' : ''}>{t`Action`}</span><span class={turn!.bonus ? 'on' : ''}>{t`Bonus action`}</span></span> : whose && whose !== me && !g.busy && <Button class="link" act={() => api.skip(g.code)}>{t`Skip their turn`}</Button>}</p>
    {mine && !g.busy && <Moves g={g} me={me} act={act} />}<div class="chips">{children}</div></div>;
}
const standing = (f: Foe) => f.hp > 0 && !f.fled;

export function Play({ code, user }: { code: string; user: api.User }) {
  const [g, setGame] = useState<Game>(), [live, setLive] = useState(''), [tab, setTab] = useState('story'), [aimed, aim] = useState<string>(), [line, setLine] = useState('');
  useEffect(() => {
    let away = false;
    return api.watch(code, {
      game: next => { setGame(next); if (!next.busy || next.log.at(-1)?.t === 'narration') setLive(''); }, speak: setLive,
      lost: forGood => { if (forGood) { toast('That game is not available to you.'); go('home'); } else away = true; },
      back: () => { if (away) { away = false; toast('Back at the table.'); } },
    });
  }, [code]);
  if (!g) return <p class="loading">…</p>;
  const me = g.seats.find(s => s.id === user.id); if (!me) { go('home'); return null; }
  const playing = g.status === 'playing', myTurn = g.combat?.turn?.id === me.id, foe = (g.combat?.foes.find(f => f.id === aimed && standing(f)) || g.combat?.foes.find(standing))?.id;

  const send: Act = async a => { if (!g.busy) await api.act(code, a); };
  const act: Act = async a => {
    const sp = a.type === 'cast' ? SPELLS[a.spell as string] : null;
    const kind = (sp && ['heal', 'ward'].includes(sp.kind) && !sp.party && !sp.self) || a.type === 'potion' || (a.type === 'ability' && ['layonhands', 'spark', 'inspire'].includes(a.id as string));
    const target = kind ? await chooseFriend(g) : foe;
    if (target !== null) await send({ ...a, target });
  };
  const say = async (text: string) => {
    if (!text.trim() || g.busy) return;
    setLine(''); try { await send({ type: 'say', text: text.trim() }); } catch (err) { setLine(now => now || text); fail(err); }
  };
  const rest = async () => {
    const s = me.sheet, done = g.rests || { short: 0, long: 0 }, items: Choice[] = [];
    if (me.hero.potions) items.push(['potion', t`Healing potion`, `2d4+2 HP. ${left(me.hero.potions)}`]);
    for (const id of s.spells) if (SPELLS[id].kind === 'heal') items.push(['cast:' + id, SPELLS[id].name, spellText(SPELLS[id]), !me.castable.includes(id)]);
    for (const a of me.abilities) if (['secondwind', 'layonhands', 'spark'].includes(a.id)) items.push(['ability:' + a.id, t(a.name), t(a.note), !a.left]);
    items.push(['rest:short', t`Short rest`, `${t`An hour. Some HP back.`} ${left(Math.max(0, 3 - done.short))}`, done.short >= 3], ['rest:long', t`Long rest`, `${t`A night. Everything back.`} ${left(Math.max(0, 2 - done.long))}`, done.long >= 2]);
    const [type, id] = (await menu(t`Heal and rest`, items))?.split(':') ?? [];
    if (type === 'rest') await send({ type, kind: id }); else if (type) await act(type === 'cast' ? { type, spell: id } : { type, id });
  };
  const stories = [...me.sheet.cantrips, ...me.sheet.spells].filter(i => ['story', 'control'].includes(SPELLS[i].kind) || SPELLS[i].effect === 'magearmor');
  const cast = async () => {
    const id = await menu(t`Cast a spell`, stories.map(i => [i, SPELLS[i].name, spellText(SPELLS[i]), !me.castable.includes(i)])); if (!id) return;
    const text = SPELLS[id].kind === 'ward' ? '' : await askText(t`Cast ${SPELLS[id].name}`, t`What for?`, t`Cast`);
    if (text !== null) await send({ type: 'cast', spell: id, text });
  };
  const copy = async () => { await navigator.clipboard?.writeText(code).catch(() => {}); toast(t`Friends can join with the code ${code}.`); };
  const options = async () => {
    const shared = g.seats.length > 1, choice = await menu(g.title, [['copy', t`Invite friends`, t`They join with code ${code}`], ['look', t`Choose a look`, t`Changes only your own screen`], ['leave', t`Leave this adventure`, shared ? t`The party goes on without you` : t`Deletes this story. Your hero is kept`]]);
    if (choice === 'copy') await copy();
    if (choice === 'look') await pickLook();
    if (choice === 'leave' && await confirm(t`Leave this adventure?`, `${shared ? t`Your friends keep playing.` : t`This story will be deleted.`} ${t`Your hero keeps all experience, gold and items.`}`, t`Leave`)) { await api.leave(code); go('home'); }
  };

  const retry = g.stuck && !g.busy && <Button class="on" act={() => send({ type: 'retry' })}>{t`Ask the narrator again`}</Button>;
  const inspiration = me.inspiration && <Button class={me.armed ? 'on' : ''} disabled={g.busy} act={() => send({ type: 'inspiration' })}>{me.armed ? t`Inspiration ready` : t`Use inspiration`}</Button>;
  return <div class="play" data-tab={tab}>
    <header class="bar"><button aria-label={t`Leave the table and go back`} onClick={() => go('home')}>{t`Back`}</button><h1>{g.title}</h1><Button class="code" title={t`Copy the join code`} act={copy}>{code}</Button><Button act={options}>{t`Menu`}</Button></header>
    <nav class="tabs">{[['story', t`Story`], ['map', t`Map`], ['hero', t`Party`]].map(([k, name]) => <button key={k} aria-pressed={k === tab} onClick={() => setTab(k)}>{name}</button>)}</nav>
    <Log g={g} live={live} shown={tab === 'story'} />
    <aside class="side"><div class="only-map"><MapView g={g} canMove={!g.busy && !g.combat && playing && me.hp > 0} onMove={place => { setTab('story'); send({ type: 'move', place }).catch(fail); }} /><p class="pack">{t(g.adventure.goal)}</p></div><div class="only-hero"><Party g={g} me={me} /></div></aside>
    <div class="dock">{!playing ? <div class="over"><h2>{g.status === 'won' ? t`Victory!` : t`The story ends`}</h2><p>{g.epilogue}</p><button class="btn" onClick={() => go('choose')}>{t`Choose another adventure`}</button></div>
      : g.combat ? <Fight g={g} me={me} foe={foe} aim={aim} act={act}>{retry}{myTurn && !g.busy && inspiration}</Fight>
      : <>{g.busy && <p class="status">{t`The narrator is speaking…`}</p>}<div class="chips">{retry}{g.options?.map(o => <button key={o} disabled={g.busy} onClick={() => say(o)}>{t(o)}</button>)}<Button disabled={g.busy} act={rest}>{t`Heal and rest`}</Button>{stories.length > 0 && <Button disabled={g.busy} act={cast}>{t`Cast a spell`}</Button>}{inspiration}</div></>}
      {playing && <form class="say" onSubmit={e => { e.preventDefault(); say(line); }}><textarea rows={1} maxLength={600} aria-label={t`What do you do?`} placeholder={myTurn ? t`Or try something clever` : t`What do you do?`} value={line} onInput={e => setLine(e.currentTarget.value)} onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing && matchMedia('(hover:hover)').matches) { e.preventDefault(); say(line); } }} /><button class="btn" disabled={g.busy || me.hp <= 0 || (!!g.combat && !myTurn)}>{t`Do it`}</button></form>}</div>
  </div>;
}
