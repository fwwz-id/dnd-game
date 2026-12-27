import test from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';
import { splitOptions, runTurn } from '../public/dm.js';
import { buildHero, suggest } from '../public/rules.js';
import { ADVENTURES } from '../public/adventures.js';
import * as E from '../public/engine.js';
import { makeCompatibleAI } from '../server/ai-compatible.js';

const seen = []; let replies = [];
const fake = http.createServer(async (req, res) => {
  let raw = ''; for await (const c of req) raw += c; seen.push({ auth: req.headers.authorization, ...JSON.parse(raw) });
  const r = replies.shift(); if (r.status) { res.writeHead(r.status); return res.end(r.body || '{}'); }
  res.writeHead(200, { 'content-type': 'text/event-stream' });
  const all = r.deltas.map(delta => `data: ${JSON.stringify({ choices: [{ delta }] })}\n\n`).join('') + `data: {"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":4}}\n\ndata: [DONE]\n\n`;
  const bytes = Buffer.from(all); for (let i = 0; i < bytes.length; i += 7) res.write(bytes.subarray(i, i + 7)); res.end();
});
await new Promise(r => fake.listen(0, r));
const ai = makeCompatibleAI({ url: `http://127.0.0.1:${fake.address().port}/v1/`, key: 'k', model: 'm' });
const tools = [{ name: 'roll', description: 'd', inputSchema: { type: 'object', properties: {} }, execute: async i => { if (i.bad) throw new Error('nope'); return 'rolled ' + i.n; } }];
const call = (id, args) => [{ tool_calls: [{ index: 0, id, function: { name: 'roll', arguments: '' } }] }, { tool_calls: [{ index: 0, function: { arguments: args.slice(0, 3) } }] }, { tool_calls: [{ index: 0, function: { arguments: args.slice(3) } }] }];

test('tools, streaming, split characters and private thinking', async () => {
  replies = [{ status: 503 }, { deltas: [{ reasoning_content: 'hmm' }, ...call('a', '{"n":7}')] }, { deltas: call('b', '{"bad":1}') }, { deltas: call('c', '{oops') }, { deltas: [{ content: '<think>secret' }, { content: ' plan</think>Pintu “terbuka”' }, { content: '.' }] }];
  const heard = [], out = await ai.narrate({ system: 's', prompt: 'p', tools, onText: t => heard.push(t) });
  assert.equal(out, 'Pintu “terbuka”.'); assert.ok(!heard.some(t => /secret|plan/.test(t)));
  const m = seen.at(-1).messages; assert.equal(seen[0].auth, 'Bearer k');
  assert.deepEqual(m.filter(x => x.role === 'tool').map(x => x.content.slice(0, 12)), ['rolled 7', 'Error: nope', 'Error: The a']);
  assert.equal(ai.usage.output, 16);
});
test('clear messages when the account is empty', async () => {
  replies = [{ status: 400, body: '{"error":"Budget has been exceeded"}' }];
  await assert.rejects(ai.narrate({ system: 's', prompt: 'p', tools, onText() {} }), e => /credit/.test(e.friendly));
});
test('options survive translation, and only an improvised action can pass the turn', async () => {
  assert.deepEqual(splitOptions('Hujan turun.\n\nOPSI: Lari | Sembunyi | Serang'), { story: 'Hujan turun.', options: ['Lari', 'Sembunyi', 'Serang'] });
  assert.equal(splitOptions('Hujan turun.\nOPS').story, 'Hujan turun.');
  const hero = n => ({ ...buildHero({ name: n, species: 'dwarf', cls: 'fighter', background: 'soldier', ...suggest({ species: 'dwarf', cls: 'fighter', background: 'soldier' }) }), id: n });
  const g = E.newGame({ code: 'X', adventure: structuredClone(ADVENTURES[0]), seat: E.newSeat(hero('A'), 'a', 'A') }); g.seats.push(E.newSeat(hero('B'), 'b', 'B'));
  E.startFight(g, [{ monster: 'ogre', count: 1 }]); g.combat.foes[0].hp = g.combat.foes[0].max = 500;
  const eager = turns => async ({ tools: ts }) => { const f = ts.find(t => t.name === 'finish_turn'); for (let i = 0; i < turns; i++) await f.execute({}); return 'ok\nOPTIONS: a | b | c'; };
  let last = g.combat.turn.id; const flips = [];
  for (const action of [{ type: 'end' }, { type: 'say', text: 'I taunt it' }]) { g.seats.forEach(s => { s.hp = E.seatSheet(s).hpMax; }); await runTurn(g, last, action, eager(2)); flips.push(g.combat.turn.id !== last); last = g.combat.turn.id; }
  assert.deepEqual(flips, [true, true]);
});
test.after(() => { fake.closeAllConnections(); fake.close(); });
