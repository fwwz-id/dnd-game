// The game engine: dice, turns, spells, monsters. It changes a plain JSON
// `game` object and never talks to the network. The AI narrates what the
// engine decides; it never decides a die roll itself.
import { SPELLS, SKILLS, ABILITIES, MONSTERS, SPECIES, CLASSES, sheet, gainXp, signed, mod } from './rules.js';

export const dice = { random: Math.random };
export const d = sides => 1 + Math.floor(dice.random() * sides);
export function roll(expr, crit = false) {
  let total = 0; const rolls = [];
  for (const [, sign, n, s, flat] of String(expr).replace(/\s/g, '').matchAll(/([+-]?)(?:(\d+)d(\d+)|(\d+))/g)) {
    const k = sign === '-' ? -1 : 1;
    if (flat) total += k * +flat;
    else for (let i = 0; i < Math.min(40, +n) * (crit ? 2 : 1); i++) { const r = d(+s); rolls.push(r); total += k * r; }
  }
  return { total: Math.max(0, total), rolls };
}
const bad = m => { throw Object.assign(new Error(m), { status: 400 }); };
const uid = () => Math.floor(Math.random() * 2 ** 40).toString(36);
const alive = f => f.hp > 0 && !f.fled;
const has = (x, id) => x.effects.some(e => e.id === id);
const drop = (x, ...ids) => { x.effects = x.effects.filter(e => !ids.includes(e.id)); };
const HELPLESS = ['stunned', 'paralyzed', 'asleep'];

export function log(g, t, data) {
  const e = { id: ++g.seq, t, ...data };
  g.log.push(e);
  if (g.log.length > 240) g.log.splice(0, g.log.length - 240);
  return e;
}
const event = (g, text, more) => log(g, 'event', { text, fresh: true, ...more });

/* ---------- setting up ---------- */
export function newSeat(hero, id, player) {
  const s = sheet(hero);
  return { id, player, heroId: hero.id, hero: structuredClone(hero), hp: s.hpMax, temp: 0, slots: [...s.slots], free: { ...s.free }, uses: freshUses(hero, s), effects: [], conc: null, saves: [0, 0], dead: false, inspiration: !!SPECIES[hero.species].inspiration, armed: false };
}
function freshUses(h, s) {
  const u = {};
  if (h.cls === 'barbarian') u.rage = h.level >= 3 ? 3 : 2;
  if (h.cls === 'fighter') { u.secondwind = h.level >= 4 ? 3 : 2; if (h.level >= 2) u.surge = 1; }
  if (h.cls === 'bard') u.inspire = Math.max(1, s.mods.cha);
  if (h.cls === 'paladin') u.layonhands = 5 * h.level;
  if (h.cls === 'sorcerer') u.sorcery = 2;
  if (h.cls === 'wizard') u.recovery = 1;
  if (h.cls === 'monk' && h.level >= 2) u.focus = h.level;
  if (h.cls === 'cleric' && h.level >= 2) u.spark = 2;
  if (s.breath) u.breath = s.prof;
  if (s.giant) u.giant = s.prof;
  if (SPECIES[h.species].relentless) { u.relentless = 1; u.rush = s.prof; }
  return u;
}
export function newGame({ code, adventure, seat, lang = 'English', host }) {
  const g = { code, title: adventure.title, adventure, lang, host, seats: [seat], place: adventure.places[0].id, seen: [adventure.places[0].id], cleared: [], done: [], notes: [], log: [], seq: 0, combat: null, status: 'playing', busy: false, updated: Date.now() };
  return g;
}
export const seatSheet = s => sheet(s.hero, s.effects.map(e => e.id));
export const seatOf = (g, id) => g.seats.find(s => s.id === id) || bad('You are not in this game.');
export const placeOf = (g, id = g.place) => g.adventure.places.find(p => p.id === id);
export const standing = g => g.seats.filter(s => s.hp > 0 && !s.dead);

/* ---------- d20 rolls ---------- */
function d20({ bonus, adv = 0, lucky }) {
  const one = () => { let r = d(20); if (lucky && r === 1) r = d(20); return r; };
  const rolls = adv ? [one(), one()] : [one()];
  const pick = adv > 0 ? Math.max(...rolls) : Math.min(...rolls);
  return { rolls, pick, total: pick + bonus, nat20: pick === 20, nat1: pick === 1 };
}
const advFrom = (plus, minus) => (plus && !minus ? 1 : minus && !plus ? -1 : 0);
function heroRoll(s, bonus, plus, minus) {
  if (s.armed) { plus = true; s.armed = false; s.inspiration = false; }
  const adv = advFrom(plus, minus);
  return { adv, ...d20({ bonus, adv, lucky: SPECIES[s.hero.species].lucky }) };
}
const blessing = x => (has(x, 'bless') ? d(4) : 0);

