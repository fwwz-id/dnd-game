import { connect } from './backends.js';
import { t, help, lang, setLang, LANGS, ABILITY_HELP, SKILL_HELP, CLASS_HELP, FEATURE_HELP, TERMS, STATES } from './text.js';
import { SPECIES, CLASSES, BACKGROUNDS, SKILLS, SKILL_KEYS, SPELLS, WEAPONS, ABILITIES, ABILITY_KEYS, STANDARD_ARRAY, POINT_COST, POINT_BUDGET, XP_FOR, MAX_LEVEL, MONSTERS, suggest, granted, skillPicks, spellsFor, sheet, buildHero, signed, mod } from './rules.js';
import { abilities, canCast, seatSheet, isTurn } from './engine.js';
import { portrait, foeArt, titleScene, mapView, d20Art, themeArt } from './art.js';

const app = document.getElementById('app'), $ = (s, r = document) => r.querySelector(s);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);
const keep = { get: k => { try { return JSON.parse(localStorage.getItem('dn-' + k)); } catch { return null; } }, set: (k, v) => { try { localStorage.setItem('dn-' + k, JSON.stringify(v)); } catch { /* private window */ } } };
let api, me, narrator, stop = null, draft = null, pick = {};

function toast(text) { const el = $('#toast'); el.textContent = t(text); el.classList.add('on'); clearTimeout(toast.t); toast.t = setTimeout(() => el.classList.remove('on'), 4500); }
const langSwitch = () => `<span class="seg">${LANGS.map(l => `<button data-do="lang" data-l="${l}" aria-pressed="${lang === l}">${l.replace('Bahasa ', '')}</button>`).join('')}</span>`;
const speakIn = l => { setLang(l); document.documentElement.lang = lang === 'English' ? 'en' : 'id'; };
/** An Indonesian name with the D&D word beside it, so players learn both. */
const term = name => t(name) + (t(name) === name ? '' : ` <i lang="en">${name}</i>`);
const race = h => t((['elf', 'gnome'].includes(h.species) ? SPECIES[h.species].lineages[h.lineage] : SPECIES[h.species]).name);
const who = h => t`${race(h)} ${CLASSES[h.cls].name}`;
const feature = f => `<li><b>${t(f)}</b>${FEATURE_HELP[f] ? `: ${help(FEATURE_HELP[f])}` : ''}</li>`;
const glossary = () => `<details><summary>${t`What do these words mean?`}</summary><dl>${TERMS.map(([name, meaning]) => `<dt>${help(name)}</dt><dd>${help(meaning)}</dd>`).join('')}</dl></details>`;
/** What a spell does in numbers, for players who cannot guess it from the flavour text. */
const effect = sp => (sp.kind === 'story' ? t`For the story, not for fights.` : sp.dmg && sp.kind !== 'heal' ? t`Damage: ${sp.dmg} ${t(sp.type)}.` : '');
const go = h => { if (location.hash === '#' + h) route(); else location.hash = h; };
/** Every button carries data-do="name"; its handler lives here. */
const on = {};
document.addEventListener('click', async e => {
  const b = e.target.closest('[data-do]'); if (!b || b.disabled) return;
  try { await on[b.dataset.do]?.(b.dataset, b); } catch (err) { if (err.status === 401) { me = null; route(); } toast(err.message); }
});
async function busy(b, label, fn) { const old = b.innerHTML; b.disabled = true; b.textContent = label; try { return await fn(); } finally { b.disabled = false; b.innerHTML = old; } }
function ask(title, body, yes, danger) {
  return new Promise(done => {
    const d = document.createElement('dialog');
    d.innerHTML = `<h2>${esc(title)}</h2>${body}<div class="row"><button class="btn" value="1">${esc(yes)}</button>${danger === null ? '' : `<button class="link" value="">${t`Cancel`}</button>`}</div>`;
    d.addEventListener('click', e => { const b = e.target.closest('button'); if (e.target === d) d.close(); else if (b && b.closest('.row')) { d.returnValue = b.value; d.close(b.value); } });
    d.addEventListener('close', () => { d.remove(); done(d.returnValue === '1'); });
    document.body.append(d); d.showModal();
  });
}

