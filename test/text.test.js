import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { t, setLang, translated, ABILITY_HELP, SKILL_HELP, CLASS_HELP, FEATURE_HELP } from '../public/text.js';

globalThis.fetch = async () => new Response(readFileSync(new URL('../game/rules.json', import.meta.url)));
const R = await import('../public/rules.js');

test('t fills in values, reorders them, and leaves unknown text alone', () => {
  setLang('Bahasa Indonesia');
  assert.equal(t`Level ${3} ${'Wizard'}`, 'Wizard level 3');
  assert.equal(t('Heal 1d10+3'), 'Pulihkan 1d10+3 nyawa');
  assert.equal(t('+1 hit point per level'), '+1 nyawa setiap level');
  assert.equal(t('Goblin 2 bites for 5'), 'Goblin 2 bites for 5');
  setLang('English');
  assert.equal(t`Level ${3} ${'Wizard'}`, 'Level 3 Wizard');
  assert.equal(t('Heal 1d10+3'), 'Heal 1d10+3');
});

/** Every t`...` in the source as its lookup key, including ones nested inside another's ${...}. */
function keysIn(src) {
  const keys = [];
  for (const m of src.matchAll(/\bt`/g)) {
    let key = '', n = 0, i = m.index + 2;
    while (src[i] !== '`') {
      if (!src.startsWith('${', i)) { key += src[i++]; continue; }
      key += `{${n++}}`; i += 2;
      for (let depth = 1; depth; i++) depth += { '{': 1, '}': -1 }[src[i]] || 0;
    }
    keys.push(key);
  }
  return keys;
}

test('every sentence on the screens and in the rules has Indonesian', () => {
  const app = readFileSync(new URL('../public/app.js', import.meta.url), 'utf8');
  const lineages = Object.values(R.SPECIES).flatMap(s => Object.values(s.lineages || {}));
  const words = [
    ...keysIn(app), ...[...app.matchAll(/(?:toast|new Error)\('([^']+)'\)/g)].map(m => m[1]),
    ...Object.values(R.ABILITIES), ...Object.values(R.SKILLS).map(s => s[0]),
    ...Object.values(R.SPECIES).flatMap(s => [s.blurb, s.lineageLabel, ...s.traits]), ...lineages.flatMap(l => [l.note, l.breath]),
    ...Object.values(R.CLASSES).flatMap(c => [c.blurb, ...(c.items || [])]), ...Object.values(R.BACKGROUNDS).flatMap(b => [b.name, b.blurb, b.feat]),
    ...Object.values(R.SPELLS).flatMap(s => [s.text, s.type]),
  ].filter(Boolean);
  assert.ok(words.length > 300);
  assert.doesNotMatch(app, /'<[^'`\n]*\$\{/, 'HTML in plain quotes would show ${...} to the player');
  assert.deepEqual([...new Set(words)].filter(w => !translated(w)), []);
});

test('every ability, skill, class and feature is explained', () => {
  for (const [help, all] of [[ABILITY_HELP, R.ABILITIES], [SKILL_HELP, R.SKILLS], [CLASS_HELP, R.CLASSES]]) assert.deepEqual(Object.keys(help).sort(), Object.keys(all).sort());
  const features = [...Object.values(R.CLASSES).flatMap(c => Object.values(c.features).flat()), ...Object.values(R.BACKGROUNDS).map(b => b.feat)];
  assert.deepEqual(features.filter(f => !FEATURE_HELP[f]), []);
});