export function check(g, s, skill, dc, { why = '', mode = 'normal' } = {}) {
  const sh = seatSheet(s), isSkill = Object.hasOwn(SKILLS, skill), ability = isSkill ? SKILLS[skill][1] : skill;
  if (!isSkill && !Object.hasOwn(ABILITIES, skill)) bad(`Unknown skill or ability: ${skill}`);
  dc = Math.min(30, Math.max(5, Math.round(dc) || 12));
  const bonus = isSkill ? sh.skills[skill] : sh.mods[skill];
  const r = heroRoll(s, bonus, mode === 'advantage' || (has(s, 'rage') && ability === 'str'), mode === 'disadvantage' || has(s, 'poisoned'));
  let total = r.total, extra = '';
  if (total < dc && s.inspired) { const b = d(6); total += b; s.inspired = false; extra = ` with a bardic d6 (${b})`; }
  const ok = total >= dc;
  log(g, 'roll', { fresh: true, who: s.hero.name, label: isSkill ? SKILLS[skill][0] : ABILITIES[skill], why, rolls: r.rolls, pick: r.pick, bonus: total - r.pick, total, dc, ok, adv: r.adv, text: `${s.hero.name} rolls ${isSkill ? SKILLS[skill][0] : ABILITIES[skill]}${extra}: ${total} against DC ${dc}, ${ok ? 'success' : 'failure'}.` });
  return { ok, total, dc, natural: r.pick };
}
export function heroSave(g, s, ability, dc, why = '', quiet = false) {
  const sh = seatSheet(s), sp = SPECIES[s.hero.species];
  const plus = (sp.mentalSaves && ['int', 'wis', 'cha'].includes(ability)) || (has(s, 'dodge') && ability === 'dex') || (has(s, 'rage') && ability === 'str') || (s.hero.cls === 'barbarian' && s.hero.level >= 2 && ability === 'dex');
  const r = heroRoll(s, sh.saves[ability] + blessing(s), plus, has(s, 'restrained') && ability === 'dex');
  const ok = r.total >= dc && !(HELPLESS.some(e => has(s, e)) && ['str', 'dex'].includes(ability));
  if (!quiet) log(g, 'roll', { fresh: true, who: s.hero.name, label: `${ABILITIES[ability]} save`, why, rolls: r.rolls, pick: r.pick, bonus: r.total - r.pick, total: r.total, dc, ok, adv: r.adv, text: `${s.hero.name} makes a ${ABILITIES[ability]} save: ${r.total} against DC ${dc}, ${ok ? 'success' : 'failure'}.` });
  return ok;
}
function foeSave(f, ability, dc) {
  const m = MONSTERS[f.type], i = ['str', 'dex', 'con', 'int', 'wis', 'cha'].indexOf(ability);
  if (HELPLESS.some(e => has(f, e)) && ['str', 'dex'].includes(ability)) return false;
  return d20({ bonus: mod(m.abilities[i]), adv: ability === 'dex' && has(f, 'restrained') ? -1 : 0 }).total >= dc;
}

/* ---------- hit points ---------- */
export function hurtHero(g, s, amount, type = '', source = '') {
  if (s.dead || amount <= 0) return 0;
  const sh = seatSheet(s);
  if (sh.resist.includes(type) || (has(s, 'rage') && ['bludgeoning', 'piercing', 'slashing'].includes(type))) amount = Math.floor(amount / 2);
  if (sh.giant === 'stone' && s.uses.giant > 0 && amount >= 5 && s.hp > 0) { s.uses.giant--; const b = d(12) + sh.mods.con; amount = Math.max(0, amount - b); event(g, `${s.hero.name}’s skin turns to stone and shrugs off ${b} damage.`); }
  const soaked = Math.min(s.temp, amount); s.temp -= soaked;
  const left = amount - soaked;
  if (s.hp <= 0) { s.saves[1]++; if (s.saves[1] >= 3) die(g, s); return amount; }
  s.hp = Math.max(0, s.hp - left);
  if (has(s, 'asleep')) drop(s, 'asleep');
  if (s.hp === 0 && s.uses.relentless) { s.uses.relentless = 0; s.hp = 1; event(g, `${s.hero.name} refuses to fall and stays up with 1 HP.`); }
  if (s.hp === 0) { s.saves = [0, 0]; endConc(g, s); drop(s, 'rage', 'dodge'); event(g, `${s.hero.name} falls unconscious${source ? ` to ${source}` : ''}.`, { tone: 'bad' }); }
  else if (s.conc && !heroSave(g, s, 'con', Math.max(10, Math.floor(amount / 2)), '', true)) { event(g, `${s.hero.name} loses concentration on ${SPELLS[s.conc].name}.`); endConc(g, s); }
  return amount;
}
export function healHero(g, s, amount) {
  if (s.dead) return 0;
  const max = seatSheet(s).hpMax + (has(s, 'aid') ? 5 : 0), before = s.hp;
  s.hp = Math.min(max, s.hp + Math.max(0, amount)); s.saves = [0, 0];
  return s.hp - before;
}
function die(g, s) { s.dead = true; event(g, `${s.hero.name} is out of this adventure. The hero survives in your roster.`, { tone: 'bad' }); }
function endConc(g, s) {
  if (!s.conc) return;
  const src = s.id; s.conc = null;
  for (const x of [...g.seats, ...(g.combat?.foes || [])]) x.effects = x.effects.filter(e => !(e.src === src && e.conc));
}
export function hurtFoe(g, f, amount, type) {
  const m = MONSTERS[f.type];
  if (m.immune?.includes(type)) amount = 0;
  else if (m.resist?.includes(type)) amount = Math.floor(amount / 2);
  else if (m.weak?.includes(type)) amount *= 2;
  f.hp -= amount;
  if (amount > 0) drop(f, 'asleep');
  if (f.hp <= 0 && m.fortitude && amount > 0 && type !== 'radiant' && foeSave(f, 'con', 5 + amount)) { f.hp = 1; event(g, `${f.name} should be down, but keeps coming.`); }
  if (f.hp <= 0) { f.hp = 0; f.effects = []; event(g, `${f.name} is defeated.`, { tone: 'good' }); }
  return amount;
}

