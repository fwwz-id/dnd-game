import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import * as api from './api';
import type { Action, Entry, Game, Seat } from './api';
import { Backdrop, D20Art, Icon, MapView, Portrait } from './art';
import { Board, Moves, OrderLine, OrderList, Pips, Shape, useFight } from './fight';
import { Bag, Party, Skills, Spells, hpOf, left, type Act } from './menus';
import { SKILLS, SPELLS, signed } from './rules';
import { Away, DayBar, Groups, TripCard, Waiting, clock } from './split';
import { t } from './text';
import { Button, askText, confirm, fail, go, keep, menu, pickLook, spellText, toast, type Choice } from './ui';

/** Who a kind spell, potion or ability is for. Null when the player backs out. */
async function chooseFriend(g: Game, me: Seat, touch: boolean) {
  const list = g.seats.filter(s => !s.dead && (s === me || !touch || !g.combat || g.board?.near?.includes(s.id)));
  return list.length === 1 ? list[0].id : menu(t`For whom?`, list.map(s => [s.id, s.hero.name, hpOf(s)]));
}

type Roll = Extract<Entry, { t: 'roll' }>;
const outcome = (e: Roll) => !e.attack ? (e.ok ? t`Success` : t`Failure`) : !e.ok ? t`Miss` : (e.crit ? t`Critical hit` : t`Hit`) + (e.dmg != null ? `, ${t`${e.dmg} damage`}` : '');

function LogEntry({ e, fresh }: { e: Entry; fresh: boolean }) {
  if (e.t === 'narration') return <p class="n">{e.text}</p>;
  if (e.t === 'say') return <p class="s"><b>{e.who}</b>{e.with && <i>{t(e.with)}{e.text && ': '}</i>}{e.text}</p>;
  if (e.t !== 'roll') return <p class={`e ${e.t === 'error' ? 'bad' : e.tone || ''}`}>{e.with ? e.text.replace(e.with, () => t(e.with!)) : t(e.text)}</p>;
  return <div class={`r ${e.ok ? '' : 'no'} ${e.crit ? 'crit' : ''} ${fresh ? 'new' : ''}`}><div class="die"><D20Art /><b>{e.pick}</b></div>
    <div><strong>{e.who}: {t(e.label)}</strong><small>{e.why}{e.rolls.length > 1 && ` (${e.adv > 0 ? t`advantage` : t`disadvantage`}: ${e.rolls.join(', ')})`}</small>{e.pick} {signed(e.bonus)} = <b>{e.total}</b> {!e.attack && t`against ${e.dc}`} <em>{outcome(e)}</em></div></div>;
}

/** The story so far. Follows new text until the player scrolls up to read, and again once they are back at the end. */
function Log({ g, live, shown }: { g: Game; live: string; shown: boolean }) {
  const box = useRef<HTMLDivElement>(null), last = useRef(0), opened = useRef(g.log.at(-1)?.id ?? 0), [follow, setFollow] = useState(true);
  useLayoutEffect(() => { const b = box.current!; if (follow) { b.scrollTop = b.scrollHeight; last.current = b.scrollTop; } }, [g, live, shown, follow]);
  // While following, the browser must not shift the text by itself: that looks like the player scrolling up.
  return <div class="tale-log" ref={box} style={{ overflowAnchor: follow ? 'none' : 'auto' }} tabIndex={0} aria-label={t`Story`} onScroll={e => {
    const b = e.currentTarget, gap = b.scrollHeight - b.scrollTop - b.clientHeight; if (!b.clientHeight) return;
    const up = b.scrollTop < last.current;
    if (gap < (up ? 2 : 40)) setFollow(true); else if (up) setFollow(false);
    last.current = b.scrollTop;
  }}>
    {g.log.map(e => <LogEntry key={e.id} e={e} fresh={e.id > opened.current} />)}{g.busy && <p key="live" class="n live" aria-label={live ? undefined : t`The narrator is thinking`}>{live}</p>}</div>;
}