/* ---------- home ---------- */
const heroTile = (h, attrs) => `<button class="tile" ${attrs}>${portrait(h, 150)}<div><strong>${esc(h.name)}</strong>${t`Level ${h.level} ${who(h)}`}</div></button>`;
async function home() {
  if (!me) return door();
  const [heroes, games] = await Promise.all([api.heroes(), api.games()]);
  app.innerHTML = `<header class="hero">${titleScene()}<div class="wrap"><div class="top"><h1>Dungeon Night</h1><div class="row">${langSwitch()}${api.multiplayer ? `<button class="link" data-do="logout">${t`Sign out ${esc(me.name)}`}</button>` : ''}</div></div><p>${t`Pick a hero, pick a story, and roll.`}</p></div></header>
  ${narrator === 'practice' ? `<div class="banner"><div class="wrap">${t`Practice narrator is on: the written adventures work, but the story does not improvise until the AI narrator is connected.`}</div></div>` : ''}
  <section class="dark"><div class="wrap"><div class="row"><h2>${t`Your adventures`}</h2><div class="row">${api.multiplayer ? `<button class="btn plain" data-do="joinform">${t`Join with a code`}</button>` : ''}<button class="btn gold" data-do="${heroes.length ? 'choose' : 'create'}">${t`New adventure`}</button></div></div>
  <div class="games">${games.map(g => `<button class="game" data-do="resume" data-code="${esc(g.code)}">${themeArt(g.theme)}<span><strong>${esc(t(g.title))}</strong><span class="note">${g.status === 'won' ? t`Won` : g.status === 'lost' ? t`Ended` : t`At ${esc(g.place)}`}</span></span><span class="faces">${g.heroes.map(h => portrait(h, 36)).join('')}</span></button>`).join('') || `<p class="note">${t`No stories yet. Start one, and it saves after every turn.`}</p>`}</div></div></section>
  <section><div class="wrap"><div class="row"><h2>${t`Your heroes`}</h2></div><div class="roster">${heroes.map(h => heroTile(h, `data-do="hero" data-id="${esc(h.id)}"`)).join('')}<button class="tile new" data-do="create">${t`Create a hero`}</button></div></div></section>
  <footer><div class="wrap">This work includes material from the System Reference Document 5.2.1 (“SRD 5.2.1”) by Wizards of the Coast LLC, available at <a href="https://www.dndbeyond.com/srd">dndbeyond.com/srd</a>. The SRD 5.2.1 is licensed under the <a href="https://creativecommons.org/licenses/by/4.0/legalcode">Creative Commons Attribution 4.0 International License</a>. ${t`Rules are simplified for play on a phone.`}</div></footer>`;
}
function door(mode = 'login') {
  const inv = mode === 'signup' && door.invite;
  app.innerHTML = `<header class="hero">${titleScene()}<div class="wrap"><div class="top"><h1>Dungeon Night</h1>${langSwitch()}</div><p>${t`A private table for friends and family.`}</p></div></header>
  <section><div class="wrap"><form class="auth" id="auth"><h2>${mode === 'login' ? t`Welcome back` : t`Join the table`}</h2>
  <label><span>${t`Player name`}</span><input type="text" id="name" autocomplete="username" maxlength="24" required></label><label><span>${t`Password`}</span><input type="password" id="password" autocomplete="${mode === 'login' ? 'current-password' : 'new-password'}" minlength="8" required></label>
  ${inv ? `<label><span>${t`Invite code`}</span><input type="text" id="invite" autocomplete="off" required></label>` : ''}
  <button class="btn">${mode === 'login' ? t`Sign in` : t`Create account`}</button><button type="button" class="link" data-do="${mode === 'login' ? 'tosignup' : 'tologin'}">${mode === 'login' ? t`New here? Create an account` : t`I already have an account`}</button></form></div></section>`;
  $('#auth').addEventListener('submit', async e => {
    e.preventDefault(); const b = $('#auth .btn');
    try { await busy(b, t`One moment…`, async () => { me = (await api[mode]({ name: $('#name').value, password: $('#password').value, invite: $('#invite')?.value })).user; }); route(); } catch (err) { toast(err.message); }
  });
}
Object.assign(on, {
  tosignup: () => door('signup'), tologin: () => door('login'), logout: async () => { await api.logout(); me = null; go('home'); },
  create: () => { draft = null; go('create'); }, choose: () => go('choose'), home: () => go('home'), resume: d => go('play-' + d.code), hero: d => go('hero-' + d.id),
  async joinform() {
    const heroes = await api.heroes(); if (!heroes.length) { toast('Create a hero first, then join.'); return go('create'); }
    go('join');
  },
});
async function joinPage() {
  const heroes = await api.heroes(); pick.hero ??= heroes[0]?.id;
  if (!heroes.length) return go('create');
  app.innerHTML = `<section><div class="wrap"><div class="row"><h2>${t`Join a friend’s adventure`}</h2><button class="link" data-do="home">${t`Back`}</button></div><div class="writer"><label><span>${t`Game code`}</span><input type="text" id="code" maxlength="5" autocapitalize="characters" autocomplete="off" placeholder="${t`Five letters`}"></label></div></div></section>
  <section class="dark"><div class="wrap"><h2>${t`Who are you playing?`}</h2><br><div class="roster">${heroes.map(h => heroTile(h, `data-do="pickhero" data-id="${esc(h.id)}" aria-pressed="${pick.hero === h.id}"`)).join('')}</div><br><button class="btn gold" data-do="join">${t`Join the party`}</button></div></section>`;
}
on.pickhero = (d, b) => { pick.hero = d.id; b.parentElement.querySelectorAll('[aria-pressed]').forEach(x => x.setAttribute('aria-pressed', x === b)); };
on.join = async (_, b) => { const code = $('#code').value.trim().toUpperCase(); if (code.length !== 5) throw new Error('A game code has five letters.'); await busy(b, t`Joining…`, () => api.join(code, pick.hero)); go('play-' + code); };

/* ---------- hero sheet ---------- */
const toHit = a => t`${signed(a.hit)} to hit, ${a.dmg.replace(/1d1$/, '1') + (a.bonus ? signed(a.bonus) : '')} damage`;
async function heroPage(id) {
  const h = (await api.heroes()).find(x => x.id === id); if (!h) return go('home');
  const s = sheet(h), sp = SPECIES[h.species], next = XP_FOR[h.level + 1];
  app.innerHTML = `<div class="wrap"><div class="row" style="justify-content:space-between;padding-top:12px"><button class="link" data-do="home">${t`Back to roster`}</button><button class="link" data-do="retire" data-id="${esc(id)}" data-name="${esc(h.name)}">${t`Retire hero`}</button></div>
  <div class="sheet"><div class="sticky">${portrait(h, 260)}<p>${h.level < MAX_LEVEL ? t`${h.xp} of ${next} XP to level ${h.level + 1}` : t`${h.xp} XP, top level`}</p><p>${t`Gold: ${h.gold}. Healing potions: ${h.potions}.`}${h.victories ? ` ${t`Adventures won: ${h.victories}.`}` : ''}</p></div>
  <div><h1>${esc(h.name)}</h1><p class="note">${t`Level ${h.level} ${who(h)}`}, ${t(BACKGROUNDS[h.background].name)}</p>${h.bio ? `<p style="margin-top:10px">${esc(h.bio)}</p>` : ''}
  <div class="facts"><div><b>${s.hpMax}</b>${t`Hit points`}</div><div><b>${s.ac}</b>${t`Armor class`}</div><div><b>${signed(s.init)}</b>${t`Initiative`}</div>${CLASSES[h.cls].cast ? `<div><b>${s.spellDC}</b>${t`Spell DC`}</div>` : ''}</div>${glossary()}
  <div class="scores">${ABILITY_KEYS.map(k => `<div class="score">${t(ABILITIES[k])}<b>${signed(s.mods[k])}</b><small>${t`${s.scores[k]}, save ${signed(s.saves[k])}`}</small></div>`).join('')}</div>
  <h3>${t`Attacks`}</h3><ul class="list">${s.attacks.map(a => `<li>${t(a.name)}: ${toHit(a)} ${t(a.type)}</li>`).join('')}</ul>
  <h3>${t`Skills`}</h3><ul class="cols">${SKILL_KEYS.map(k => `<li class="${s.trained.includes(k) ? 'on' : ''}"><span>${t(SKILLS[k][0])}</span><span>${signed(s.skills[k])}</span></li>`).join('')}</ul>
  ${s.cantrips.length || s.spells.length ? `<h3>${t`Magic`}</h3><ul class="list">${[...s.cantrips, ...s.spells].map(i => `<li><b>${SPELLS[i].name}</b>${SPELLS[i].level ? ` (${t`level ${SPELLS[i].level}`})` : ''}: ${esc(t(SPELLS[i].text))} ${effect(SPELLS[i])}</li>`).join('')}</ul>` : ''}
  <h3>${t`Traits and features`}</h3><ul class="list">${sp.traits.map(x => `<li>${t(x)}</li>`).join('')}${[...s.features, BACKGROUNDS[h.background].feat].map(feature).join('')}</ul>
  <h3>${t`Pack`}</h3><p>${esc([s.armorName, ...h.items].map(x => t(x)).join(', '))}</p><br><button class="btn" data-do="playas" data-id="${esc(id)}">${t`Start an adventure with ${esc(h.name)}`}</button></div></div></div>`;
}
on.playas = d => { pick.hero = d.id; go('choose'); };
on.retire = async d => { if (await ask(t`Retire ${d.name}?`, `<p>${t`This removes the hero from your roster for good. Adventures already under way keep going.`}</p>`, t`Retire hero`)) { await api.dropHero(d.id); go('home'); } };