/* ---------- fights ---------- */
export function startFight(g, groups) {
  if (g.combat) bad('A fight is already going on.');
  // The rules expect a party. Alone, a hero faces weaker foes that attack once.
  const foes = [], ease = { 1: 0.6, 2: 0.85 }[g.seats.length] || 1;
  for (const { monster, count = 1, name } of groups) {
    if (!Object.hasOwn(MONSTERS, monster)) bad(`Unknown monster "${monster}". Use one of: ${Object.keys(MONSTERS).join(', ')}`);
    const m = MONSTERS[monster], n = Math.min(8, Math.max(1, Math.trunc(count) || 1));
    for (let i = 0; i < n && foes.length < 10; i++) {
      const label = String(name || m.name).slice(0, 40);
      foes.push({ id: 'f' + uid(), type: monster, name: n > 1 ? `${label} ${i + 1}` : label, hp: Math.ceil(m.hp * ease), max: Math.ceil(m.hp * ease), effects: [], breath: !!m.breath });
    }
  }
  if (!foes.length) bad('A fight needs at least one foe.');
  const order = [];
  for (const s of standing(g)) order.push({ id: s.id, hero: true, init: d(20) + seatSheet(s).init });
  const foeInit = {};
  for (const f of foes) { foeInit[f.type] ??= d(20) + mod(MONSTERS[f.type].abilities[1]); order.push({ id: f.id, init: foeInit[f.type] }); }
  order.sort((a, b) => b.init - a.init || (b.hero ? 1 : 0) - (a.hero ? 1 : 0));
  g.combat = { foes, order, at: -1, round: 1, turn: null };
  event(g, `Roll for initiative! ${foes.map(f => f.name).join(', ')} attack${foes.length === 1 ? 's' : ''}.`, { tone: 'fight' });
  advance(g);
}
const freshTurn = s => ({ id: s.id, action: 1, bonus: 1, attacks: 0, sneak: false, cast: false, savage: false });

function advance(g) {
  for (let guard = 0; guard < 400 && g.combat; guard++) {
    const c = g.combat;
    if (over(g)) return;
    c.at++;
    if (c.at >= c.order.length) { c.at = 0; c.round++; }
    const o = c.order[c.at];
    if (!o.hero) { const f = c.foes.find(x => x.id === o.id); if (f && alive(f)) foeTurn(g, f); continue; }
    const s = g.seats.find(x => x.id === o.id);
    if (!s || s.dead) continue;
    if (s.hp <= 0) { deathSave(g, s); if (s.hp <= 0) continue; }
    drop(s, 'dodge', 'reckless');
    if (has(s, 'heroism')) s.temp = Math.max(s.temp, seatSheet(s).mods.cha, 1);
    if (HELPLESS.some(e => has(s, e))) { event(g, `${s.hero.name} cannot act this turn.`); drop(s, ...HELPLESS); continue; }
    c.turn = freshTurn(s);
    return;
  }
}
function deathSave(g, s) {
  const r = d(20);
  if (r === 20) { s.hp = 1; s.saves = [0, 0]; event(g, `${s.hero.name} rolls a natural 20 and gets back up with 1 HP!`, { tone: 'good' }); return; }
  if (r >= 10) s.saves[0]++; else s.saves[1] += r === 1 ? 2 : 1;
  event(g, `${s.hero.name} makes a death save: ${r}, ${r >= 10 ? 'success' : 'failure'} (${Math.min(3, s.saves[0])} good, ${Math.min(3, s.saves[1])} bad).`);
  if (s.saves[1] >= 3) die(g, s);
  else if (s.saves[0] >= 3) { s.hp = 1; s.saves = [0, 0]; event(g, `${s.hero.name} steadies and comes round with 1 HP.`, { tone: 'good' }); }
}
function over(g) {
  const c = g.combat;
  if (!c.foes.some(alive)) {
    const xp = Math.floor(c.foes.filter(f => !f.fled).reduce((a, f) => a + MONSTERS[f.type].xp, 0) / Math.max(1, g.seats.length));
    if (!g.cleared.includes(g.place)) g.cleared.push(g.place);
    endFight(g); event(g, `The fight is won. Everyone gains ${xp} XP.`, { tone: 'good' });
    giveXp(g, xp);
    for (const s of g.seats) if (s.hp <= 0 && !s.dead) { s.hp = 1; s.saves = [0, 0]; }
    return true;
  }
  if (!standing(g).length) {
    endFight(g); setback(g);
    return true;
  }
  return false;
}
/** Everyone is down. Friendly table rule: the party wakes up somewhere safe, poorer. */
function setback(g) {
  const start = g.adventure.places[0].id;
  let lost = 0;
  for (const s of g.seats) { const l = Math.floor(s.hero.gold / 2); lost += l; s.hero.gold -= l; s.dead = false; s.effects = []; s.conc = null; s.saves = [0, 0]; const sh = seatSheet(s); s.hp = sh.hpMax; s.slots = [...sh.slots]; s.free = { ...sh.free }; s.uses = freshUses(s.hero, sh); }
  g.place = start; g.defeats = (g.defeats || 0) + 1;
  event(g, `The whole party is down. They wake the next day, patched up, back at ${placeOf(g).name}, ${lost} gold poorer. The danger is still out there.`, { tone: 'bad' });
}
export function endFight(g) {
  g.combat = null;
  for (const s of g.seats) { drop(s, 'rage', 'dodge', 'reckless', 'restrained', 'paralyzed', 'stunned', 'asleep', 'prone', 'poisoned', 'bless', 'faith', 'heroism', 'hidden', 'sorcery'); s.conc = null; s.temp = 0; }
}
export function giveXp(g, xp) {
  for (const s of g.seats) {
    const before = sheet(s.hero);
    for (const up of gainXp(s.hero, xp)) {
      const now = sheet(s.hero);
      s.hp = Math.min(now.hpMax, Math.max(0, s.hp) + now.hpMax - before.hpMax);
      s.slots = [...now.slots]; s.uses = freshUses(s.hero, now);
      event(g, `${s.hero.name} reaches level ${up.level}! ${up.got.length ? 'Gained ' + up.got.join(', ') + '.' : ''}`, { tone: 'good' });
    }
  }
}

