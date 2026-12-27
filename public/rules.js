// The rules data comes from the server, so there is one copy (game/rules.json).
// The server also works out every sheet, roll and hero; this file only helps
// players choose.
export const { ABILITIES, STANDARD_ARRAY, POINT_COST, POINT_BUDGET, MAX_LEVEL, XP_FOR, SKILLS, SPECIES, BACKGROUNDS, WEAPONS, CLASSES, SPELLS, MONSTERS } = await (await fetch('/rules.json')).json();
export const ABILITY_KEYS = Object.keys(ABILITIES);
export const SKILL_KEYS = Object.keys(SKILLS);
export const spellsFor = (cls, level) => Object.keys(SPELLS).filter(id => SPELLS[id].level === level && SPELLS[id].classes.includes(cls));
export const mod = score => Math.floor((score - 10) / 2);
export const signed = n => (n >= 0 ? '+' : '−') + Math.abs(n);

/** How many skills this combination may pick on top of the background's two. */
export function skillPicks({ species, lineage: l, cls }) {
  const s = SPECIES[species], c = CLASSES[cls];
  return { cls: c?.pick || 0, extra: (s?.extraSkills || 0) + (s?.lineages?.[l]?.extraSkills || 0), extraFrom: s?.extraSkillFrom || SKILL_KEYS };
}

/** Magic that comes with the lineage or background, so nobody spends a choice on it. */
export const granted = ({ species, lineage: l, background }) => [...(SPECIES[species].lineages?.[l]?.cantrips || []), ...(BACKGROUNDS[background].cantrips || []), ...Object.keys(BACKGROUNDS[background].free || {})];

/** Sensible defaults for a class, used by the "Pick for me" buttons. */
export function suggest({ species, lineage: l, cls, background }) {
  const c = CLASSES[cls], bg = BACKGROUNDS[background], base = {}, bonus = {};
  c.prime.forEach((k, i) => { base[k] = STANDARD_ARRAY[i]; });
  const order = [...bg.abilities].sort((a, b) => c.prime.indexOf(a) - c.prime.indexOf(b));
  ABILITY_KEYS.forEach(k => { bonus[k] = 0; }); bonus[order[0]] = 2; bonus[order[1]] = 1;
  const picks = skillPicks({ species, lineage: l, cls }), skills = [];
  const score = s => c.prime.indexOf(SKILLS[s][1]) - (['perception', 'stealth', 'persuasion', 'athletics', 'investigation'].includes(s) ? 1.5 : 0);
  const take = (from, n) => [...from].sort((a, b) => score(a) - score(b)).filter(s => !bg.skills.includes(s) && !skills.includes(s)).slice(0, n).forEach(s => skills.push(s));
  take(c.skills, picks.cls); take(picks.extraFrom, picks.extra);
  const useful = id => ({ attack: 0, save: 1, heal: 0, missile: 0, mark: 0, control: 1, ward: 2, story: 3 })[SPELLS[id].kind];
  const known = granted({ species, lineage: l, background });
  const best = (level, n) => spellsFor(cls, level).sort((a, b) => known.includes(a) - known.includes(b) || useful(a) - useful(b)).slice(0, n || 0);
  return { base, bonus, skills, cantrips: best(0, c.cantrips), spells: best(1, c.spells) };
}

/* What the server sends along with heroes and seats. */
export const sheet = h => h.sheet, seatSheet = s => s.sheet;
export const abilities = (g, s) => s.abilities, canCast = (s, id) => s.castable.includes(id), isTurn = (g, s) => g.combat?.turn?.id === s.id;