/* ---------- choose an adventure ---------- */
async function choosePage() {
  const [heroes, tales] = await Promise.all([api.heroes(), api.adventures()]);
  if (!heroes.length) return go('create');
  if (!heroes.some(h => h.id === pick.hero)) pick.hero = heroes[0].id;
  if (!tales.some(a => a.id === pick.tale)) pick.tale = tales[0].id;
  app.innerHTML = `<section><div class="wrap"><div class="row"><h2>${t`Choose a story`}</h2><button class="link" data-do="home">${t`Back`}</button></div>
  <div class="tales">${tales.map(a => `<button class="tale" data-do="picktale" data-id="${esc(a.id)}" aria-pressed="${pick.tale === a.id}">${themeArt(a.theme)}<div><h3>${esc(t(a.title))}</h3><p>${esc(t(a.tagline))}</p><small>${a.custom ? t`Written for you.` : ''} ${t`Best at level ${a.level}.`} ${esc(t(a.length))}.</small></div></button>`).join('')}</div></div></section>
  ${narrator === 'ai' ? `<section style="padding-top:0"><div class="wrap"><div class="writer"><h3>${t`Or have a new one written`}</h3><label><span>${t`Your idea`}</span><textarea id="idea" rows="2" maxlength="500" placeholder="${t`A haunted night market where the stalls sell memories`}"></textarea></label><div class="row"><button class="btn" data-do="write">${t`Write this adventure`}</button><span class="note">${t`It gets its own map, people and secrets.`}</span></div></div></div></section>` : ''}
  <section class="dark"><div class="wrap"><h2>${t`Choose your hero`}</h2><br><div class="roster">${heroes.map(h => heroTile(h, `data-do="pickhero" data-id="${esc(h.id)}" aria-pressed="${pick.hero === h.id}"`)).join('')}</div><br>
  <button class="btn gold" data-do="start">${t`Begin the adventure`}</button></div></section>`;
}
on.picktale = (d, b) => { pick.tale = d.id; b.parentElement.querySelectorAll('[aria-pressed]').forEach(x => x.setAttribute('aria-pressed', x === b)); };
on.lang = d => { speakIn(d.l); keep.set('lang', lang); route(); };
on.start = async (_, b) => { const { code } = await busy(b, t`Setting the table…`, () => api.start({ heroId: pick.hero, adventureId: pick.tale, lang })); go('play-' + code); };
on.write = async (_, b) => {
  const idea = $('#idea').value.trim(); if (idea.length < 4) throw new Error('Give the narrator an idea to work with.');
  const h = (await api.heroes()).find(x => x.id === pick.hero);
  const a = await busy(b, t`Writing your adventure…`, () => api.write(idea, h?.level || 1));
  pick.tale = a.id; if (location.hash === '#choose') await choosePage(); toast(t`“${a.title}” is ready.`);
};