/* ---------- monsters ---------- */
function foeTurn(g, f) {
  const m = MONSTERS[f.type];
  if (HELPLESS.some(e => has(f, e))) {
    event(g, `${f.name} cannot act.`);
    f.effects = f.effects.filter(e => !(HELPLESS.includes(e.id) && (e.once || foeSave(f, 'wis', e.dc || 10))));
    return;
  }
  const targets = standing(g);
  if (!targets.length) return;
  if (m.breath) {
    if (!f.breath && d(6) >= 5) f.breath = true;
    if (f.breath) {
      f.breath = false;
      const dmg = Math.ceil(roll(m.breath.dmg).total * (g.seats.length === 1 ? 0.5 : 1));
      event(g, `${f.name} uses ${m.breath.name}!`, { tone: 'fight' });
      for (const s of targets.slice(0, 3)) { const ok = heroSave(g, s, m.breath.save, m.breath.dc, m.breath.name); const n = hurtHero(g, s, ok ? Math.floor(dmg / 2) : dmg, m.breath.type, f.name); event(g, `${s.hero.name} takes ${n} ${m.breath.type} damage.`); }
      return;
    }
  }
  for (let i = 0; i < (g.seats.length === 1 ? 1 : m.count); i++) {
    const live = standing(g); if (!live.length) return;
    const s = live[Math.floor(dice.random() * live.length)], a = m.attacks[0], sh = seatSheet(s);
    const plus = has(s, 'reckless') || has(s, 'restrained') || HELPLESS.some(e => has(s, e)), minus = has(s, 'dodge') || has(f, 'restrained') || has(f, 'poisoned') || has(f, 'prone') || has(f, 'sapped');
    const r = d20({ bonus: a.hit, adv: advFrom(plus, minus) });
    drop(f, 'sapped');
    if (!r.nat20 && (r.nat1 || r.total < sh.ac)) { event(g, `${f.name} attacks ${s.hero.name} with its ${a.name.toLowerCase()} and misses (${r.total} against AC ${sh.ac}).`); continue; }
    let n = hurtHero(g, s, roll(a.dmg, r.nat20).total, a.type, f.name);
    if (a.plus) n += hurtHero(g, s, roll(a.plus, r.nat20).total, a.plusType, f.name);
    event(g, `${f.name} ${r.nat20 ? 'lands a critical hit on' : 'hits'} ${s.hero.name} for ${n} damage (${a.name.toLowerCase()}, ${r.total} against AC ${sh.ac}).`, { tone: 'bad' });
  }
  drop(f, 'prone', 'poisoned');
  f.effects = f.effects.filter(e => !(e.id === 'restrained' && foeSave(f, 'str', e.dc || 10)));
}

/* ---------- hero turns ---------- */
const foeBy = (g, id) => g.combat?.foes.find(f => f.id === id && alive(f)) || g.combat?.foes.find(alive) || bad('There is no foe to target.');
const seatBy = (g, id, self) => g.seats.find(s => s.id === id && !s.dead) || self;
export const isTurn = (g, s) => !!g.combat && g.combat.turn?.id === s.id;

