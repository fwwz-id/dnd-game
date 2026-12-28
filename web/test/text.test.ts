import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { t, setLang, translated, ABILITY_HELP, SKILL_HELP, CLASS_HELP, FEATURE_HELP } from '../src/text.ts';

const R = JSON.parse(readFileSync(new URL('../../game/rules.json', import.meta.url), 'utf8'));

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

const src = new URL('../src/', import.meta.url);
const files = readdirSync(src).map(name => ({ name, text: readFileSync(new URL(name, src), 'utf8') }));
const screens = files.filter(f => /\.tsx$|^api/.test(f.name)).map(f => f.text).join('\n');

/** Every t`...` in the source as its lookup key, including ones nested inside another's ${...}. */
function keysIn(src: string) {
  const keys: string[] = [];
  for (const m of src.matchAll(/\bt`/g)) {
    let key = '', n = 0, i = m.index + 2;
    while (src[i] !== '`') {
      if (!src.startsWith('${', i)) { key += src[i++]; continue; }
      key += `{${n++}}`; i += 2;
      for (let depth = 1; depth; i++) depth += src[i] === '{' ? 1 : src[i] === '}' ? -1 : 0;
    }
    keys.push(key);
  }
  return keys;
}

/** What a rules file tells players: its errors, and notes on gear. */
const messages = (file: string) => [...readFileSync(new URL(`../../game/${file}`, import.meta.url), 'utf8').matchAll(/(?:bad\(|k\.(?:Off|Note) = )"([^"%]+)"/g)].map(m => m[1]);

test('every sentence on the screens and in the rules has Indonesian', () => {
  const lineages = Object.values<any>(R.SPECIES).flatMap((s: any) => Object.values(s.lineages || {}));
  const words = [
    ...keysIn(screens), ...[...screens.matchAll(/(?:toast|new Error)\('([^']+)'\)/g)].map(m => m[1]),
    ...Object.values(R.ABILITIES), ...Object.values<any>(R.SKILLS).map(s => s[0]),
    ...Object.values<any>(R.SPECIES).flatMap(s => [s.blurb, s.lineageLabel, ...s.traits]), ...lineages.flatMap(l => [l.note, l.breath]),
    ...Object.values<any>(R.CLASSES).flatMap(c => [c.blurb, ...(c.items || [])]), ...Object.values<any>(R.BACKGROUNDS).flatMap(b => [b.name, b.blurb, b.feat]),
    ...[...Object.values<any>(R.WEAPONS), ...Object.values<any>(R.ARMOR)].map(x => x.name), ...messages('pack.go'),
    ...Object.values<any>(R.SPELLS).flatMap(s => [s.text, s.type]),
  ].filter(Boolean);
  assert.ok(words.length > 300);
  assert.deepEqual([...new Set(words)].filter(w => !translated(w)), []);
});

test('every ability, skill, class and feature is explained', () => {
  for (const [help, all] of [[ABILITY_HELP, R.ABILITIES], [SKILL_HELP, R.SKILLS], [CLASS_HELP, R.CLASSES]]) assert.deepEqual(Object.keys(help).sort(), Object.keys(all).sort());
  const features = [...Object.values<any>(R.CLASSES).flatMap(c => Object.values(c.features).flat()), ...Object.values<any>(R.BACKGROUNDS).map(b => b.feat)];
  assert.deepEqual(features.filter(f => !FEATURE_HELP[f]), []);
});

test('only our own drawings are inserted as raw markup', () => {
  const raw = /dangerouslySetInnerHTML|innerHTML|insertAdjacentHTML|document\.write/;
  assert.deepEqual(files.filter(f => raw.test(f.text)).map(f => f.name), ['art.tsx']);
});

test('names of stories, places and people are never translated', () => {
  const tales = JSON.parse(readFileSync(new URL('../../game/adventures.json', import.meta.url), 'utf8'));
  const names = [...tales.flatMap((a: any) => [a.title, ...a.places.map((p: any) => p.name)]), 'Osric', 'Low Barrow', 'Saltmere', 'Frostfang'];
  setLang('Bahasa Indonesia');
  for (const text of [...names, ...tales.flatMap((a: any) => [a.title, a.tagline, a.goal])]) for (const name of names) if (text.includes(name)) assert.ok(t(text).includes(name), `${name} is missing from: ${t(text)}`);
  setLang('English');
});