/* ---------- create a hero ---------- */
const steps = () => [t`Race`, t`Class`, t`Background`, t`Abilities`, t`Skills`, t`Magic`, t`Name`];
function newDraft() { const d = { step: 0, species: 'human', lineage: 'skilled', cls: 'fighter', background: 'soldier', look: 0, name: '', bio: '' }; return refill(d); }
const refill = d => Object.assign(d, suggest(d), { method: 'array' });
const magic = d => { const c = CLASSES[d.cls]; return !!(c.cantrips || c.spells); };
const spent = d => ABILITY_KEYS.reduce((a, k) => a + (POINT_COST[d.base[k]] ?? 99), 0);
function problem(d, step) {
  const p = skillPicks(d), c = CLASSES[d.cls];
  if (step === 3) { if (d.method === 'points' && spent(d) > POINT_BUDGET) return t`Too many points spent.`; const b = Object.values(d.bonus).filter(Boolean).sort().join(); if (!['1,2', '1,1,1'].includes(b)) return t`Place your background bonus.`; }
  if (step === 4 && d.skills.length !== p.cls + p.extra) return t`Choose ${p.cls + p.extra - d.skills.length} more.`;
  if (step === 5 && (d.cantrips.length !== (c.cantrips || 0) || d.spells.length !== (c.spells || 0))) return t`Finish choosing your magic.`;
  if (step === 6 && !d.name.trim()) return t`Your hero needs a name.`;
  return '';
}
function createPage() {
  const d = (draft ||= keep.get('draft') || newDraft()), y = scrollY; keep.set('draft', d);
  const bg = BACKGROUNDS[d.background], c = CLASSES[d.cls], sp = SPECIES[d.species], p = skillPicks(d);
  const total = k => d.base[k] + (d.bonus[k] || 0), names = (list, from) => list.map(k => t([from[k]].flat()[0])).join(', ');
  let s = null; try { s = sheet({ ...buildHero({ ...d, name: d.name || 'x' }) }); } catch { /* unfinished choices */ }
  const opt = (act, id, on_, title, text, art, extra = '') => `<button class="opt ${art ? '' : 'text'}" data-do="${act}" data-id="${id}" aria-pressed="${on_}" ${extra}>${art || ''}<span><strong>${title}</strong><small>${text}</small></span></button>`;
  // The chosen card opens in place, so its details are never a long scroll away.
  const pickOne = (act, all, card, more) => `<div class="opts">${Object.entries(all).map(([k, v]) => opt(act, k, k === d[act], t(v.name), ...card(k, v)) + (k === d[act] ? `<div class="more">${more}</div>` : '')).join('')}</div>`;
  const body = [
    () => `<h2>${t`Choose a race`}</h2><p class="note">${t`Your race is the people you were born into. It gives you a few natural gifts.`}</p>${pickOne('species', SPECIES, (k, v) => [t(v.blurb), portrait({ ...d, species: k }, 56)], `<ul class="list">${sp.traits.map(x => `<li>${t(x)}</li>`).join('')}</ul>${sp.lineages ? `<h3>${t(sp.lineageLabel)}</h3><div class="opts">${Object.entries(sp.lineages).map(([k, v]) => opt('lineage', k, k === d.lineage, t(v.name), v.note ? t(v.note) : v.cantrips ? t`Knows ${SPELLS[v.cantrips[0]].name}` : v.breath ? t`Breathes ${t(v.breath)}` : '')).join('')}</div>` : ''}`)}`,
    () => `<h2>${t`Choose a class`}</h2><p class="note">${t`Your class is your job in the party. It decides how you fight, so it matters most.`}</p>${pickOne('cls', CLASSES, (k, v) => [t(v.blurb), portrait({ ...d, cls: k }, 56)], `<p>${help(CLASS_HELP[d.cls])}</p><ul class="list"><li>${t`Most important abilities: ${names(c.prime.slice(0, 2), ABILITIES)}`}</li><li>${t`Starts with ${[...c.weapons.filter(w => w !== 'unarmed').map(w => t(WEAPONS[w].name)), ...(c.items || []).map(x => t(x))].join(', ')}`}</li></ul>${Object.entries(c.features).map(([l, f]) => `<h3>${t`Level ${l}`}</h3><ul class="list">${f.map(feature).join('')}</ul>`).join('')}`)}`,
    () => `<h2>${t`Choose a background`}</h2><p class="note">${t`What you did before you became an adventurer. It gives you two skills and a talent.`}</p>${pickOne('background', BACKGROUNDS, (k, v) => [`${t(v.blurb)} ${names(v.skills, SKILLS)}.`], `<ul class="list">${bg.skills.map(k => `<li><b>${term(SKILLS[k][0])}</b>: ${help(SKILL_HELP[k])}</li>`).join('')}${feature(bg.feat)}</ul>`)}`,
    () => `<h2>${t`Set your abilities`}</h2><p class="note">${t`These six numbers describe your hero. The big number is added to your dice.`}</p>${glossary()}<span class="seg"><button data-do="method" data-id="array" aria-pressed="${d.method === 'array'}">${t`Standard scores`}</button><button data-do="method" data-id="points" aria-pressed="${d.method === 'points'}">${t`Point buy`}</button></span> ${d.method === 'points' ? `<b>${t`${POINT_BUDGET - spent(d)} points left`}</b>` : `<p class="note">${t`Raising one score swaps it with the next one up.`}</p>`}
      <div class="abilities">${ABILITY_KEYS.map(k => `<div class="ability"><div><strong>${term(ABILITIES[k])}</strong>${c.prime.indexOf(k) < 2 ? `<em>${t`Important for a ${c.name}`}</em>` : ''}<p>${help(ABILITY_HELP[k])}</p></div><div class="score"><b>${signed(mod(total(k)))}</b><small>${total(k)}${d.bonus[k] ? ` (${d.base[k]}+${d.bonus[k]})` : ''}</small><div class="stepper"><button data-do="score" data-k="${k}" data-by="-1" aria-label="${t`Lower ${t(ABILITIES[k])}`}" ${d.base[k] <= 8 ? 'disabled' : ''}>−</button><button data-do="score" data-k="${k}" data-by="1" aria-label="${t`Raise ${t(ABILITIES[k])}`}" ${d.base[k] >= 15 || (d.method === 'points' && spent(d) - POINT_COST[d.base[k]] + POINT_COST[d.base[k] + 1] > POINT_BUDGET) ? 'disabled' : ''}>+</button></div></div></div>`).join('')}</div>
      <h3>${t`${t(bg.name)} bonus`}</h3><div class="opts">${[...bg.abilities.flatMap(a => bg.abilities.filter(b => b !== a).map(b => ({ [a]: 2, [b]: 1 }))), Object.fromEntries(bg.abilities.map(a => [a, 1]))].map(b => opt('bonus', esc(JSON.stringify(b)), ABILITY_KEYS.every(k => (d.bonus[k] || 0) === (b[k] || 0)), Object.entries(b).map(([k, v]) => `+${v} ${t(ABILITIES[k])}`).join(', '), '')).join('')}</div>`,
    () => `<h2>${t`Choose ${p.cls + p.extra} skills`}</h2><p class="note">${t`Things your hero is trained in, so the dice go better.`} ${t`${t(bg.name)} already gives you ${names(bg.skills, SKILLS)}.`} ${t`${p.cls + p.extra - d.skills.length} left to choose. Tap a chosen one to remove it.`}</p><div class="opts">${SKILL_KEYS.filter(k => !bg.skills.includes(k) && (c.skills.includes(k) || (p.extra && p.extraFrom.includes(k)))).map(k => opt('skill', k, d.skills.includes(k), term(SKILLS[k][0]), `${help(SKILL_HELP[k])} (${t(ABILITIES[SKILLS[k][1]])})`, '', !d.skills.includes(k) && !canAdd(d, k) ? 'disabled' : '')).join('')}</div>`,
    () => (magic(d) ? glossary() + [['cantrips', 0, t`Choose ${c.cantrips} cantrips`, t`Small spells you can cast as often as you like.`], ['spells', 1, t`Choose ${c.spells} spells`, t`Stronger spells. Each uses a spell slot. Rest to get slots back.`]].filter(([k]) => c[k]).map(([k, l, title, note]) => `<h2>${title}</h2><p class="note">${note} ${t`${c[k] - d[k].length} left to choose. Tap a chosen one to remove it.`}</p><div class="opts">${spellsFor(d.cls, l).map(i => opt('spell', i, d[k].includes(i), SPELLS[i].name, granted(d).includes(i) ? t`You already get this one from your race or background.` : `${t(SPELLS[i].text)} ${effect(SPELLS[i])}`, '', `data-k="${k}" ${!d[k].includes(i) && d[k].length >= c[k] ? 'disabled' : ''}`)).join('')}</div>`).join('') : `<h2>${t`No spells to choose`}</h2><p>${t`A ${c.name} relies on skill and steel.`}</p>`),
    () => `<h2>${t`Who are they?`}</h2><br><div class="writer"><label><span>${t`Name`}</span><input type="text" id="hname" maxlength="30" value="${esc(d.name)}" autocomplete="off"></label><label><span>${t`Story and personality (the narrator reads this)`}</span><textarea id="hbio" rows="4" maxlength="600" placeholder="${t`Left the temple choir to find the song nobody would teach me.`}">${esc(d.bio)}</textarea></label><b>${t`Look`}</b><div class="row">${[0, 1, 2, 3, 4, 5].map(i => `<button data-do="look" data-id="${i}" aria-label="${t`Look ${i + 1}`}" aria-pressed="${d.look === i}" class="tile" style="width:84px">${portrait({ ...d, look: i }, 84)}</button>`).join('')}</div></div>`,
  ];
  const last = d.step === 6, stopper = problem(d, d.step);
  app.innerHTML = `<div class="wrap maker"><aside class="sticky">${portrait(d, 240)}<div><h3>${esc(d.name || t`New hero`)}</h3><p>${who(d)}</p><p class="note">${s ? t`${s.hpMax} HP, armor class ${s.ac}` : ''}</p></div></aside><div><button class="link" data-do="home">${t`Back to roster`}</button>
  <nav class="steps" aria-label="${t`Steps`}">${steps().map((name, i) => `<button data-do="step" data-id="${i}" ${i === d.step ? 'aria-current="step"' : ''} class="${i < d.step && !problem(d, i) ? 'ok' : ''}">${name}</button>`).join('')}</nav>
  ${d.step > 1 && !last ? `<p class="tip">${t`Good choices for a ${c.name} are already filled in.`} <button class="link" data-do="step" data-id="6">${t`Skip to the name`}</button></p>` : ''}${body[d.step]()}</div></div>
  <div class="foot"><div class="wrap"><button class="btn plain" data-do="step" data-id="${d.step - 1}" ${d.step ? '' : 'disabled'}>${t`Back`}</button><span id="why">${esc(stopper)}</span><button class="btn gold" data-do="${last ? 'save' : 'step'}" data-id="${d.step + 1}" ${stopper && !last ? 'disabled' : ''}>${last ? t`Save hero` : t`Next`}</button></div></div>`;
  scrollTo(0, createPage.at === d.step ? y : 0);
  createPage.at = d.step; $('.steps [aria-current]')?.scrollIntoView({ block: 'nearest', inline: 'center' });
  if (last) { $('#hname').addEventListener('input', e => { d.name = e.target.value; keep.set('draft', d); $('.sticky h3').textContent = d.name || t`New hero`; $('#why').textContent = problem(d, 6); }); $('#hbio').addEventListener('input', e => { d.bio = e.target.value; keep.set('draft', d); }); }
}
/** Would adding this skill still leave a legal split between class picks and species picks? */
function canAdd(d, k) {
  const p = skillPicks(d), c = CLASSES[d.cls], all = [...d.skills, k];
  if (all.length > p.cls + p.extra) return false;
  return all.filter(x => !c.skills.includes(x)).length <= p.extra && all.filter(x => !p.extraFrom.includes(x)).length <= p.cls;
}
/** Redraws after a choice, keeping the pressed button under the finger and focused. */
const change = fn => (d, b) => {
  const at = b.getBoundingClientRect().top; fn(draft, d); createPage(); if (d.do === 'step') return;
  const again = [...app.querySelectorAll(`[data-do="${d.do}"]`)].find(x => ['id', 'k', 'by'].every(k => x.dataset[k] === d[k]));
  if (again) { scrollBy(0, again.getBoundingClientRect().top - at); again.focus({ preventScroll: true }); }
};
Object.assign(on, {
  step: change((h, d) => { h.step = Math.min(6, Math.max(0, +d.id)); }), species: change((h, d) => { h.species = d.id; h.lineage = Object.keys(SPECIES[d.id].lineages || {})[0] || null; refill(h); }), lineage: change((h, d) => { h.lineage = d.id; h.cantrips = suggest(h).cantrips; if (SPECIES[h.species].lineages[d.id].extraSkills || h.skills.length !== skillPicks(h).cls + skillPicks(h).extra) h.skills = suggest(h).skills; }),
  cls: change((h, d) => {
    h.cls = d.id; const [first, second] = CLASSES[d.id].prime, fits = k => BACKGROUNDS[k].abilities.includes(first) * 2 + BACKGROUNDS[k].abilities.includes(second) + (BACKGROUNDS[k].castWith === first);
    // Keep the chosen background unless it cannot raise the class's main ability.
    if (fits(h.background) < 2) h.background = Object.keys(BACKGROUNDS).sort((a, b) => fits(b) - fits(a))[0];
    refill(h);
  }), background: change((h, d) => { h.background = d.id; refill(h); }), look: change((h, d) => { h.look = +d.id; }),
  method: change((h, d) => { h.method = d.id; if (d.id === 'array') Object.assign(h, { base: suggest(h).base }); }), bonus: change((h, d) => { h.bonus = JSON.parse(d.id); }),
  score: change((h, d) => {
    const by = +d.by, v = h.base[d.k];
    if (h.method === 'points') { h.base[d.k] = v + by; return; }
    const i = STANDARD_ARRAY.indexOf(v), to = STANDARD_ARRAY[i - by]; if (to == null) return;
    const other = ABILITY_KEYS.find(k => h.base[k] === to); h.base[other] = v; h.base[d.k] = to;
  }),
  skill: change((h, d) => { h.skills = h.skills.includes(d.id) ? h.skills.filter(x => x !== d.id) : [...h.skills, d.id]; }),
  spell: change((h, d) => { h[d.k] = h[d.k].includes(d.id) ? h[d.k].filter(x => x !== d.id) : [...h[d.k], d.id]; }),
  save: async (_, b) => {
    for (let i = 0; i < 7; i++) if (problem(draft, i)) { const m = problem(draft, i); if (i !== 6) { draft.step = i; createPage(); } throw new Error(m); }
    const h = await busy(b, t`Saving…`, () => api.addHero(draft)); keep.set('draft', null); draft = null; pick.hero = h.id; go('hero-' + h.id); toast(t`${h.name} joins your roster.`);
  },
});

