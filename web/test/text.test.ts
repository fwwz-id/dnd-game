import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { t, setLang, translated, CHOICE_HELP, ABILITY_HELP, SKILL_HELP, CLASS_HELP, FEATURE_HELP } from '../src/text.ts';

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

/** Powers and choices are called what the class features are called, in English. */
const named = ['Patient Defense', 'Step of the Wind', 'Adrenaline Rush', ...Object.values<any>(R.CLASSES).flatMap(c => Object.values(c.features).flat() as string[])];
const rules = ['pack', 'engine', 'grid', 'choices'].map(file => readFileSync(new URL(`../../game/${file}.go`, import.meta.url), 'utf8')).join('\n');
/** What the rules tell players: errors, notes on gear, and the powers with what they do. */
const messages = [
  ...[...rules.matchAll(/(?:bad\(|off\(.*, |k\.(?:Off|Note) = )"([^"%]+)"/g)].map(m => m[1]),
  ...[...rules.matchAll(/^\s+(?:(?:add|has|from)\(|blows = ?).*"/gm)].flatMap(m => [...m[0].matchAll(/"([A-Z%\d][^"]+)"/g)].map(x => x[1])).filter(x => !/%s|: $/.test(x)),
].filter(x => !named.some(f => f.includes(x))).map(x => { let n = 0; return translated(x) ? x : x.replace(/\d+|%d/g, () => `{${n++}}`); });

test('every sentence on the screens and in the rules has Indonesian', () => {
  const lineages = Object.values<any>(R.SPECIES).flatMap((s: any) => Object.values(s.lineages || {}));
  const forms: string[] = R.CLASSES.druid.choices.find((x: any) => x.id === 'forms').from;
  const words = [
    ...keysIn(screens), ...[...screens.matchAll(/(?:toast|new Error)\('([^']+)'\)/g)].map(m => m[1]),
    ...Object.values(R.ABILITIES), ...Object.values<any>(R.SKILLS).map(s => s[0]),
    ...Object.values<any>(R.SPECIES).flatMap(s => [s.blurb, s.lineageLabel, ...s.traits]), ...lineages.flatMap(l => [l.note, l.breath]),
    ...Object.values<any>(R.CLASSES).flatMap(c => [c.blurb, ...(c.items || [])]), ...Object.values<any>(R.BACKGROUNDS).flatMap(b => [b.name, b.blurb, b.feat]),
    ...[...Object.values<any>(R.WEAPONS), ...Object.values<any>(R.ARMOR)].map(x => x.name), ...messages, ...Object.values<any>(R.OPTIONS).map(o => o.text), ...Object.values<any>(R.CLASSES).flatMap(c => (c.choices || []).map((x: any) => x.name)).filter(x => !named.includes(x)),
    ...forms.flatMap(id => [R.MONSTERS[id].name, R.MONSTERS[id].attack.name]),
    ...Object.values<any>(R.SPELLS).flatMap(s => [s.text, s.type]),
  ].filter(Boolean);
  assert.ok(words.length > 300);
  assert.deepEqual([...new Set(words)].filter(w => !translated(w)), []);
});

test('every ability, skill, class and feature is explained', () => {
  for (const [help, all] of [[ABILITY_HELP, R.ABILITIES], [SKILL_HELP, R.SKILLS], [CLASS_HELP, R.CLASSES]]) assert.deepEqual(Object.keys(help).sort(), Object.keys(all).sort());
  const features = [...Object.values<any>(R.CLASSES).flatMap(c => Object.values(c.features).flat()), ...Object.values<any>(R.BACKGROUNDS).map(b => b.feat)];
  assert.deepEqual(features.filter(f => !FEATURE_HELP[f]), []);
  assert.deepEqual(['cantrips', 'spells', ...Object.values<any>(R.CLASSES).flatMap(c => (c.choices || []).map((x: any) => x.id))].filter(id => !CHOICE_HELP[id]), []);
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
