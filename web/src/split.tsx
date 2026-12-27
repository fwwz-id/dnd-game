// A party that has split up: who is where, what time it is there, and the way back together.
import { useEffect, useRef } from 'preact/hooks';
import type { Game, Group, Road, Seat } from './api';
import { Icon, Portrait } from './art';
import { t } from './text';
import { Button } from './ui';

const two = (n: number) => String(n).padStart(2, '0');
/** A time in the story, as "Day 1, 10.30". */
export const clock = (at: number) => t`Day ${Math.floor(at / 1440) + 1}, ${`${two(Math.floor(at / 60) % 24)}.${two(at % 60)}`}`;
export const isNight = (at: number) => at % 1440 < 330 || at % 1440 >= 1110;
export function lasting(minutes: number) {
  const h = Math.floor(minutes / 60), m = minutes % 60;
  return !h ? t`${m} minutes` : m === 30 ? t`${h} and a half hours` : m ? t`${h} hours ${m} minutes` : t`${h} hours`;
}
type Named = { name: string }[];
const names = (list: Named) => list.map(h => h.name).join(t` and `);
const placeName = (g: Game, id: string) => g.adventure.places.find(p => p.id === id)?.name || t`somewhere unknown`;

/** One button for each group, own group first. Hidden while everyone is together. */
export function Groups({ g, me, open, pick }: { g: Game; me: Seat; open: number; pick: (i: number) => void }) {
  if (g.groups.length < 2) return null;
  return <div class="groups" role="group" aria-label={t`Groups`}>{g.groups.map((x, i) => <button key={x.heroes[0].id} aria-pressed={i === open} class={x.fighting ? 'fighting' : ''} onClick={() => pick(i)}>
    <span class="faces">{x.heroes.slice(0, 3).map(h => <Portrait key={h.id} hero={h} size={30} />)}</span>
    <span><b>{(i ? x.heroes.map(h => h.name) : [t`You`, ...x.heroes.filter(h => h.id !== me.id).map(h => h.name)]).join(', ')}</b><small>{x.fighting ? t`Fighting!` : placeName(g, x.place)}</small></span></button>)}</div>;
}

/** What you may know about friends who are elsewhere. Their story stays theirs until you meet. */
export function Away({ g, x, find }: { g: Game; x: Group; find: () => void }) {
  return <><div class="apart">{x.heroes.map(h => <Portrait key={h.id} hero={h} size={96} />)}</div><h2>{t`${names(x.heroes)} is elsewhere`}</h2>
    <div class="detail"><b>{placeName(g, x.place)}</b><p>{clock(x.at)}<br />{t`${lasting(x.away)} on foot from you`}</p>{x.fighting ? <p class="warn">{t`A fight is going on there!`}</p> : x.busy && <p>{t`Their story is moving on right now.`}</p>}</div>
    <p class="note">{t`You are not there, so you cannot read their story. When you meet again you share one story, and you can tell each other what happened.`}</p>
    <button class="btn" onClick={find}>{t`Find the way on the map`}</button></>;
}

/** Eight hours of walking make a day. */
export function DayBar({ walked, trip = 0 }: { walked: number; trip?: number }) {
  return <div class="day"><div class="hours" aria-hidden="true">{Array.from({ length: 8 }, (_, i) => <i key={i} class={walked >= i * 60 + 30 ? 'done' : walked + trip >= i * 60 + 30 ? 'trip' : ''} />)}</div>
    <small>{trip ? t`Walked today: ${lasting(walked)}. This trip: ${lasting(trip)}.` : t`Walked today: ${lasting(walked)} of 8.`}</small></div>;
}

/** Shown under the map once a place is picked. */
export function TripCard({ g, me, road, go, sleep }: { g: Game; me: Seat; road: Road; go: (alone: boolean) => Promise<unknown>; sleep: () => Promise<unknown> }) {
  const card = useRef<HTMLDivElement>(null);
  useEffect(() => card.current?.scrollIntoView({ block: 'nearest' }), [road.to]);
  const others = g.seats.filter(s => s !== me && !s.dead).map(s => s.hero), left = 480 - g.walked, slow = g.groups.filter(x => x.behind);
  return <div class="detail trip" ref={card}><b>{placeName(g, road.to)}</b><p>{t`${road.km} km, ${lasting(road.minutes)} on foot`}</p><DayBar walked={g.walked} trip={road.minutes} />
    {slow.length > 0 ? <p class="warn">{t`Wait for ${names(slow.flatMap(x => x.heroes))} first.`}</p>
      : left <= 0 ? <><p class="warn">{t`You have walked all day. Sleep first.`}</p><Button class="btn" act={sleep}>{t`Sleep until morning`}</Button></>
      : <>{road.camp && <p class="warn">{t`You can only walk ${lasting(left)} more today, so you will camp on the way.`}</p>}
        <p><Icon of="clock" /> {t`You arrive on ${clock(road.arrive)}`}</p>
        <div class="two"><Button class="btn" act={() => go(false)}>{others.length ? t`Go together` : road.camp ? t`Go, and camp on the way` : t`Go`}</Button>{others.length > 0 && <Button class="btn plain" act={() => go(true)}>{t`Go alone`}</Button>}</div>
        {others.length > 0 && <small>{t`If you go alone, ${names(others)} stays here and gets a separate story.`}</small>}</>}</div>;
}

/** Shown while this group's clock is far ahead of another's. */
export function Waiting({ g, pass }: { g: Game; pass: () => Promise<unknown> }) {
  const slow = g.groups.filter(x => x.behind); if (!slow.length) return null;
  return <div class="waiting"><p>{t`Here it is ${clock(g.at)}, but for ${names(slow.flatMap(x => x.heroes))} it is only ${clock(slow[0].at)}. You can talk and look around. Wait for them before you travel or rest.`}</p><Button class="link" disabled={slow.some(x => x.busy || x.fighting)} act={pass}>{t`Let their time pass`}</Button></div>;
}