function strike(g, s, f, a, { spell = false, extraDmg = 0 } = {}) {
  const sh = seatSheet(s), t = g.combat.turn;
  const helpless = HELPLESS.some(e => has(f, e));
  const plus = helpless || ['outlined', 'restrained', 'exposed', 'vexed'].some(e => has(f, e)) || (has(f, 'prone') && !a.ranged) || has(s, 'hidden') || (has(s, 'reckless') && a.ability === 'str') || (spell && has(s, 'sorcery'));
  const minus = has(s, 'poisoned') || has(s, 'restrained') || (has(f, 'prone') && a.ranged);
  const r = heroRoll(s, a.hit + blessing(s), plus, minus);
  drop(f, 'exposed', 'vexed'); drop(s, 'hidden');
  const ac = MONSTERS[f.type].ac, hit = r.nat20 || (!r.nat1 && r.total >= ac), crit = hit && (r.nat20 || (helpless && !a.ranged && !spell));
  const card = log(g, 'roll', { fresh: true, attack: true, who: s.hero.name, label: a.name, why: `against ${f.name}`, rolls: r.rolls, pick: r.pick, bonus: r.total - r.pick, total: r.total, dc: ac, ok: hit, crit, adv: r.adv, text: '' });
  if (!hit) {
    let graze = 0;
    if (a.mastery === 'graze' && a.bonus > 0) graze = hurtFoe(g, f, a.bonus, a.type);
    card.text = `${s.hero.name} attacks ${f.name} with ${a.name}: ${r.total}, a miss${graze ? `, but grazes for ${graze}` : ''}.`;
    return false;
  }
  let dmg = roll(a.dmg, crit).total;
  if (!spell && sh.savage && !t.savage) { t.savage = true; dmg = Math.max(dmg, roll(a.dmg, crit).total); }
  dmg += (a.bonus || 0) + extraDmg;
  if (!spell && has(s, 'rage') && a.ability === 'str') dmg += 2;
  const notes = [];
  if (!spell && s.hero.cls === 'rogue' && !t.sneak && (a.finesse || a.ranged) && (r.adv > 0 || (r.adv === 0 && standing(g).length > 1))) { t.sneak = true; const x = roll(`${Math.ceil(s.hero.level / 2)}d6`, crit).total; dmg += x; notes.push(`${x} sneak attack`); }
  if (!spell && a.smite) { const x = roll(`${a.smite + 1 + (MONSTERS[f.type].kind === 'undead' ? 1 : 0)}d8`, crit).total; dmg += x; notes.push(`${x} radiant smite`); }
  if (sh.giant && s.uses.giant > 0 && !spell && !t.giant && sh.giant !== 'stone') {
    t.giant = true; s.uses.giant--;
    if (sh.giant === 'hill') { f.effects.push({ id: 'prone' }); notes.push('knocked prone'); } else { const x = roll(sh.giant === 'fire' ? '1d10' : '1d6', crit).total; dmg += x; notes.push(`${x} ${sh.giant === 'fire' ? 'fire' : 'cold'}`); }
  }
  if (f.effects.some(e => e.id === 'marked' && e.src === s.id)) { const x = roll('1d6', crit).total; dmg += x; notes.push(`${x} from your mark`); }
  // The card comes before "is defeated", so work out the text first.
  card.text = `${s.hero.name} ${crit ? 'lands a critical hit on' : 'hits'} ${f.name} with ${a.name} for ${dmg} damage${notes.length ? ` (${notes.join(', ')})` : ''}.`;
  const dealt = hurtFoe(g, f, dmg, a.type);
  if (dealt !== dmg) card.text = card.text.replace(`for ${dmg} damage`, `for ${dealt} damage after its ${dealt > dmg ? 'weakness' : 'resistance'}`);
  card.dmg = dealt;
  if (alive(f)) {
    if (a.mastery === 'vex') f.effects.push({ id: 'vexed' });
    if (a.mastery === 'sap') f.effects.push({ id: 'sapped' });
    if (a.mastery === 'topple' && !foeSave(f, 'con', 8 + sh.prof + a.bonus)) { f.effects.push({ id: 'prone' }); event(g, `${f.name} is knocked prone.`); }
    if (a.rider) f.effects.push({ id: a.rider });
  }
  if (a.drain) healHero(g, s, Math.floor(dealt / 2));
  return true;
}
function setConc(g, s, spell) { endConc(g, s); s.conc = spell; }
function paySlot(s, spell, want) {
  if (spell.level === 0) return 0;
  const id = Object.keys(SPELLS).find(k => SPELLS[k] === spell);
  if (s.free[id] > 0 && !(want > spell.level)) { s.free[id]--; return spell.level; }
  let l = Math.max(spell.level, Math.trunc(want) || 0);
  while (l <= s.slots.length && !(s.slots[l - 1] > 0)) l++;
  if (l > s.slots.length) bad(`No spell slots left for ${spell.name}.`);
  s.slots[l - 1]--;
  return l;
}
/** For spells a player describes in words instead of pressing the button. */
export function spendSpell(g, s, id) {
  const sh = seatSheet(s);
  if (!Object.hasOwn(SPELLS, id) || ![...sh.cantrips, ...sh.spells].includes(id)) bad(`${s.hero.name} does not know that spell.`);
  paySlot(s, SPELLS[id]); event(g, `${s.hero.name} casts ${SPELLS[id].name}.`);
}
export const canCast = (s, id) => { const sp = SPELLS[id]; return sp.level === 0 || s.free[id] > 0 || s.slots.some((n, i) => n > 0 && i + 1 >= sp.level); };