/** Whose turn it is, and what they have left. Outside a fight it is hidden while anyone may act. */
function TurnBar({ g, me, turn }: { g: Game; me: Seat; turn?: string }) {
  const mine = turn === me.id, whose = g.seats.find(x => x.id === turn), c = g.combat?.turn, rolling = g.roll && g.seats.find(x => x.id === g.roll!.id);
  if (!g.combat && !g.turn) return null;
  return <div class={`turnbar ${mine ? 'mine' : ''}`} role="status">{g.combat ? <OrderLine g={g} /> : <span class="line">{g.seats.map(s => <span key={s.id} class={s.id === turn ? 'now' : ''}><Portrait hero={s.hero} size={28} /></span>)}</span>}
    <b>{rolling && rolling !== me ? t`${rolling.hero.name} is rolling the dice` : mine ? t`Your turn` : whose ? t`${whose.hero.name}’s turn` : t`The foes’ turn`}</b>
    {mine && c ? <Pips turn={c} /> : mine ? <span class="pips"><span class="on">{t`${g.turn!.action} action`}</span></span> : null}
    {mine && c ? null : mine ? <Button disabled={g.busy} act={() => api.act(g.code, { type: 'end' })}>{t`End turn`}</Button>
      : whose && !g.busy && <Button act={() => api.skip(g.code)}>{t`Skip their turn`}</Button>}</div>;
}

/** A die the player rolls with their own finger. The server decides the number. */
function Dice({ g, me }: { g: Game; me: Seat }) {
  const [thrown, setThrown] = useState<number>(), asked = g.roll?.id === me.id ? g.roll : null;
  const done = thrown === undefined ? undefined : g.log.find((e): e is Roll => e.t === 'roll' && e.id > thrown);
  const roll = async () => { setThrown(g.log.at(-1)?.id ?? 0); try { await api.act(g.code, { type: 'roll' }); } catch (err) { setThrown(undefined); fail(err); } };
  // The server rolls by itself after a while, so a late tap must not leave the player waiting.
  useEffect(() => { if (thrown !== undefined && !done && !g.roll && !g.busy) setThrown(undefined); }, [thrown, done, g.roll, g.busy]);
  const e = done || asked; if (!e) return null;
  const need = !done && asked!.dc !== undefined ? Math.min(20, Math.max(1, asked!.dc - asked!.bonus)) : 0;
  return <div class="veil"><div class={`throw ${done ? (done.crit ? 'crit' : done.ok ? 'yes' : 'no') : ''}`} role="dialog" aria-modal="true" aria-label={t(e.label)}><h2>{t(e.label)}</h2>{e.why && <p>{e.why}</p>}
    <div class={`die ${done ? 'new' : thrown !== undefined ? 'spin' : ''}`} key={done ? 'done' : 'wait'}><D20Art /><b>{done ? done.pick : '?'}</b></div>
    {done ? <><p>{done.pick} {signed(done.bonus)} = <b>{done.total}</b> {!done.attack && t`against ${done.dc}`}</p><strong>{outcome(done)}</strong><button key="next" class="btn" autofocus onClick={() => setThrown(undefined)}>{t`Continue`}</button></>
      : <><p>{need ? t`You need ${need} or more on the die` : t`${signed(asked!.bonus)} is added to the die`}{asked!.adv !== 0 && <><br />{asked!.adv > 0 ? t`Two dice, the higher one counts` : t`Two dice, the lower one counts`}</>}</p><Button key="roll" class="btn" disabled={thrown !== undefined} act={roll}>{t`Roll the die`}</Button></>}</div></div>;
}

