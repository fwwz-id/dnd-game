// Dungeon Night: a small private game server. No framework, one SQLite file.
import http from 'node:http';
import { randomBytes, randomInt, scrypt, timingSafeEqual } from 'node:crypto';
import { promisify } from 'node:util';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';
import { openStore } from './store.js';
import { makeAI } from './ai.js';
import { buildHero } from '../public/rules.js';
import { ADVENTURES, summary } from '../public/adventures.js';
import * as E from '../public/engine.js';
import { runTurn, publicView } from '../public/dm.js';

const PUBLIC = fileURLToPath(new URL('../web/dist/', import.meta.url));
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.svg': 'image/svg+xml', '.png': 'image/png' };
const hash = promisify(scrypt), id = () => randomBytes(9).toString('base64url');
const fail = (status, message) => { throw Object.assign(new Error(message), { status }); };
const MONTH = 30 * 864e5;

export function createApp({ file = process.env.DB_FILE || 'data/game.db', invite = process.env.INVITE_CODE || '', ai = makeAI(), secure = process.env.SECURE_COOKIES === '1', dailyTurns = +(process.env.DAILY_TURNS || 300) } = {}) {
  const store = openStore(file), live = new Map(); // code -> { game, watchers, queue }
  const tries = new Map(), spent = new Map();
  const limit = (map, key, max, span, message) => { const now = Date.now(), e = map.get(key); if (!e || e.until < now) map.set(key, { n: 1, until: now + span }); else if (++e.n > max) fail(429, message); if (map.size > 5000) map.clear(); };

  const open = code => {
    code = String(code || '').toUpperCase();
    if (!live.has(code)) { const game = store.game(code); if (!game) fail(404, 'No game with that code.'); game.busy = false; live.set(code, { game, watchers: new Set(), queue: Promise.resolve() }); }
    return live.get(code);
  };
  const send = (room, type, data) => { const m = `event: ${type}\ndata: ${JSON.stringify(data)}\n\n`; for (const w of room.watchers) w.write(m); };
  const push = room => send(room, 'game', publicView(room.game));
  const keep = room => {
    const g = room.game; g.updated = Date.now(); store.saveGame(g);
    // Experience, loot and level-ups go back to each saved hero as they happen.
    for (const s of g.seats) { const h = store.hero(s.id, s.heroId); if (h) store.saveHero(s.id, { ...h, ...E.progress(s) }); }
  };
  /** Actions in one game run strictly one after another. */
  const act = (room, user, action) => {
    if (room.game.busy) fail(409, 'The narrator is speaking. One moment.');
    room.game.busy = true; push(room);
    const job = runTurn(room.game, user.id, action, ai ? q => { limit(spent, user.id, dailyTurns, 864e5, 'You have reached today’s narration limit.'); return ai.narrate(q); } : null, { onChange: () => push(room), onText: text => send(room, 'speak', { text }) })
      .catch(err => { // Only our own rule messages carry a status and no "friendly" text; API errors carry both.
        if (err.status && !err.friendly) throw err;
        console.error(new Date().toISOString(), room.game.code, err.message);
        fail(502, err.friendly || 'The narrator lost the thread. Tap “Ask the narrator again”.'); })
      .finally(() => { room.game.busy = false; keep(room); push(room); });
    return job;
  };
  const newCode = () => { const abc = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'; for (;;) { const c = Array.from({ length: 5 }, () => abc[randomInt(abc.length)]).join(''); if (!store.game(c)) return c; } };
  const card = (g, user) => ({ code: g.code, title: g.title, theme: g.adventure.theme, status: g.status, place: E.placeOf(g).name, updated: g.updated, heroes: g.seats.map(s => ({ name: s.hero.name, level: s.hero.level, species: s.hero.species, cls: s.hero.cls, look: s.hero.look, mine: s.id === user.id })) });
  const startSession = (res, user) => { const token = randomBytes(32).toString('base64url'); store.addSession(token, user, Date.now() + MONTH); res.setHeader('Set-Cookie', `dn=${token}; Path=/; HttpOnly; SameSite=Lax; Max-Age=${MONTH / 1000}${secure ? '; Secure' : ''}`); };

  const routes = {
    'GET /api/me': ({ user }) => ({ user: user ? { id: user.id, name: user.name } : null, narrator: ai ? 'ai' : 'practice', needsInvite: !!invite }),
    'POST /api/signup': async ({ body, res, ip }) => {
      limit(tries, ip, 20, 6e5, 'Too many tries. Wait ten minutes.');
      const name = String(body.name || '').trim(), pass = String(body.password || '');
      if (invite && String(body.invite || '').trim() !== invite) fail(403, 'That invite code is not right. Ask whoever runs this server.');
      if (!/^[\p{L}\p{N} _.-]{2,24}$/u.test(name)) fail(400, 'Pick a player name of 2 to 24 letters or numbers.');
      if (pass.length < 8 || pass.length > 200) fail(400, 'Use a password of at least 8 characters.');
      if (store.userByName(name)) fail(409, 'That player name is taken.');
      const salt = randomBytes(16), user = { id: id(), name };
      store.addUser(user.id, name, salt.toString('hex') + ':' + (await hash(pass, salt, 32)).toString('hex'));
      startSession(res, user.id); return { user };
    },
    'POST /api/login': async ({ body, res, ip }) => {
      limit(tries, ip, 20, 6e5, 'Too many tries. Wait ten minutes.');
      const u = store.userByName(String(body.name || '').trim()), [salt, want] = (u?.pass || '00:' + '00'.repeat(32)).split(':');
      const got = await hash(String(body.password || '').slice(0, 200), Buffer.from(salt, 'hex'), 32);
      if (!timingSafeEqual(got, Buffer.from(want, 'hex')) || !u) fail(401, 'Wrong player name or password.');
      startSession(res, u.id); return { user: { id: u.id, name: u.name } };
    },
    'POST /api/logout': ({ token, res }) => { if (token) store.dropSession(token); res.setHeader('Set-Cookie', 'dn=; Path=/; Max-Age=0'); return {}; },
    'GET /api/heroes': ({ me }) => store.heroes(me().id),
    'POST /api/heroes': ({ me, body }) => { const u = me(); if (store.heroes(u.id).length >= 30) fail(400, 'Your roster is full. Retire a hero first.'); const h = { id: id(), ...buildHero(body) }; store.saveHero(u.id, h); return h; },
    'DELETE /api/heroes/:x': ({ me, x }) => { store.dropHero(me().id, x); return {}; },
    'GET /api/adventures': ({ me }) => { me(); return [...ADVENTURES, ...store.adventures()].map(summary); },
    'POST /api/adventures': async ({ me, body }) => {
      const u = me(), idea = String(body.idea || '').replace(/[<>]/g, '').trim().slice(0, 500);
      if (!ai) fail(400, 'Writing new adventures needs the AI narrator. Set one up on the server.');
      if (idea.length < 4) fail(400, 'Give the narrator an idea to work with.');
      limit(spent, 'write:' + u.id, 10, 864e5, 'That is enough new adventures for today.');
      const a = await ai.write(idea, Math.min(5, Math.max(1, body.level | 0 || 1)), 'c' + id()).catch(err => { console.error('adventure:', err.message); fail(502, err.friendly || err.message); });
      store.addAdventure(u.id, a); return summary(a);
    },
    'GET /api/games': ({ me }) => { const u = me(); return store.gamesOf(u.id).map(g => card(live.get(g.code)?.game || g, u)); },
    'POST /api/games': ({ me, body }) => {
      const u = me(), hero = store.hero(u.id, String(body.heroId)) || fail(400, 'Choose a hero.');
      const adventure = [...ADVENTURES, ...store.adventures()].find(a => a.id === body.adventureId) || fail(400, 'Choose an adventure.');
      const lang = ['English', 'Bahasa Indonesia'].includes(body.lang) ? body.lang : 'English';
      const g = E.newGame({ code: newCode(), adventure: structuredClone(adventure), seat: E.newSeat(hero, u.id, u.name), lang, host: u.id });
      store.saveGame(g); store.seat(g.code, u.id);
      act(open(g.code), u, { type: 'begin' }).catch(() => {});
      return { code: g.code };
    },
    'POST /api/games/:x/join': ({ me, x, body }) => {
      const u = me(), room = open(x), g = room.game;
      if (g.seats.some(s => s.id === u.id)) return { code: g.code };
      const hero = store.hero(u.id, String(body.heroId)) || fail(400, 'Choose a hero.');
      if (g.status !== 'playing') fail(400, 'That adventure has ended.');
      if (g.seats.length >= 5) fail(400, 'That party is full.');
      if (g.combat) fail(400, 'They are in the middle of a fight. Join when it is over.');
      if (g.busy) fail(409, 'The narrator is speaking. Try again in a moment.');
      g.seats.push(E.newSeat(hero, u.id, u.name)); store.seat(g.code, u.id);
      act(room, u, { type: 'join' }).catch(() => {});
      return { code: g.code };
    },
    'GET /api/games/:x': ({ me, x }) => { const g = open(x).game; E.seatOf(g, me().id); return publicView(g); },
    'POST /api/games/:x/act': async ({ me, x, body }) => { const u = me(), room = open(x); E.seatOf(room.game, u.id); if (['begin', 'join'].includes(body.type)) fail(400, 'Unknown action.'); await act(room, u, body); return {}; },
    // Skips a player who put the phone down in the middle of a fight. Any party member may do it.
    'POST /api/games/:x/skip': ({ me, x }) => { const u = me(), room = open(x), g = room.game; E.seatOf(g, u.id); const s = g.seats.find(q => q.id === g.combat?.turn?.id); if (!s) fail(400, 'Nobody to skip.'); return act(room, { id: s.id }, { type: 'end' }).then(() => ({})); },
    'POST /api/games/:x/leave': ({ me, x }) => {
      const u = me(), room = open(x), g = room.game; if (g.busy) fail(409, 'The narrator is speaking. One moment.');
      const s = E.seatOf(g, u.id);
      if (g.seats.length === 1) { store.unseat(g.code, u.id); live.delete(g.code); return {}; }
      if (E.isTurn(g, s)) E.endTurn(g);
      g.seats = g.seats.filter(q => q !== s); if (g.combat) g.combat.order = g.combat.order.filter((o, i) => { if (o.id !== s.id) return true; if (i <= g.combat.at) g.combat.at--; return false; });
      if (g.combat && !g.seats.some(q => q.id === g.combat.turn?.id)) E.endTurn(g);
      E.log(g, 'event', { text: `${s.hero.name} leaves the party.` }); store.unseat(g.code, u.id); keep(room); push(room); return {};
    },
  };

  const server = http.createServer(async (req, res) => {
    res.setHeader('X-Content-Type-Options', 'nosniff'); res.setHeader('Referrer-Policy', 'same-origin'); res.setHeader('X-Frame-Options', 'DENY');
    try {
      const path = decodeURIComponent(new URL(req.url, 'http://x').pathname);
      if (!path.startsWith('/api/')) {
        if (req.method !== 'GET') fail(405, 'No.');
        const rel = normalize(path === '/' ? 'index.html' : path.slice(1));
        if (rel.startsWith('..') || !TYPES[extname(rel)]) fail(404, 'Not found.');
        const data = await readFile(join(PUBLIC, rel)).catch(() => fail(404, 'Not found.'));
        res.writeHead(200, { 'Content-Type': TYPES[extname(rel)], 'Cache-Control': 'no-cache' }); return res.end(data);
      }
      const token = /(?:^|; )dn=([\w-]+)/.exec(req.headers.cookie || '')?.[1], user = token && store.userBySession(token);
      const me = () => user || fail(401, 'Please sign in.');
      if (req.method !== 'GET') { const o = req.headers.origin; if (o && new URL(o).host !== req.headers.host) fail(403, 'Wrong origin.'); }
      const stream = /^\/api\/games\/([^/]+)\/stream$/.exec(path);
      if (stream && req.method === 'GET') {
        const room = open(stream[1]); E.seatOf(room.game, me().id);
        res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-cache', 'X-Accel-Buffering': 'no' });
        room.watchers.add(res); res.write(`event: game\ndata: ${JSON.stringify(publicView(room.game))}\n\n`);
        const beat = setInterval(() => res.write(': hi\n\n'), 25_000);
        return req.on('close', () => { clearInterval(beat); room.watchers.delete(res); });
      }
      let x = null, key = `${req.method} ${path}`;
      if (!routes[key]) { const m = /^(\/api\/\w+\/)([^/]+)(\/\w+)?$/.exec(path); if (m) { x = m[2]; key = `${req.method} ${m[1]}:x${m[3] || ''}`; } }
      if (!Object.hasOwn(routes, key)) fail(404, 'Not found.');
      let raw = ''; for await (const c of req) { raw += c; if (raw.length > 50_000) fail(413, 'Too much.'); }
      let body = {}; if (raw) { try { body = JSON.parse(raw); } catch { fail(400, 'Bad request.'); } } if (!body || typeof body !== 'object') body = {};
      const out = await routes[key]({ user, me, token, body, res, x, ip: process.env.TRUST_PROXY === '1' ? String(req.headers['x-forwarded-for'] || '').split(',').pop().trim() || req.socket.remoteAddress : req.socket.remoteAddress });
      res.writeHead(200, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(out));
    } catch (err) {
      const status = err.status || 500; if (status === 500) console.error(err);
      if (!res.headersSent) res.writeHead(status, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ error: status === 500 ? 'Something went wrong.' : err.message }));
    }
  });
  server.on('close', () => store.db.close());
  return server;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const port = +(process.env.PORT || 3000), ai = makeAI();
  createApp({ ai }).listen(port, () => {
    console.log(`Dungeon Night is open at http://localhost:${port}`);
    console.log(ai ? `Narrator: ${ai.model}` : 'Narrator: practice mode (no AI service set, see .env.example)');
    if (!process.env.INVITE_CODE) console.log('Warning: no INVITE_CODE set, so anyone who finds this server can make an account.');
  });
}