function cast(g, s, act) {
  const sh = seatSheet(s), id = act.spell;
  if (![...sh.cantrips, ...sh.spells].includes(id)) bad('Your hero does not know that spell.');
  const sp = SPELLS[id], t = g.combat?.turn;
  if (sp.kind === 'story') { const l = paySlot(s, sp, act.slot); event(g, `${s.hero.name} casts ${sp.name}.`); return { story: true, level: l }; }
  if (!g.combat && !['heal', 'ward'].includes(sp.kind)) { paySlot(s, sp, act.slot); event(g, `${s.hero.name} casts ${sp.name}.`); return { story: true }; }
  if (t) {
    if (sp.bonus ? !t.bonus : !t.action) bad(sp.bonus ? 'You have used your bonus action.' : 'You have used your action.');
    if (sp.level && t.cast && !s.free[id]) bad('Only one spell slot per turn.');
  }
  if (sp.kind === 'mark' && !g.combat) bad('Save that for a fight.');
  const main = ['attack', 'save', 'missile', 'control', 'mark'].includes(sp.kind) ? foeBy(g, act.target) : null;
  const lvl = paySlot(s, sp, act.slot), up = Math.max(0, lvl - sp.level);
  if (t) { if (sp.bonus) t.bonus = 0; else { t.action = 0; t.attacks = 0; } if (sp.level) t.cast = true; }
  if (sp.conc) setConc(g, s, id);
  const dc = sh.spellDC + (has(s, 'sorcery') ? 1 : 0);
  const cantripDice = sp.level === 0 && s.hero.level >= 5 && !sp.beams ? sp.dmg?.replace(/^\d+/, n => n * 2) : sp.dmg;
  const amount = cantripDice + (sp.up && up ? Array(up).fill('+' + sp.up).join('') : '');
  const group = n => [main, ...g.combat.foes.filter(f => alive(f) && f !== main)].slice(0, n);
  if (sp.kind === 'attack') {
    for (let i = 0; i < (sp.beams && s.hero.level >= 5 ? 2 : 1); i++) { const f = alive(main) ? main : g.combat.foes.find(alive); if (f) strike(g, s, f, { name: sp.name, hit: sh.spellHit, dmg: amount, bonus: sp.addMod ? sh.spellMod : 0, type: sp.type, ranged: true, rider: sp.rider, drain: sp.drain }, { spell: true }); }
  } else if (sp.kind === 'save') {
    event(g, `${s.hero.name} casts ${sp.name} (${ABILITIES[sp.save]} save, DC ${dc}).`);
    const dmg = roll(amount).total;
    for (const f of group(sp.targets || 1)) {
      const ok = foeSave(f, sp.save, dc), n = ok ? (sp.half ? Math.floor(dmg / 2) : 0) : dmg;
      event(g, `${f.name} ${ok ? 'resists' : 'fails the save'}${n ? ` and takes ${n} ${sp.type} damage` : ''}.`);
      if (!ok && sp.rider) f.effects.push({ id: sp.rider });
      if (n) hurtFoe(g, f, n, sp.type);
    }
  } else if (sp.kind === 'missile') {
    const n = 3 + up; let f = main;
    const dmg = roll(`${n}d4+${n}`).total;
    event(g, `${s.hero.name}’s ${n} magic missiles slam into ${f.name} for ${dmg} force damage.`); hurtFoe(g, f, dmg, 'force');
  } else if (sp.kind === 'heal') {
    for (const x of sp.party ? g.seats.filter(q => !q.dead) : [seatBy(g, act.target, s)]) { const n = healHero(g, x, roll(amount).total + sh.spellMod); event(g, `${s.hero.name} casts ${sp.name}. ${x.hero.name} regains ${n} HP.`, { tone: 'good' }); }
  } else if (sp.kind === 'ward') {
    const who = sp.party ? g.seats.filter(q => !q.dead).slice(0, 3 + up) : [sp.self ? s : seatBy(g, act.target, s)];
    for (const x of who) { if (sp.effect === 'aid' && !has(x, 'aid')) x.hp += 5; drop(x, sp.effect); x.effects.push({ id: sp.effect, src: s.id, conc: !!sp.conc }); }
    event(g, `${s.hero.name} casts ${sp.name} on ${who.map(x => x.hero.name).join(', ')}.`, { tone: 'good' });
  } else if (sp.kind === 'control') {
    event(g, `${s.hero.name} casts ${sp.name} (${ABILITIES[sp.save]} save, DC ${dc}).`);
    for (const f of group((sp.max || 1) + (sp.humanoid ? up : 0))) {
      const immune = sp.humanoid && !MONSTERS[f.type].humanoid, ok = immune || foeSave(f, sp.save, dc);
      event(g, `${f.name} ${immune ? 'is not humanoid, so nothing happens' : ok ? 'resists' : `is ${sp.effect}`}.`);
      if (!ok) f.effects.push({ id: sp.effect, src: s.id, conc: !!sp.conc, once: !!sp.once, dc });
    }
  } else if (sp.kind === 'mark') {
    main.effects.push({ id: 'marked', src: s.id, conc: true }); event(g, `${s.hero.name} marks ${main.name} with ${sp.name}.`);
  }
  return {};
}

