import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { hero, type Style } from '../src/heroes.ts';
import { MAP, building, buildingFor, foe, scene, terrain, vista } from '../src/world.ts';

const read = (name: string) => JSON.parse(readFileSync(new URL(`../../game/${name}.json`, import.meta.url), 'utf8'));
const R = read('rules'), tales: any[] = read('adventures'), STYLES: Style[] = ['dark', 'story', 'pixel', 'cute'];
const whole = (art: string, what: string) => assert.ok(art.length > 40 && !/undefined|NaN|null/.test(art), what);

test('every hero, monster, place and landscape can be drawn in every style', () => {
  for (const style of STYLES) {
    for (const species of Object.keys(R.SPECIES)) for (const cls of Object.keys(R.CLASSES)) for (let look = 0; look < 6; look++) whole(hero({ species, cls, look }, style).art, `${style} ${species} ${cls} ${look}`);
    for (const { kind } of Object.values<any>(R.MONSTERS)) whole(foe(kind, style), `${style} ${kind}`);
    whole(scene(style), style);
    for (const { theme, places } of tales) {
      whole(vista(theme, style), `${style} ${theme}`);
      const at = places.map((p: any) => [p.x / 100 * MAP.width, p.y / 100 * MAP.height]), draw = () => terrain(theme, style, at, [{ from: at[0], to: at[1], known: true }]);
      whole(draw(), `${style} ${theme}`); assert.equal(draw(), draw(), 'a map must look the same on every visit');
      for (const p of places) whole(building(buildingFor(p.id, p.name), style), `${style} ${p.name}`);
    }
  }
});

test('places get a fitting picture, and unknown ones a house', () => {
  const kinds = Object.fromEntries(tales[0].places.map((p: any) => [p.id, buildingFor(p.id, p.name)]));
  assert.deepEqual(kinds, { inn: 'inn', road: 'road', quarry: 'cave', mill: 'mill', loft: 'barn', cellar: 'cellar' });
  assert.equal(buildingFor('zork', 'Zork'), 'house');
});
