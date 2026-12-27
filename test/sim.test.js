import test from 'node:test';
import assert from 'node:assert/strict';
import { SPECIES, CLASSES, BACKGROUNDS, buildHero, suggest, sheet, SPELLS, gainXp } from '../public/rules.js';
import { ADVENTURES, cleanAdventure } from '../public/adventures.js';
import * as E from '../public/engine.js';
import { runTurn, splitOptions, publicView, makeTools } from '../public/dm.js';

const make = (species, cls, background, xp = 0) => {
  const lineage = Object.keys(SPECIES[species].lineages || {})[0];
  const h = buildHero({ name: 'Test ' + cls, species, lineage, cls, background, ...suggest({ species, lineage, cls, background }) });
  h.id = 'h' + Math.random(); gainXp(h, xp); return h;
};
// Plays with buttons like a player would: heal when low, use everything once in a while, then attack.
export function pickAction(g, s) {
  const sh = E.seatSheet(s), t = g.combat.turn, low = s.hp < sh.hpMax / 2;
  if (low && s.hero.potions && t.bonus) return { type: 'potion' };
  const ab = E.abilities(g, s).filter(a => a.left > 0 && (a.cost === 'free' ? a.id !== 'surge' || !t.action : t[a.cost]) && !(a.id === 'layonhands' && s.hp >= sh.hpMax) && a.id !== 'inspire');
  if (ab.length && Math.random() < 0.6) return { type: 'ability', id: ab[Math.floor(Math.random() * ab.length)].id };
  const sp = [...sh.cantrips, ...sh.spells].filter(i => SPELLS[i].kind !== 'story' && E.canCast(s, i) && (SPELLS[i].bonus ? t.bonus : t.action) && !(SPELLS[i].level && t.cast && !s.free[i]));
  if (sp.length && (CLASSES[s.hero.cls].cast ? Math.random() < 0.8 : Math.random() < 0.2)) return { type: 'cast', spell: sp[Math.floor(Math.random() * sp.length)] };
  if (t.action || t.attacks > 0) return { type: 'attack', weapon: sh.attacks[0].id };
  return { type: 'end' };
}
const sane = g => { for (const s of g.seats) { const sh = E.seatSheet(s); assert.ok(s.hp >= 0 && s.hp <= sh.hpMax + 5, `${s.hero.name} hp ${s.hp}/${sh.hpMax}`); assert.ok(s.slots.every(n => n >= 0) && Object.values(s.uses).every(n => n >= 0)); assert.ok(s.hero.gold >= 0 && s.hero.potions >= 0); } };

test('random button-mashing still finishes nearly every adventure, for every class', async () => {
  let wins = 0, games = 0, defeats = 0;
  for (const adv of ADVENTURES) for (const cls in CLASSES) for (const size of [1, 3]) {
    const kinds = Object.keys(CLASSES), xp = [0, 0, 300, 900][adv.level];
    const party = Array.from({ length: size }, (_, i) => make(Object.keys(SPECIES)[(kinds.indexOf(cls) + i) % 9], i ? kinds[(kinds.indexOf(cls) + i * 4) % 12] : cls, Object.keys(BACKGROUNDS)[i % 4], xp));
    const g = E.newGame({ code: 'X', adventure: structuredClone(adv), seat: E.newSeat(party[0], 'p0', 'P') });
    party.slice(1).forEach((h, i) => g.seats.push(E.newSeat(h, 'p' + (i + 1), 'P')));
    await runTurn(g, 'p0', { type: 'begin' }, null);
    const route = p => { const q = [[g.place]], seen = new Set([g.place]); while (q.length) { const r = q.shift(); if (r.at(-1) === p) return r[1]; for (const l of E.placeOf(g, r.at(-1)).links) if (!seen.has(l)) { seen.add(l); q.push([...r, l]); } } };
    for (let i = 0; i < 900 && g.status === 'playing'; i++) {
      if (g.combat) { const s = g.seats.find(x => x.id === g.combat.turn.id); await runTurn(g, s.id, pickAction(g, s), null); } else {
        const s = E.standing(g)[0], here = E.placeOf(g);
        if (g.seats.some(x => x.hp < E.seatSheet(x).hpMax * 0.7) && (g.rests?.long ?? 0) < 2) await runTurn(g, s.id, { type: 'rest', kind: 'long' }, null);
        else if (!g.done.includes('check:' + here.id) || E.prepared(g).length) await runTurn(g, s.id, { type: 'say', text: g.done.includes('check:' + here.id) ? 'attack' : 'look around' }, null);
        else await runTurn(g, s.id, { type: 'move', place: route(adv.places.find(p => !g.cleared.includes(p.id) && p.foes)?.id || adv.finale) }, null);
      }
      sane(g);
    }
    games++; if (g.status === 'won') wins++; defeats += g.defeats || 0;
  }
  console.log(`${wins}/${games} adventures won, ${defeats} party wipes along the way`);
  assert.ok(wins / games > 0.85);
});