/** Class and species abilities the player can press. */
export function abilities(g, s) {
  const h = s.hero, u = s.uses, out = [], fight = !!g.combat;
  const add = (id, name, cost, left, note, target) => out.push({ id, name, cost, left, note, target });
  if (u.rage != null && fight && !has(s, 'rage')) add('rage', 'Rage', 'bonus', u.rage, 'Resist weapon damage and hit harder');
  if (h.cls === 'barbarian' && h.level >= 2 && fight && !has(s, 'reckless')) add('reckless', 'Reckless attack', 'free', 1, 'Advantage on Strength attacks, but foes get it on you');
  if (u.secondwind != null) add('secondwind', 'Second Wind', 'bonus', u.secondwind, `Heal 1d10+${h.level}`);
  if (u.surge != null && fight) add('surge', 'Action Surge', 'free', u.surge, 'Take another action');
  if (u.inspire != null && g.seats.length > 1) add('inspire', 'Bardic Inspiration', 'bonus', u.inspire, 'Give a friend a d6', 'ally');
  if (u.layonhands != null) add('layonhands', 'Lay on Hands', 'bonus', u.layonhands, `${u.layonhands} HP in the pool`, 'ally');
  if (u.sorcery != null && fight && !has(s, 'sorcery')) add('sorcery', 'Innate Sorcery', 'bonus', u.sorcery, 'Advantage on spell attacks');
  if (h.cls === 'monk' && fight) add('fist', 'Extra strike', 'bonus', 1, 'One unarmed strike', 'foe');
  if (u.focus != null && fight) add('flurry', 'Flurry of Blows', 'bonus', u.focus, 'Two unarmed strikes', 'foe');
  if (u.spark != null) add('spark', 'Divine Spark', 'action', u.spark, 'Heal a friend for 1d8 + Wisdom', 'ally');
  if (h.cls === 'rogue' && fight && !has(s, 'hidden')) add('hide', 'Hide', h.level >= 2 ? 'bonus' : 'action', 1, 'Stealth DC 15 for advantage on your next attack');
  if (u.breath != null && fight) add('breath', 'Breath weapon', 'action', u.breath, `${h.level >= 5 ? 2 : 1}d10 to up to three foes`, 'foe');
  if (u.rush != null && fight) add('rush', 'Adrenaline Rush', 'bonus', u.rush, 'Gain temporary hit points');
  return out;
}
function useAbility(g, s, act) {
  const a = abilities(g, s).find(x => x.id === act.id) || bad('You cannot use that now.');
  const t = g.combat?.turn, h = s.hero, sh = seatSheet(s), n = h.name;
  if (!(a.left > 0)) bad(`${a.name} is used up. Rest to get it back.`);
  if (t && a.cost !== 'free' && !t[a.cost]) bad(a.cost === 'bonus' ? 'You have used your bonus action.' : 'You have used your action.');
  if (t && a.cost !== 'free') { t[a.cost] = 0; if (a.cost === 'action') t.attacks = 0; }
  const spend = (k, v = 1) => { s.uses[k] -= v; };
  const fists = sh.attacks.find(x => x.id === 'unarmed');
  switch (a.id) {
    case 'rage': spend('rage'); s.effects.push({ id: 'rage' }); event(g, `${n} flies into a rage!`); break;
    case 'reckless': s.effects.push({ id: 'reckless' }); event(g, `${n} throws caution away.`); break;
    case 'secondwind': spend('secondwind'); event(g, `${n} catches a second wind and regains ${healHero(g, s, d(10) + h.level)} HP.`, { tone: 'good' }); break;
    case 'surge': spend('surge'); t.action = 1; t.attacks = 0; event(g, `${n} surges into another action!`); break;
    case 'inspire': { const x = seatBy(g, act.target, null); if (!x || x === s) bad('Choose a friend to inspire.'); spend('inspire'); x.inspired = true; event(g, `${n} inspires ${x.hero.name} with a d6.`, { tone: 'good' }); break; }
    case 'layonhands': { const x = seatBy(g, act.target, s), need = seatSheet(x).hpMax - x.hp, v = Math.min(need, s.uses.layonhands); if (v <= 0) bad('They are already at full health.'); spend('layonhands', v); healHero(g, x, v); event(g, `${n} lays on hands. ${x.hero.name} regains ${v} HP.`, { tone: 'good' }); break; }
    case 'sorcery': spend('sorcery'); s.effects.push({ id: 'sorcery' }); event(g, `Magic crackles around ${n}.`); break;
    case 'fist': strike(g, s, foeBy(g, act.target), fists); break;
    case 'flurry': spend('focus'); for (let i = 0; i < 2 && g.combat.foes.some(alive); i++) strike(g, s, foeBy(g, act.target), fists); break;
    case 'spark': { const x = seatBy(g, act.target, s); spend('spark'); event(g, `${n} channels a divine spark. ${x.hero.name} regains ${healHero(g, x, d(8) + sh.mods.wis)} HP.`, { tone: 'good' }); break; }
    case 'hide': if (check(g, s, 'stealth', 15, { why: 'to hide' }).ok) s.effects.push({ id: 'hidden' }); break;
    case 'breath': { spend('breath'); const dc = 8 + sh.mods.con + sh.prof, dmg = roll(`${h.level >= 5 ? 2 : 1}d10`).total, first = foeBy(g, act.target); event(g, `${n} breathes ${sh.breath}!`, { tone: 'fight' }); for (const f of [first, ...g.combat.foes.filter(x => alive(x) && x !== first)].slice(0, 3)) { const ok = foeSave(f, 'dex', dc), v = ok ? Math.floor(dmg / 2) : dmg; event(g, `${f.name} takes ${v} ${sh.breath} damage.`); hurtFoe(g, f, v, sh.breath); } break; }
    case 'rush': spend('rush'); s.temp = Math.max(s.temp, sh.prof); event(g, `${n} rushes with adrenaline and gains ${sh.prof} temporary HP.`); break;
  }
}
export function drinkPotion(g, s, target) {
  if (!(s.hero.potions > 0)) bad('No healing potions left.');
  const t = g.combat?.turn; if (t) { if (!t.bonus) bad('You have used your bonus action.'); t.bonus = 0; }
  s.hero.potions--;
  const x = seatBy(g, target, s), n = healHero(g, x, roll('2d4+2').total);
  event(g, x === s ? `${s.hero.name} drinks a healing potion and regains ${n} HP.` : `${s.hero.name} gives ${x.hero.name} a healing potion. They regain ${n} HP.`, { tone: 'good' });
}
export function endTurn(g) { if (g.combat) { g.combat.turn = null; advance(g); } }

