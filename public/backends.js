// Two ways to run the same game. "server" talks to server/server.js.
// "solo" runs everything in this page, inside a Claude artifact.
import { buildHero } from './rules.js';
import { ADVENTURES, ADVENTURE_SCHEMA, summary, writerPrompt, cleanAdventure } from './adventures.js';
import * as E from './engine.js';
import { runTurn, publicView } from './dm.js';

export async function connect() {
  if (window.claude?.use) return solo();
  return server();
}

function server() {
  const call = async (method, path, body) => {
    let r; try { r = await fetch('/api/' + path, { method, headers: body ? { 'Content-Type': 'application/json' } : {}, body: body && JSON.stringify(body) }); } catch { throw new Error('Cannot reach the server. Check your connection.'); }
    const data = await r.json().catch(() => ({}));
    if (!r.ok) throw Object.assign(new Error(data.error || 'Something went wrong.'), { status: r.status });
    return data;
  };
  const get = p => call('GET', p), post = (p, b = {}) => call('POST', p, b), enc = encodeURIComponent;
  return {
    multiplayer: true, me: () => get('me'), signup: b => post('signup', b), login: b => post('login', b), logout: () => post('logout'),
    heroes: () => get('heroes'), addHero: h => post('heroes', h), dropHero: id => call('DELETE', 'heroes/' + enc(id)),
    adventures: () => get('adventures'), write: (idea, level) => post('adventures', { idea, level }),
    games: () => get('games'), start: b => post('games', b), join: (code, heroId) => post(`games/${enc(code)}/join`, { heroId }),
    act: (code, a) => post(`games/${enc(code)}/act`, a), skip: code => post(`games/${enc(code)}/skip`), leave: code => post(`games/${enc(code)}/leave`),
    watch(code, on) {
      const es = new EventSource(`/api/games/${enc(code)}/stream`);
      es.addEventListener('game', e => on.game(JSON.parse(e.data))); es.addEventListener('speak', e => on.speak(JSON.parse(e.data).text));
      es.onerror = () => on.lost?.(es.readyState === 2); es.onopen = () => on.back?.();
      return () => es.close();
    },
  };
}

const wait = (p, ms) => Promise.race([p, new Promise(r => setTimeout(r, ms, null))]);
async function solo() {
  const [db, user, sample] = await Promise.all(['db', 'user', 'sample'].map(n => wait(window.claude.use(n).catch(() => null), 12_000)));
  const uid = user && await wait(Promise.resolve(user.id()).catch(() => null), 8000);
  const box = db && uid ? db.collection('data/users/' + uid) : null;
  // Kept in memory after the first load; each record is one document.
  const mem = new Map();
  if (box) {
    const snap = await wait(box.get(), 12_000);
    if (!snap) throw new Error('Your saved heroes could not be loaded. Reload the page to try again.');
    snap.docs.forEach(d => mem.set(d.id, structuredClone(d.data())));
  } else { try { Object.entries(JSON.parse(localStorage.getItem('dungeon-night') || '{}')).forEach(([k, v]) => mem.set(k, v)); } catch { /* first visit */ } }
  const chain = {}; let saveFailed = false;
  const save = (k, v) => {
    v ? mem.set(k, v) : mem.delete(k);
    if (!box) { try { localStorage.setItem('dungeon-night', JSON.stringify(Object.fromEntries(mem))); } catch { saveFailed = true; } return Promise.resolve(); }
    const copy = v && JSON.parse(JSON.stringify(v));
    return (chain[k] = (chain[k] || Promise.resolve()).then(() => (v ? db.doc(`data/users/${uid}/${k}`).set(copy) : db.doc(`data/users/${uid}/${k}`).delete())).then(() => { saveFailed = false; }, () => { saveFailed = true; }));
  };
  const all = p => [...mem].filter(([k]) => k.startsWith(p)).map(([, v]) => v).sort((a, b) => (b.updated || 0) - (a.updated || 0));
  const id = () => Date.now().toString(36) + Math.random().toString(36).slice(2, 7);
  let watcher = null;
  const ai = sample && (async ({ system, prompt, tools, onText }) => {
    try { return (await sample(`${system}\n\n${prompt}`, { tools, cache: false, modelTier: 'default', onText: ({ text }) => { if (text && !/^Thinking/.test(text)) onText(text); } })).text; } catch (err) {
      err.friendly = { not_granted: 'The AI narrator needs your permission to speak. Tap “Ask the narrator again” and allow it.', rate_limited: 'You have reached your Claude usage limit for now. Your game is saved.' }[err.code] || 'The narrator lost the thread. Nothing you did is lost.'; throw err;
    }
  });
  const find = code => mem.get('game-' + code) || (() => { throw new Error('That game is no longer here.'); })();
  const push = g => watcher?.code === g.code && watcher.on.game(publicView(g));
  const act = async (code, action) => {
    const g = find(code); if (g.busy) throw new Error('The narrator is speaking. One moment.');
    g.busy = true; push(g);
    try { await runTurn(g, 'me', action, ai, { onChange: () => push(g), onText: t => watcher?.code === code && watcher.on.speak(t) }); } catch (err) { throw err.friendly ? new Error(err.friendly) : err; } finally {
      g.busy = false; g.updated = Date.now(); push(g); save('game-' + code, g);
      const s = g.seats[0], h = mem.get('hero-' + s.heroId); if (h) save('hero-' + h.id, { ...h, ...structuredClone(E.progress(s)), updated: Date.now() });
    }
  };
  all('game-').forEach(g => { g.busy = false; });
  return {
    multiplayer: false, saveBroken: () => saveFailed, persistent: !!box, me: async () => ({ user: { id: 'me', name: 'You' }, narrator: ai ? 'ai' : 'practice' }),
    heroes: async () => all('hero-'), addHero: async c => { const h = { id: id(), ...buildHero(c), updated: Date.now() }; await save('hero-' + h.id, h); return h; }, dropHero: async i => save('hero-' + i, null),
    adventures: async () => [...ADVENTURES, ...all('adv-')].map(summary),
    write: async (idea, level) => {
      if (!sample) throw new Error('Writing new adventures needs the AI narrator.');
      const raw = await sample.json(`${writerPrompt(idea.replace(/[<>]/g, ''), level)}\n\nReply with only JSON that matches this schema:\n${JSON.stringify(ADVENTURE_SCHEMA)}`, { modelTier: 'default' });
      const a = cleanAdventure(structuredClone(raw), 'c' + id(), level); a.updated = Date.now(); await save('adv-' + a.id, a); return summary(a);
    },
    games: async () => all('game-').map(g => ({ code: g.code, title: g.title, theme: g.adventure.theme, status: g.status, place: E.placeOf(g).name, updated: g.updated, heroes: g.seats.map(s => ({ ...s.hero, mine: true })) })),
    start: async ({ heroId, adventureId, lang }) => {
      const hero = mem.get('hero-' + heroId), adventure = [...ADVENTURES, ...all('adv-')].find(a => a.id === adventureId);
      const g = E.newGame({ code: id(), adventure: structuredClone(adventure), seat: E.newSeat(hero, 'me', 'You'), lang, host: 'me' });
      await save('game-' + g.code, g); g.opening = true; return { code: g.code };
    },
    act, leave: async code => save('game-' + code, null),
    watch(code, on) { const g = find(code); watcher = { code, on }; on.game(publicView(g)); if (g.opening) { delete g.opening; act(code, { type: 'begin' }).catch(on.error); } return () => { watcher = null; }; },
  };
}