/* ---------- play ---------- */
let G = null, ui = {};
function playPage(code) {
  ui = { code, tab: 'story', foe: null, shown: 0, live: null };
  app.innerHTML = `<div class="play" data-tab="story"><header class="bar"><button data-do="home" aria-label="${t`Leave the table and go back`}">${t`Back`}</button><h1></h1>${api.multiplayer ? `<button class="code" data-do="copy" title="${t`Copy the join code`}">${esc(code)}</button>` : ''}<button data-do="gamemenu">${t`Menu`}</button></header>
  <nav class="tabs">${[['story', t`Story`], ['map', t`Map`], ['hero', t`Party`]].map(([k, name]) => `<button data-do="tab" data-t="${k}" aria-pressed="${k === 'story'}">${name}</button>`).join('')}</nav>
  <div class="tale-log" id="log" tabindex="0" aria-label="${t`Story`}"></div><aside class="side"><div class="only-map" id="map"></div><div class="only-hero" id="party"></div></aside>
  <div class="dock"><div id="acts"></div><form class="say" id="say"><textarea id="line" rows="1" maxlength="600" aria-label="${t`What do you do?`}" placeholder="${t`What do you do?`}"></textarea><button class="btn gold">${t`Do it`}</button></form></div></div>`;
  $('#say').addEventListener('submit', e => { e.preventDefault(); say($('#line').value); });
  $('#line').addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing && matchMedia('(hover:hover)').matches) { e.preventDefault(); say($('#line').value); } });
  const end = api.watch(code, { game: g => { G = g; paint(); }, speak, error: err => toast(err.message), lost: gone => { if (gone) { toast('That game is not available to you.'); go('home'); } else ui.lost = true; }, back: () => { if (ui.lost) { ui.lost = false; toast('Back at the table.'); } } });
  stop = () => { end(); G = null; stop = null; };
}
const mine = () => G.seats.find(s => s.id === me.id);
async function act(a) { if (!G || G.busy) return; ui.menu = null; await api.act(ui.code, a); }
async function say(text) {
  text = text.trim(); if (!text || !G || G.busy) return;
  const box = $('#line'); box.value = '';
  try { await act({ type: 'say', text }); } catch (err) { if (!G?.log.some(e => e.t === 'say' && e.text === text) && box.isConnected && !box.value) box.value = text; toast(err.message); }
}
function entry(e, fresh) {
  if (e.t === 'narration') return `<p class="n">${esc(e.text)}</p>`;
  if (e.t === 'say') return `<p class="s"><b>${esc(e.who)}</b>${esc(e.text)}</p>`;
  if (e.t === 'roll') return `<div class="r ${e.ok ? '' : 'no'} ${e.crit ? 'crit' : ''} ${fresh ? 'new' : ''}"><div class="die">${d20Art}<b>${e.pick}</b></div><div><strong>${esc(e.who)}: ${esc(t(e.label))}</strong><small>${esc(e.why || '')}${e.rolls.length > 1 ? ` (${e.adv > 0 ? t`advantage` : t`disadvantage`}: ${e.rolls.join(', ')})` : ''}</small>${e.pick} ${signed(e.bonus)} = <b>${e.total}</b> ${e.attack ? (e.ok ? `<em>${e.crit ? t`Critical hit` : t`Hit`}${e.dmg != null ? `, ${t`${e.dmg} damage`}` : ''}</em>` : `<em>${t`Miss`}</em>`) : `${t`against ${e.dc}`} <em>${e.ok ? t`Success` : t`Failure`}</em>`}</div></div>`;
  return `<p class="e ${e.t === 'error' ? 'bad' : e.tone || ''}">${esc(t(e.text))}</p>`;
}
function speak(text) {
  const log = $('#log'); if (!log || !text) return;
  if (!ui.live) { ui.live = document.createElement('p'); ui.live.className = 'n live'; $('.thinking', log)?.remove(); }
  const down = log.scrollHeight - log.scrollTop - log.clientHeight < 140;
  if (ui.live.parentElement !== log || ui.live !== log.lastElementChild) log.append(ui.live);
  ui.live.textContent = text; if (down) log.scrollTop = log.scrollHeight;
}
function paint() {
  if (!$('.play')) return;
  const g = G, s = mine(), log = $('#log'), c = g.combat, down = !ui.shown || log.scrollHeight - log.scrollTop - log.clientHeight < 200;
  if (!s) return go('home');
  $('.bar h1').textContent = t(g.title);
  const news = g.log.filter(e => e.id > ui.shown);
  if (news.length) { $('.thinking', log)?.remove(); if (news.some(e => e.t === 'narration') || !g.busy) { ui.live?.remove(); ui.live = null; } log.insertAdjacentHTML('beforeend', news.map(e => entry(e, ui.shown)).join('')); ui.shown = g.log.at(-1).id; }
  if (!g.busy) { ui.live?.remove(); ui.live = null; $('.thinking', log)?.remove(); } else if (!ui.live && !$('.thinking', log)) log.insertAdjacentHTML('beforeend', '<p class="n live thinking" aria-label="' + t`The narrator is thinking` + '"></p>');
  if (down) requestAnimationFrame(() => { log.scrollTop = log.scrollHeight; });
  $('#map').innerHTML = `${mapView(g, !g.busy && !c && g.status === 'playing' && s.hp > 0)}<p class="pack" style="margin-top:10px">${esc(t(g.adventure.goal))}</p>`;
  $('#party').innerHTML = partyView(g, s);
  $('#acts').innerHTML = dock(g, s);
  const off = g.busy || g.status !== 'playing' || s.hp <= 0 || (c && !isTurn(g, s));
  $('#say .btn').disabled = off; $('#say').hidden = g.status !== 'playing';
  $('#line').placeholder = c && isTurn(g, s) ? t`Or try something clever` : t`What do you do?`;
}
const bar = (hp, max, hero) => `<div class="hp ${hero ? 'h' : ''} ${hp / max < 0.35 ? 'low' : ''}"><i style="width:${Math.max(0, Math.min(100, 100 * hp / max))}%"></i></div>`;
const states = x => [...new Set(x.effects.filter(e => STATES[e.id]).map(e => help(STATES[e.id])))].join(', ');
function partyView(g, s) {
  const sh = seatSheet(s), h = s.hero;
  return `<div class="party">${g.seats.map(x => { const q = seatSheet(x); return `<div class="mate ${x.hp <= 0 ? 'down' : ''} ${g.combat?.turn?.id === x.id ? 'turn' : ''}">${portrait(x.hero, 48)}<div><b>${esc(x.hero.name)}</b> <small>${esc(x.player === 'You' ? '' : x.player)}</small><br><small>${x.dead ? t`Out of this adventure` : `${t`${x.hp} of ${q.hpMax} HP`}${x.temp ? ` +${x.temp}` : ''}, AC ${q.ac}, ${t`level ${x.hero.level}`}`}${states(x) ? ', ' + states(x) : ''}</small>${bar(x.hp, q.hpMax, true)}</div></div>`; }).join('')}</div>
  <div class="pack" style="margin-top:16px"><h3>${t`${esc(h.name)}’s pack`}</h3><p>${esc([...sh.attacks.filter(a => a.id !== 'unarmed').map(a => a.name), sh.armorName, ...h.items].map(x => t(x)).join(', '))}</p><p>${t`Gold: ${h.gold}. Healing potions: ${h.potions}.`}</p>${s.slots.length ? `<p>${t`Spell slots`}: ${s.slots.map((n, i) => (sh.slots[i] ? t`level ${i + 1}, ${n} of ${sh.slots[i]}` : '')).filter(Boolean).join('; ')}</p>` : ''}<h3 style="margin-top:14px">${t`Best skills`}</h3><p>${Object.keys(SKILLS).sort((a, b) => sh.skills[b] - sh.skills[a]).slice(0, 7).map(k => `${t(SKILLS[k][0])} ${signed(sh.skills[k])}`).join(', ')}</p></div>`;
}
function dock(g, s) {
  if (g.status !== 'playing') return `<div class="over"><h2>${g.status === 'won' ? t`Victory!` : t`The story ends`}</h2><p>${esc(g.epilogue || '')}</p><button class="btn" data-do="choose">${t`Choose another adventure`}</button></div>`;
  const c = g.combat, dis = g.busy ? 'disabled' : '', insp = s.inspiration ? `<button class="${s.armed ? 'on' : ''}" data-do="act" data-a='{"type":"inspiration"}' ${dis}>${s.armed ? t`Inspiration ready` : t`Use inspiration`}</button>` : '';
  const retry = g.stuck && !g.busy ? `<button class="on" data-do="act" data-a='{"type":"retry"}'>${t`Ask the narrator again`}</button>` : '';
  if (!c) return `${g.busy ? `<p class="status">${t`The narrator is speaking…`}</p>` : ''}<div class="chips">${retry}${(g.options || []).map(o => `<button data-do="chip" data-text="${esc(o)}" ${dis}>${esc(t(o))}</button>`).join('')}<button data-do="heal" ${dis}>${t`Heal and rest`}</button>${stories(s).length ? `<button data-do="spells" ${dis}>${t`Cast a spell`}</button>` : ''}${insp}</div>`;
  const turn = c.turn, me_ = turn?.id === s.id, whose = g.seats.find(x => x.id === turn?.id);
  if (!c.foes.some(f => f.id === ui.foe && f.hp > 0 && !f.fled)) ui.foe = c.foes.find(f => f.hp > 0 && !f.fled)?.id;
  const foes = `<div class="foes">${c.foes.map(f => { const out = f.hp <= 0 || f.fled; return `<button class="foe" data-do="foe" data-id="${f.id}" aria-pressed="${f.id === ui.foe && !out}" ${out ? 'disabled' : ''}>${foeArt(MONSTERS[f.type].kind)}<br>${esc(f.name)}${bar(f.hp, f.max)}${states(f) ? `<small>${states(f)}</small>` : ''}</button>`; }).join('')}</div>`;
  const head = `<p class="status"><span>${s.hp <= 0 ? `<b>${t`You are down.`}</b> ${t`Death saves roll on your turn.`}` : me_ ? `<b>${t`Your turn`}</b>` : t`Waiting for ${esc(whose?.hero.name || t`the foes`)}`}</span>${me_ ? `<span class="pips"><span class="${turn.action || turn.attacks > 0 ? 'on' : ''}">${t`Action`}</span><span class="${turn.bonus ? 'on' : ''}">${t`Bonus action`}</span></span>` : whose && whose !== s && !g.busy ? `<button class="link" data-do="skip">${t`Skip their turn`}</button>` : ''}</p>`;
  if (!me_ || g.busy) return `<div style="display:grid;gap:8px">${foes}${head}${retry ? `<div class="chips">${retry}</div>` : ''}</div>`;
  const sh = seatSheet(s), A = (a, name, note, off) => `<button data-do="act" data-a="${esc(JSON.stringify(a))}" ${off ? 'disabled' : ''}>${name}<small>${note}</small></button>`;
  const strike = turn.action || turn.attacks > 0, smite = s.hero.cls === 'paladin' && s.hero.level >= 2 && turn.bonus && s.slots.some(n => n > 0);
  const sp = [...sh.cantrips, ...sh.spells].filter(i => SPELLS[i].kind !== 'story');
  return `<div style="display:grid;gap:8px">${foes}${head}<div class="moves">${sh.attacks.map(a => A({ type: 'attack', weapon: a.id }, t(a.name), toHit(a), !strike)).join('')}${smite ? A({ type: 'attack', weapon: sh.attacks[0].id, smite: true }, 'Divine Smite', t`Attack, then +2d8 on a hit`, !strike) : ''}
  ${sp.map(i => A({ type: 'cast', spell: i }, SPELLS[i].name, `${SPELLS[i].bonus ? t`Bonus.` : ''} ${esc(t(SPELLS[i].text))} ${effect(SPELLS[i])}`, !(SPELLS[i].bonus ? turn.bonus : turn.action) || !canCast(s, i) || (SPELLS[i].level && turn.cast && !s.free[i]))).join('')}
  ${abilities(g, s).map(a => A({ type: 'ability', id: a.id }, t(a.name), `${a.cost === 'free' ? '' : a.cost === 'bonus' ? t`Bonus.` : t`Action.`} ${esc(t(a.note))}`, !(a.left > 0) || (a.cost !== 'free' && !turn[a.cost]))).join('')}
  ${s.hero.potions ? A({ type: 'potion' }, t`Healing potion`, `${t`Bonus.`} ${t`${s.hero.potions} left`}`, !turn.bonus) : ''}${A({ type: 'dodge' }, t`Dodge`, t`Foes have a harder time`, !turn.action)}<button class="end" data-do="act" data-a='{"type":"end"}'>${t`End turn`}</button></div>${insp ? `<div class="chips">${insp}</div>` : ''}</div>`;
}
const stories = s => { const sh = seatSheet(s); return [...sh.cantrips, ...sh.spells].filter(i => ['story', 'control'].includes(SPELLS[i].kind) || ['magearmor'].includes(SPELLS[i].effect)); };
async function chooseFriend(title) {
  const list = G.seats.filter(x => !x.dead); if (list.length === 1) return list[0].id;
  return menu(title, list.map(x => [x.id, x.hero.name, t`${x.hp} of ${seatSheet(x).hpMax} HP`]));
}
function menu(title, items) {
  return new Promise(done => {
    const d = document.createElement('dialog');
    d.innerHTML = `<h2>${esc(title)}</h2><div class="moves">${items.map(([v, n, note, off]) => `<button value="${esc(v)}" ${off ? 'disabled' : ''}>${esc(n)}<small>${esc(note)}</small></button>`).join('')}</div><div class="row"><button class="link" value="">${t`Cancel`}</button></div>`;
    d.addEventListener('click', e => { const b = e.target.closest('button'); if (e.target === d) d.close(''); else if (b) d.close(b.value); });
    d.addEventListener('close', () => { d.remove(); done(d.returnValue || null); }); document.body.append(d); d.showModal();
  });
}
Object.assign(on, {
  tab: d => { ui.tab = d.t; $('.play').dataset.tab = d.t; document.querySelectorAll('.tabs button').forEach(b => b.setAttribute('aria-pressed', b.dataset.t === d.t)); if (d.t === 'story') $('#log').scrollTop = $('#log').scrollHeight; },
  foe: d => { ui.foe = d.id; paint(); }, chip: d => say(d.text), move: async d => { on.tab({ t: 'story' }); await act({ type: 'move', place: d.place }); },
  copy: async () => { await navigator.clipboard?.writeText(ui.code).catch(() => {}); toast(t`Friends can join with the code ${ui.code}.`); },
  skip: async () => { await api.skip(ui.code); },
  async act(d) {
    const a = JSON.parse(d.a), sp = a.type === 'cast' && SPELLS[a.spell];
    const friend = (sp && (sp.kind === 'heal' || sp.kind === 'ward') && !sp.party && !sp.self) || a.type === 'potion' || (a.type === 'ability' && ['layonhands', 'spark', 'inspire'].includes(a.id));
    if (friend) { a.target = await chooseFriend(t`For whom?`); if (!a.target) return; } else a.target = ui.foe;
    await act(a);
  },
  async heal() {
    const s = mine(), sh = seatSheet(s), items = [];
    if (s.hero.potions) items.push(['potion', t`Healing potion`, `2d4+2 HP. ${t`${s.hero.potions} left`}`]);
    for (const i of [...sh.spells].filter(i => SPELLS[i].kind === 'heal')) items.push(['cast:' + i, SPELLS[i].name, t(SPELLS[i].text), !canCast(s, i)]);
    for (const x of abilities(G, s).filter(q => ['secondwind', 'layonhands', 'spark'].includes(q.id))) items.push(['ability:' + x.id, t(x.name), t(x.note), !x.left]);
    const r = G.rests || { short: 0, long: 0 };
    items.push(['rest:short', t`Short rest`, `${t`An hour. Some HP back.`} ${t`${Math.max(0, 3 - r.short)} left`}`, r.short >= 3], ['rest:long', t`Long rest`, `${t`A night. Everything back.`} ${t`${Math.max(0, 2 - r.long)} left`}`, r.long >= 2]);
    const v = await menu(t`Heal and rest`, items); if (!v) return;
    const [type, id] = v.split(':'), a = type === 'rest' ? { type, kind: id } : type === 'cast' ? { type, spell: id } : { type, id };
    if (type !== 'rest' && id !== 'secondwind') { a.target = await chooseFriend(t`For whom?`); if (!a.target) return; }
    await act(a);
  },
  async spells() {
    const s = mine(), v = await menu(t`Cast a spell`, stories(s).map(i => [i, SPELLS[i].name, t(SPELLS[i].text), !canCast(s, i)])); if (!v) return;
    ask.text = ''; const text = SPELLS[v].kind === 'ward' ? '' : await ask(t`Cast ${SPELLS[v].name}`, `<label><span>${t`What for?`}</span><textarea id="why-cast" rows="2" maxlength="300"></textarea></label>`, t`Cast`) && (ask.text || '');
    if (text === false) return;
    await act({ type: 'cast', spell: v, text });
  },
  async gamemenu() {
    const v = await menu(t(G.title), [...(api.multiplayer ? [['copy', t`Invite friends`, t`They join with code ${ui.code}`]] : []), ['leave', t`Leave this adventure`, G.seats.length > 1 ? t`The party goes on without you` : t`Deletes this story. Your hero is kept`]]);
    if (v === 'copy') on.copy();
    if (v === 'leave' && await ask(t`Leave this adventure?`, `<p>${G.seats.length > 1 ? t`Your friends keep playing.` : t`This story will be deleted.`} ${t`Your hero keeps all experience, gold and items.`}</p>`, t`Leave`)) { const code = ui.code; await api.leave(code); go('home'); }
  },
});
document.addEventListener('input', e => { if (e.target.id === 'why-cast') ask.text = e.target.value; });

/* ---------- start ---------- */
speakIn(keep.get('lang'));
async function route() {
  stop?.(); const h = location.hash.slice(1) || 'home', [, page, arg] = /^(\w+)(?:-(.+))?$/.exec(h) || [, 'home'];
  if (!me) return home();
  try { await ({ home, create: createPage, choose: choosePage, join: joinPage, hero: () => heroPage(arg), play: () => playPage(arg) }[page] || home)(); if (page !== 'create') { scrollTo(0, 0); createPage.at = null; } } catch (err) { if (err.status === 401) { me = null; return home(); } toast(err.message); if (page !== 'home') go('home'); }
}
addEventListener('hashchange', route);
try {
  api = await connect(); const w = await api.me(); me = w.user; narrator = w.narrator; door.invite = w.needsInvite; await route();
  if (!api.multiplayer && !api.persistent) toast('Heroes are saved in this browser only.');
} catch (err) { app.innerHTML = `<p class="loading">${esc(t(err.message))}</p>`; }