/** A button press. Returns { ended } when the turn passed and there is something to narrate. */
export function heroAct(g, s, act) {
  if (act.type === 'inspiration') { if (!s.inspiration) bad('No Heroic Inspiration right now.'); s.armed = !s.armed; return { ended: false }; }
  if (s.hp <= 0) bad(`${s.hero.name} is unconscious.`);
  const c = g.combat;
  if (c && !isTurn(g, s)) bad('Wait for your turn.');
  if (act.type === 'end') { if (!c) bad('There is no fight right now.'); endTurn(g); return { ended: true }; }
  if (act.type === 'potion') { drinkPotion(g, s, act.target); }
  else if (act.type === 'ability') useAbility(g, s, act);
  else if (act.type === 'cast') { const r = cast(g, s, act); if (r.story) return { ended: false, story: true }; }
  else if (act.type === 'attack') {
    if (!c) bad('There is nothing to attack. Tell the narrator what you do instead.');
    const t = c.turn, sh = seatSheet(s), a = sh.attacks.find(x => x.id === act.weapon) || sh.attacks[0], f = foeBy(g, act.target);
    if (!t.action && !t.attacks) bad('You have used your action.');
    let smite = 0;
    if (act.smite) { if (s.hero.cls !== 'paladin' || s.hero.level < 2) bad('Divine Smite comes at paladin level 2.'); if (!t.bonus) bad('You have used your bonus action.'); smite = s.slots.findIndex(n => n > 0) + 1; if (!smite) bad('No spell slots left to smite.'); }
    if (t.action) { t.action = 0; t.attacks = sh.attacksPerTurn; }
    t.attacks--;
    if (strike(g, s, f, { ...a, smite }) && smite) { s.slots[smite - 1]--; t.bonus = 0; }
  } else if (act.type === 'dodge') {
    if (!c) bad('There is no fight right now.'); if (!c.turn.action) bad('You have used your action.');
    c.turn.action = 0; s.effects.push({ id: 'dodge' }); event(g, `${s.hero.name} focuses on defence.`);
  } else bad('Unknown action.');
  if (!g.combat) return { ended: !!c };
  if (over(g)) return { ended: true };
  if (!moreToDo(g, s)) { endTurn(g); return { ended: true }; }
  return { ended: false };
}
function moreToDo(g, s) {
  const t = g.combat.turn; if (!t) return false;
  if (t.action || t.attacks > 0) return true;
  if (abilities(g, s).some(a => a.id === 'surge' && a.left > 0)) return true;
  if (!t.bonus) return false;
  if (s.hero.potions > 0 && s.hp < seatSheet(s).hpMax / 2) return true;
  if (abilities(g, s).some(a => a.cost === 'bonus' && a.left > 0 && a.id !== 'secondwind')) return true;
  const sh = seatSheet(s);
  const hurt = g.seats.some(x => !x.dead && x.hp < seatSheet(x).hpMax);
  return !t.cast && sh.spells.some(id => SPELLS[id].bonus && canCast(s, id) && (SPELLS[id].kind !== 'heal' || hurt) && !(SPELLS[id].conc && s.conc === id));
}

/* ---------- between fights ---------- */
export function rest(g, kind) {
  if (g.combat) bad('No resting in the middle of a fight.');
  g.rests ??= { short: 0, long: 0 };
  if (kind === 'long' && g.rests.long >= 2) bad('There is no time for another long rest in this adventure.');
  if (kind === 'short' && g.rests.short >= 3) bad('The party has rested enough. Press on, or take a long rest.');
  g.rests[kind]++; if (kind === 'long') g.rests.short = 0;
  for (const s of g.seats) {
    if (s.dead) continue;
    const sh = seatSheet(s), c = CLASSES[s.hero.cls];
    if (kind === 'long') { s.hp = sh.hpMax; s.slots = [...sh.slots]; s.free = { ...sh.free }; s.uses = freshUses(s.hero, sh); s.effects = []; s.inspiration ||= !!SPECIES[s.hero.species].inspiration; } else {
      healHero(g, s, roll(`${Math.ceil(s.hero.level / 2)}d${c.hd}`).total + sh.mods.con * Math.ceil(s.hero.level / 2));
      const full = freshUses(s.hero, sh);
      for (const k of ['rage', 'secondwind', 'spark']) if (full[k]) s.uses[k] = Math.min(full[k], (s.uses[k] || 0) + 1);
      for (const k of ['surge', 'focus']) if (full[k]) s.uses[k] = full[k];
      if (c.pact) s.slots = [...sh.slots];
      if (s.uses.recovery) { let n = Math.ceil(s.hero.level / 2); for (let i = Math.min(n, s.slots.length); i >= 1; i--) while (n >= i && s.slots[i - 1] < sh.slots[i - 1]) { s.slots[i - 1]++; n -= i; } s.uses.recovery = 0; }
    }
  }
  event(g, kind === 'long' ? 'The party takes a long rest. Everything is restored.' : 'The party takes a short rest and patches up.', { tone: 'good' });
}
export const reachable = g => (g.combat ? [] : placeOf(g).links.filter(id => placeOf(g, id)));
export function travel(g, id) {
  if (g.combat) bad('You cannot leave in the middle of a fight.');
  if (!reachable(g).includes(id)) bad(`You cannot get there directly from here. Reachable: ${reachable(g).join(', ')}`);
  g.place = id; const first = !g.seen.includes(id); if (first) g.seen.push(id);
  event(g, `The party travels to ${placeOf(g).name}.`, { tone: 'move' });
  return first;
}
/** The encounter written for this place, scaled to the party. */
export function prepared(g, place = placeOf(g)) {
  if (!place.foes?.length || g.cleared.includes(place.id)) return [];
  const extra = g.seats.length - 1 + Math.floor((Math.max(...g.seats.map(s => s.hero.level)) - (g.adventure.level || 1)) / 2);
  return place.foes.map(f => ({ monster: f.monster, name: f.name, count: Math.min(6, (f.count ?? 1) + Math.round((f.perHero || 0) * Math.max(0, extra))) })).filter(f => f.count > 0);
}
export function finish(g, outcome, epilogue = '') {
  if (g.status !== 'playing') return;
  if (g.combat) endFight(g);
  g.status = outcome === 'victory' ? 'won' : 'lost'; g.epilogue = String(epilogue).slice(0, 400);
  if (g.status === 'won') {
    const xp = g.adventure.reward?.xp ?? 200, gold = g.adventure.reward?.gold ?? 25;
    for (const s of g.seats) { s.hero.gold += gold; s.hero.victories = (s.hero.victories || 0) + 1; }
    event(g, `Adventure complete! Everyone earns ${xp} XP and ${gold} gold.`, { tone: 'good' }); giveXp(g, xp);
  } else event(g, 'The adventure ends here. Your heroes live to try another.', { tone: 'bad' });
}
/** The saved parts of a hero after some play. */
export const progress = s => { const { level, xp, asi, spells, gold, potions, items, victories } = s.hero; return { level, xp, asi, spells, gold, potions, items, victories }; };
export { signed };
