import type { ComponentChildren } from 'preact';
import { useState } from 'preact/hooks';
import * as api from './api';
import { Portrait, ThemeArt, TitleScene } from './art';
import { t } from './text';
import { Button, HeroPicker, HeroTile, LangSwitch, LookSwitch, go, picked, toast, useLoad } from './ui';

const Title = ({ line, children }: { line: string; children?: ComponentChildren }) => <header><div class="top"><div class="wrap"><LangSwitch /><LookSwitch />{children}</div></div><div class="hero"><TitleScene /><h1>Dungeon Night</h1><p>{line}</p></div></header>;

export function Home({ session }: { session: api.Session }) {
  const data = useLoad(() => Promise.all([api.heroes(), api.games()]), 'home'); if (!data) return null;
  const [heroes, games] = data;
  const join = () => { if (heroes.length) return go('join'); toast('Create a hero first, then join.'); go('create'); };
  return <>
    <Title line={t`Pick a hero, pick a story, and roll.`}><Button class="link" act={async () => { await api.logout(); dispatchEvent(new Event('signed-out')); }}>{t`Sign out ${session.user!.name}`}</Button></Title>
    {session.narrator === 'practice' && <div class="banner"><div class="wrap">{t`Practice narrator is on: the written adventures work, but the story does not improvise until the AI narrator is connected.`}</div></div>}
    <section class="dark"><div class="wrap"><div class="row"><h2>{t`Your adventures`}</h2><div class="row"><button class="btn plain" onClick={join}>{t`Join with a code`}</button><button class="btn" onClick={() => go(heroes.length ? 'choose' : 'create')}>{t`New adventure`}</button></div></div>
      <div class="games">{games.map(g => <button key={g.code} class="game" onClick={() => go('play-' + g.code)}><ThemeArt theme={g.theme} /><span><strong>{g.title}</strong><span class="note">{g.status === 'won' ? t`Won` : g.status === 'lost' ? t`Ended` : t`At ${g.place}`}</span></span><span class="faces">{g.heroes.map((h, i) => <Portrait key={i} hero={h} size={36} />)}</span></button>)}
        {!games.length && <p class="note">{t`No stories yet. Start one, and it saves after every turn.`}</p>}</div></div></section>
    <section><div class="wrap"><div class="row"><h2>{t`Your heroes`}</h2></div><div class="roster">{heroes.map(h => <HeroTile key={h.id} hero={h} onClick={() => go('hero-' + h.id)} />)}<button class="tile new" onClick={() => go('create')}>{t`Create a hero`}</button></div></div></section>
    <footer><div class="wrap">This work includes material from the System Reference Document 5.2.1 (“SRD 5.2.1”) by Wizards of the Coast LLC, available at <a href="https://www.dndbeyond.com/srd">dndbeyond.com/srd</a>. The SRD 5.2.1 is licensed under the <a href="https://creativecommons.org/licenses/by/4.0/legalcode">Creative Commons Attribution 4.0 International License</a>. {t`Rules are simplified for play on a phone.`}</div></footer>
  </>;
}

export function Door({ session, onEnter }: { session: api.Session; onEnter: (user: api.User) => void }) {
  const [joining, setJoining] = useState(false), [waiting, wait] = useState(false), [form, set] = useState<api.Credentials>({ name: '', password: '' });
  const field = (key: keyof api.Credentials) => ({ value: form[key] ?? '', required: true, onInput: (e: { currentTarget: HTMLInputElement }) => set({ ...form, [key]: e.currentTarget.value }) });
  const enter = async (e: Event) => { e.preventDefault(); wait(true); try { onEnter((await (joining ? api.signup : api.login)(form)).user); } catch (err) { wait(false); toast((err as Error).message); } };
  return <>
    <Title line={t`A private table for friends and family.`} />
    <section><div class="wrap"><form class="auth" onSubmit={enter}><h2>{joining ? t`Join the table` : t`Welcome back`}</h2>
      <label><span>{t`Player name`}</span><input type="text" name="name" autocomplete="username" maxLength={24} {...field('name')} /></label>
      <label><span>{t`Password`}</span><input type="password" name="password" autocomplete={joining ? 'new-password' : 'current-password'} minLength={8} {...field('password')} /></label>
      {joining && session.needsInvite && <label><span>{t`Invite code`}</span><input type="text" name="invite" autocomplete="off" {...field('invite')} /></label>}
      <button class="btn" disabled={waiting}>{waiting ? t`One moment…` : joining ? t`Create account` : t`Sign in`}</button>
      <button type="button" class="link" onClick={() => setJoining(!joining)}>{joining ? t`I already have an account` : t`New here? Create an account`}</button></form></div></section>
  </>;
}

export function Join() {
  const heroes = useLoad(api.heroes), [code, setCode] = useState(''); if (!heroes) return null;
  if (!heroes.length) { go('create'); return null; }
  const join = async () => { const c = code.trim().toUpperCase(); if (c.length !== 5) throw new Error('A game code has five letters.'); await api.join(c, picked.hero!); go('play-' + c); };
  return <>
    <section><div class="wrap"><div class="row"><h2>{t`Join a friend’s adventure`}</h2><button class="link" onClick={() => go('home')}>{t`Back`}</button></div><div class="writer"><label><span>{t`Game code`}</span><input type="text" name="code" maxLength={5} autocapitalize="characters" autocomplete="off" placeholder={t`Five letters`} value={code} onInput={e => setCode(e.currentTarget.value)} /></label></div></div></section>
    <section class="dark"><div class="wrap"><h2>{t`Who are you playing?`}</h2><br /><HeroPicker heroes={heroes} /><br /><Button class="btn" busy={t`Joining…`} act={join}>{t`Join the party`}</Button></div></section>
  </>;
}