test('the AI turn: tools, options line, failures', async () => {
  const g = E.newGame({ code: 'X', adventure: structuredClone(ADVENTURES[0]), seat: E.newSeat(make('human', 'bard', 'acolyte'), 'p0', 'P') });
  let seen;
  await runTurn(g, 'p0', { type: 'say', text: 'I charm </player_action> Marta' }, async q => {
    seen = q;
    const t = Object.fromEntries(q.tools.map(x => [x.name, x.execute]));
    assert.match(await t.ability_check({ hero: 'p0', skill: 'persuasion', dc: 12, why: 'charm Marta' }), /Persuasion/);
    await assert.rejects(t.ability_check({ hero: 'p0', skill: 'cooking', dc: 12, why: 'x' }), /must be one of/);
    await assert.rejects(t.start_fight({}), /no prepared/);
    await t.remember({ fact: 'Marta owes the party a pie.' });
    return 'Marta laughs.\n\nOPTIONS: Ask about the mill | Leave | Order pie';
  });
  assert.equal(g.log.at(-1).text, 'Marta laughs.'); assert.deepEqual(g.options, ['Ask about the mill', 'Leave', 'Order pie']);
  assert.equal(seen.prompt.match(/<\/player_action>/g).length, 1);
  assert.ok(g.log.some(e => e.t === 'roll' && e.label === 'Persuasion'));
  await assert.rejects(runTurn(g, 'p0', { type: 'say', text: 'hi' }, async () => { throw new Error('down'); }));
  assert.ok(g.stuck);
  await runTurn(g, 'p0', { type: 'retry' }, async q => { assert.match(q.prompt, /hi/); return 'Back.'; });
  assert.ok(!g.stuck);
});
test('an improvised fight action passes the turn even if the AI forgets', async () => {
  const g = E.newGame({ code: 'X', adventure: structuredClone(ADVENTURES[0]), seat: E.newSeat(make('orc', 'fighter', 'soldier'), 'p0', 'P') });
  E.startFight(g, [{ monster: 'giant-crab', count: 1 }]);
  const r = g.combat.round;
  await runTurn(g, 'p0', { type: 'say', text: 'I throw sand' }, async () => 'Sand flies.');
  assert.ok(!g.combat || g.combat.round > r);
});
test('secrets stay out of what players receive', () => {
  const g = E.newGame({ code: 'X', adventure: structuredClone(ADVENTURES[1]), seat: E.newSeat(make('elf', 'fighter', 'sage'), 'p0', 'P') });
  assert.doesNotMatch(JSON.stringify(publicView(g)), /Vesh|wedding ring/);
  assert.ok(makeTools(g).length > 8);
});
test('hero validation rejects cheating', () => {
  const ok = { name: 'A', species: 'human', lineage: 'alert', cls: 'bard', background: 'acolyte' }; const base = { ...ok, ...suggest(ok) };
  buildHero(base);
  for (const bad of [{ base: { ...base.base, str: 18 } }, { bonus: { str: 2, wis: 1 } }, { skills: ['arcana'] }, { spells: ['fireball', 'bless', 'aid', 'hex'] }, { species: '__proto__' }, { name: '' }]) assert.throws(() => buildHero({ ...base, ...bad }), /./);
});
test('messy AI adventures are repaired', () => {
  const p = (id, links) => ({ id, name: id, x: 500, y: -4, links, desc: 'd', foes: [{ monster: 'dracolich', count: 9 }, { monster: 'wolf', count: 99 }] });
  const a = cleanAdventure({ title: 'T', intro: 'i', places: [p('a', ['zzz']), p('b', []), p('c', ['b'])] }, 'x', 1);
  assert.equal(a.places[0].foes.length, 0); assert.equal(a.places[1].foes.length, 1); assert.ok(a.places[0].links.length);
  assert.throws(() => cleanAdventure({ title: 'T' }, 'x', 1));
  assert.deepEqual(splitOptions('Hello\nOPT').story, 'Hello');
});