export function Play({ code, user }: { code: string; user: api.User }) {
  const [peeked, setPeek] = useState(0), [to, setTo] = useState<string>(), [g, setGame] = useState<Game>(), [live, setLive] = useState(''), [tab, setTab] = useState('story'), [manual, setManual] = useState(keep.get<boolean>('manual') ?? true), [tall, setTall] = useState(false), [line, setLine] = useState('');
  useEffect(() => {
    let away = false;
    return api.watch(code, {
      game: next => { setGame(next); setLive(''); }, speak: setLive,
      lost: forGood => { if (forGood) { toast('That game is not available to you.'); go('home'); } else away = true; },
      back: () => { if (away) { away = false; toast('Back at the table.'); } },
    });
  }, [code]);
  const mySeat = g?.seats.find(s => s.id === user.id), stale = mySeat?.manual !== undefined && mySeat.manual !== manual;
  // The choice lives in the browser; the server only needs to know whether to wait. It refuses while busy, so ask again after.
  useEffect(() => { if (g && !g.busy && stale) api.act(code, { type: 'dice', manual }).catch(() => {}); }, [stale, g?.busy]);
  const send: Act = async a => { if (g && !g.busy) await api.act(code, a); };
  const act: Act = async a => {
    const sp = a.type === 'cast' ? SPELLS[a.spell as string] : null, id = a.id as string;
    const kind = (sp && ['heal', 'ward'].includes(sp.kind) && !sp.party && !sp.self) || a.type === 'potion' || (a.type === 'ability' && ['layonhands', 'spark', 'inspire'].includes(id));
    const target = kind ? await chooseFriend(g!, mySeat!, a.type === 'potion' || id === 'layonhands' || sp?.range === 5) : a.target;
    if (target !== null) await send({ ...a, target });
  };
  const f = useFight(g, mySeat, act, send);
  if (!g) return <p class="loading">…</p>;
  const peek = peeked < g.groups.length ? peeked : 0; // they may have met since
  const me = mySeat; if (!me) { go('home'); return null; }
  const playing = g.status === 'playing', turn = playing ? (g.combat ? g.combat.turn : g.turn)?.id : undefined, myTurn = turn === me.id, free = !g.busy && me.hp > 0 && (myTurn || (!g.combat && !g.turn));

  const say = async (text: string) => {
    if (!text.trim() || g.busy) return;
    setLine(''); try { await send({ type: 'say', text: text.trim() }); } catch (err) { setLine(now => now || text); fail(err); }
  };
  const rest = async () => {
    const s = me.sheet, done = g.rests || { short: 0, long: 0 }, items: Choice[] = [];
    if (me.hero.potions) items.push(['potion', t`Healing potion`, `2d4+2 HP. ${left(me.hero.potions)}`]);
    for (const id of s.spells) if (SPELLS[id].kind === 'heal') items.push(['cast:' + id, SPELLS[id].name, spellText(SPELLS[id]), !me.castable.includes(id)]);
    for (const a of me.abilities) if (['secondwind', 'layonhands', 'spark'].includes(a.id)) items.push(['ability:' + a.id, t(a.name), t(a.note), !a.left]);
    items.push(['rest:short', t`Short rest`, `${t`An hour. Some HP back.`} ${t`${me.uses.dice || 0} hit dice left.`} ${left(Math.max(0, 3 - done.short))}`, done.short >= 3 || !free], ['rest:long', t`Long rest`, `${t`A night. Everything back.`} ${left(Math.max(0, 2 - done.long))}`, (done.long >= 2 && g.walked < 480) || !free]);
    const [type, id] = (await menu(t`Heal and rest`, items))?.split(':') ?? [];
    if (type === 'rest') await send({ type, kind: id }); else if (type) await act(type === 'cast' ? { type, spell: id } : { type, id });
  };
  const forStory = (id: string) => ['story', 'control', 'step'].includes(SPELLS[id].kind) || !!SPELLS[id].long;
  const canCast = (id: string) => playing && !g.combat && !g.busy && me.castable.includes(id) && (SPELLS[id].kind === 'heal' || (free && forStory(id)));
  const cast = async (id: string) => {
    if (['heal', 'ward'].includes(SPELLS[id].kind)) return act({ type: 'cast', spell: id });
    const text = await askText(t`Cast ${SPELLS[id].name}`, t`What for?`, t`Cast`);
    if (text !== null) { setTab('story'); await send({ type: 'cast', spell: id, text }); }
  };
  const ready = playing && !g.busy && me.hp > 0 && (!g.combat || myTurn), friends = g.seats.filter(s => s !== me && !s.dead), acts = playing && free && (!g.combat || g.combat.turn!.action > 0);
  /** Does something with a skill or a thing from the pack. The narrator tells how it goes. */
  const use = async (a: { skill?: string; item?: string }) => {
    if (a.skill === 'stealth' && g.combat) { setTab('story'); return send({ type: 'ability', id: 'hide' }); }
    const text = await askText(t`Use ${t(a.skill ? SKILLS[a.skill][0] : a.item!)}`, t`What for? You can leave this empty.`, t`Do it`);
    if (text !== null) { setTab('story'); await send({ type: 'say', ...a, text }); }
  };
  const give = async (a: { kind?: string; item?: string }, name: string) => {
    const near = friends.filter(s => !g.combat || g.board?.near?.includes(s.id));
    if (!near.length) return toast('That friend is too far away. Move closer first.');
    const target = await menu(t`Give ${name} to whom?`, near.map(s => [s.id, s.hero.name, g.combat ? t`The first thing each turn is free, after that it takes an action` : s.player]));
    if (!target) return;
    const amount = a.kind === 'gold' ? await askText(t`Give gold`, t`How much? You have ${me.hero.gold}.`, t`Give`, me.hero.gold) : '0';
    if (amount) await send({ type: 'give', ...a, target, amount: Math.trunc(+amount) });
  };
  const copy = async () => { await navigator.clipboard?.writeText(code).catch(() => {}); toast(t`Friends can join with the code ${code}.`); };
  const options = async () => {
    const shared = g.seats.length > 1, choice = await menu(g.title, [['copy', t`Invite friends`, t`They join with code ${code}`], ['look', t`Choose a look`, t`Changes only your own screen`], ...(me.manual === undefined ? [] : [['dice', t`Dice rolls`, manual ? t`Now: you roll them yourself` : t`Now: automatic`] satisfies Choice]), ['leave', t`Leave this adventure`, shared ? t`The party goes on without you` : t`Deletes this story. Your hero is kept`]]);
    if (choice === 'copy') await copy();
    if (choice === 'look') await pickLook();
    if (choice === 'dice') {
      const how = await menu(t`Dice rolls`, [['me', t`Roll them myself`, t`You tap the die every time you have to roll`], ['auto', t`Automatic`, t`The dice roll at once, so the game goes faster`]]);
      if (how) { setManual(how === 'me'); keep.set('manual', how === 'me'); }
    }
    if (choice === 'leave' && await confirm(t`Leave this adventure?`, `${shared ? t`Your friends keep playing.` : t`This story will be deleted.`} ${t`Your hero keeps all experience, gold and items.`}`, t`Leave`)) { await api.leave(code); go('home'); }
  };

  const road = g.roads?.find(r => r.to === to), leaveMap = (a: Action) => { setTo(undefined); setTab('story'); return send(a); };
  const retry = g.stuck && !g.busy && <Button class="on" act={() => send({ type: 'retry' })}>{t`Ask the narrator again`}</Button>;
  const inspiration = me.inspiration && <Button class={me.armed ? 'on' : ''} disabled={g.busy} act={() => send({ type: 'inspiration' })}>{me.armed ? t`Inspiration ready` : t`Use inspiration`}</Button>;
  const place = g.adventure.places.find(p => p.id === g.place)?.name || g.title;
  const fighting = playing && f && tab === 'story' && !peek, mine = fighting && myTurn && !g.busy;
  const words = <form class="say" onSubmit={e => { e.preventDefault(); if (free) say(line); }}><textarea rows={1} maxLength={600} aria-label={t`What do you do?`} placeholder={g.combat ? t`Or try something clever` : t`What do you do?`} value={line} onInput={e => setLine(e.currentTarget.value)} onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing && matchMedia('(hover:hover)').matches) { e.preventDefault(); if (free) say(line); } }} /><button class="btn" disabled={!free}>{t`Do it`}</button></form>;
  const tabs = [['story', t`Story`], ['bag', t`Pack`], ['skills', t`Skills`], ['spells', t`Spells`], ['map', t`Map`], ['party', t`Party`]] as const;
  return <div class={`play ${fighting ? 'fighting' : ''}`}><Backdrop g={g} />
    <header class="bar"><button aria-label={t`Leave the table and go back`} onClick={() => go('home')}><Icon of="back" /></button><h1>{place}<small>{clock(g.at)}</small></h1><Button class="code" title={t`Copy the join code`} act={copy}>{code}</Button><Button aria-label={t`Menu`} act={options}><Icon of="options" /></Button></header>
    <aside class="team">{g.combat ? <OrderList g={g} /> : <Party g={g} turn={turn} />}<p class="note">{t(g.adventure.goal)}</p></aside>
    <main class={`${tall ? 'tall' : ''} ${mine && f.begun ? 'begun' : ''}`}><Groups g={g} me={me} open={peek} pick={i => { setPeek(i); setTab('story'); }} />{playing && <TurnBar g={g} me={me} turn={turn} />}
      {peek > 0 && tab === 'story' && <div class="page"><Away g={g} x={g.groups[peek]} find={() => { setPeek(0); setTab('map'); }} /></div>}
      {tab === 'story' && !peek && <div class="stage">{fighting ? <Board f={f} /> : g.seats.map(s => <Shape key={s.id} s={s} />)}</div>}
      <div class="panel" hidden={tab !== 'story' || peek > 0}><button class="grow" aria-expanded={tall} onClick={() => setTall(!tall)}>{tall ? t`Show the place` : t`Read the whole story`}</button><Log g={g} live={live} shown={tab === 'story'} />
        <div class="dock">{!playing ? <div class="over"><h2>{g.status === 'won' ? t`Victory!` : t`The story ends`}</h2><p>{g.epilogue}</p><button class="btn" onClick={() => go('choose')}>{t`Choose another adventure`}</button></div>
          : <>{me.hp <= 0 && <p class="status"><b>{t`You are down.`}</b> {t`Death saves roll on your turn.`}</p>}{g.busy && <p class="status">{t`The narrator is speaking…`}</p>}{!g.busy && !g.combat && <Waiting g={g} pass={() => send({ type: 'catchup' })} />}{mine && <><button class="btn start" onClick={() => { setTall(false); f.begin(); }}>{t`Your turn, ${me.hero.name}!`}</button><div class="moves8"><Moves f={f} say={words} inspiration={inspiration} /></div></>}
            <div class="chips">{retry}{!g.combat && <>{(!g.turn || myTurn) && g.options?.map(o => <button key={o} disabled={!free} onClick={() => say(o)}>{t(o)}</button>)}<Button disabled={g.busy} act={rest}>{t`Heal and rest`}</Button></>}{!g.combat && inspiration}{!g.combat && me.choices.some(d => d.new && d.open) && <button onClick={() => setTab('skills')}>{t`New choices for ${me.hero.name}`}</button>}</div>
            {!g.busy && turn && !myTurn ? <p class="status">{t`You can still open your pack, the map and the other pages while you wait.`}</p>
              : !mine && words}</>}</div></div>
      {tab !== 'story' && <div class="page">{tab === 'bag' ? <Bag me={me} act={act} canDrink={playing && !g.busy && me.hp > 0 && (!g.combat || (myTurn && !!g.combat.turn!.bonus))} ready={ready} use={acts ? use : undefined} give={ready && friends.length ? give : undefined} shop={playing ? g.shop : null} /> : tab === 'skills' ? <Skills me={me} use={acts ? use : undefined} act={ready && !g.combat ? act : undefined} /> : tab === 'spells' ? <Spells me={me} cast={cast} canCast={canCast} />
        : tab === 'map' ? <><MapView g={g} canMove={playing && !g.combat && free} chosen={road?.to} onMove={setTo} />{road && playing && !g.combat ? <TripCard g={g} me={me} road={road} sleep={() => leaveMap({ type: 'rest', kind: 'long' })} go={alone => leaveMap({ type: 'move', place: road.to, alone })} /> : <><DayBar walked={g.walked} /><p class="note">{t(g.adventure.goal)}</p></>}</> : <><h2>{t`Party`}</h2><Party g={g} turn={turn} /></>}</div>}</main>
    <nav class="menu">{tabs.map(([k, name]) => <button key={k} aria-current={k === tab ? 'page' : undefined} onClick={() => { setPeek(0); setTab(k); }}><Icon of={k} />{name}</button>)}</nav>
    {playing && <Dice g={g} me={me} />}
  </div>;
}
