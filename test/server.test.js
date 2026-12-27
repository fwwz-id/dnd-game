import test from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';
import { suggest } from '../public/rules.js';

// A stand-in for the Claude API: first reply rolls a check, the next one narrates.
const asked = [];
const fake = http.createServer(async (req, res) => {
  let raw = ''; for await (const c of req) raw += c; const q = JSON.parse(raw); asked.push(q);
  const out = (blocks, stop) => {
    res.writeHead(200, { 'content-type': 'text/event-stream' }); const ev = (type, d) => res.write(`event: ${type}\ndata: ${JSON.stringify({ type, ...d })}\n\n`);
    ev('message_start', { message: { id: 'm', type: 'message', role: 'assistant', model: q.model, content: [], stop_reason: null, stop_sequence: null, usage: { input_tokens: 1, output_tokens: 1 } } });
    blocks.forEach((b, index) => {
      if (b.type === 'text') { ev('content_block_start', { index, content_block: { type: 'text', text: '' } }); for (const w of b.text.match(/.{1,12}/gs)) ev('content_block_delta', { index, delta: { type: 'text_delta', text: w } }); } else { ev('content_block_start', { index, content_block: { type: 'tool_use', id: b.id, name: b.name, input: {} } }); ev('content_block_delta', { index, delta: { type: 'input_json_delta', partial_json: JSON.stringify(b.input) } }); }
      ev('content_block_stop', { index });
    });
    ev('message_delta', { delta: { stop_reason: stop, stop_sequence: null }, usage: { output_tokens: 5 } }); ev('message_stop', {}); res.end();
  };
  const last = q.messages.at(-1).content, text = typeof last === 'string' ? last : '';
  if (text.includes('BREAK')) { res.writeHead(400, { 'content-type': 'application/json' }); return res.end('{"type":"error","error":{"type":"invalid_request_error","message":"no"}}'); }
  if (/<player_action/.test(text)) return out([{ type: 'tool_use', id: 't1', name: 'ability_check', input: { hero: /id="([^"]+)">/.exec(text)[1], skill: 'perception', dc: 12, why: 'to look' } }], 'tool_use');
  out([{ type: 'text', text: 'Rain falls on the inn.\n\nOPTIONS: Look | Listen | Leave' }], 'end_turn');
});
await new Promise(r => fake.listen(0, r));
process.env.ANTHROPIC_BASE_URL = `http://127.0.0.1:${fake.address().port}`; process.env.ANTHROPIC_API_KEY = 'test';
const { createApp } = await import('../server/server.js'), { makeAI } = await import('../server/ai.js');
const app = createApp({ file: ':memory:', invite: 'mellon', ai: makeAI() });
await new Promise(r => app.listen(0, r));
const base = `http://127.0.0.1:${app.address().port}/api/`;
const player = () => { let cookie = ''; return async (method, path, body) => { const r = await fetch(base + path, { method, headers: { cookie, 'content-type': 'application/json' }, body: body && JSON.stringify(body) }); cookie = r.headers.get('set-cookie')?.split(';')[0] || cookie; return { status: r.status, ...(await r.json().then(d => (Array.isArray(d) ? { list: d } : d))) }; }; };
const hero = (name, cls) => { const c = { species: 'human', lineage: 'alert', cls, background: 'criminal', name }; return { ...c, ...suggest(c) }; };
const settle = async (p, code) => { for (let i = 0; i < 100; i++) { const g = await p('GET', 'games/' + code); if (!g.busy) return g; await new Promise(r => setTimeout(r, 20)); } throw new Error('still busy'); };

test('accounts, roster, a shared game and the AI narrator', async () => {
  const a = player(), b = player(), c = player();
  assert.equal((await a('GET', 'heroes')).status, 401);
  assert.equal((await a('POST', 'signup', { name: 'Ana', password: 'longenough', invite: 'no' })).status, 403);
  assert.equal((await a('POST', 'signup', { name: 'Ana', password: 'longenough', invite: 'mellon' })).status, 200);
  assert.equal((await b('POST', 'signup', { name: 'ana', password: 'longenough', invite: 'mellon' })).status, 409);
  await b('POST', 'signup', { name: 'Budi', password: 'longenough', invite: 'mellon' });
  assert.equal((await c('POST', 'login', { name: 'Ana', password: 'wrong-one' })).status, 401);
  assert.equal((await c('POST', 'login', { name: 'Ana', password: 'longenough' })).status, 200);
  const h1 = await a('POST', 'heroes', { ...hero('Mira', 'bard'), level: 5, gold: 9999 });
  assert.equal(h1.level, 1); assert.ok(h1.gold < 100);
  await a('POST', 'heroes', hero('Thorn', 'fighter')); const h2 = await b('POST', 'heroes', hero('Sari', 'wizard'));
  assert.equal((await c('GET', 'heroes')).list.length, 2);
  assert.equal((await b('DELETE', 'heroes/' + h1.id)).status, 200); assert.equal((await a('GET', 'heroes')).list.length, 2, 'cannot delete someone else’s hero');
  assert.equal((await b('POST', 'games', { heroId: h1.id, adventureId: 'mill' })).status, 400, 'cannot play someone else’s hero');
  const { code } = await a('POST', 'games', { heroId: h1.id, adventureId: 'mill', lang: 'Bahasa Indonesia' });
  let g = await settle(a, code);
  assert.equal(g.log.at(-1).text, 'Rain falls on the inn.'); assert.deepEqual(g.options, ['Look', 'Listen', 'Leave']);
  assert.match(asked[0].system[0].text, /Bahasa Indonesia/);
  assert.equal((await b('GET', 'games/' + code)).status, 400, 'outsiders cannot read a game');
  assert.equal((await b('POST', `games/${code.toLowerCase()}/join`, { heroId: h2.id })).status, 200);
  g = await settle(b, code); assert.equal(g.seats.length, 2);
  assert.equal((await b('POST', `games/${code}/act`, { type: 'say', text: 'I look around' })).status, 200);
  g = await settle(a, code);
  assert.ok(g.log.some(e => e.t === 'roll' && e.who === 'Sari' && e.label === 'Perception'));
  const again = asked.at(-1).messages; assert.equal(again.length, 3); assert.equal(again[2].content[0].type, 'tool_result');
  assert.doesNotMatch(JSON.stringify(g), /drove his clan/, 'no secrets sent to players');
  const broken = await a('POST', `games/${code}/act`, { type: 'say', text: 'BREAK' }); assert.equal(broken.status, 502);
  g = await settle(a, code); assert.ok(g.stuck);
  assert.equal((await a('POST', `games/${code}/leave`)).status, 200);
  assert.equal((await a('GET', 'games')).list.length, 0); assert.equal((await b('GET', 'games')).list.length, 1);
  assert.equal((await fetch(base.replace('/api/', '/..%2fpackage.json'))).status, 404);
});
test.after(() => { app.closeAllConnections(); app.close(); fake.closeAllConnections(); fake.close(); });
