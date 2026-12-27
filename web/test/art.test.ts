import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { hero, type Style } from '../src/heroes.ts';
import { LETTERS, ground } from '../src/board.ts';
import { SCENES, backdropOf, iconOf, sceneFor } from '../src/scenes.ts';
import { MAP, building, foe, scene, terrain, vista } from '../src/world.ts';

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
      for (const p of places) whole(building(iconOf(sceneFor(p, theme)), style), `${style} ${p.name}`);
    }
  }
});

test('every scene can be drawn in every style and every kind of story', () => {
  for (const style of STYLES) for (const s of SCENES) for (const theme of ['forest', 'crypt', 'coast', 'mountain']) whole(backdropOf(s, style, theme), `${style} ${s} ${theme}`);
});

test('every written place has a scene of its own kind', () => {
  assert.deepEqual(tales.map(a => a.places.map((p: any) => sceneFor(p, a.theme)).join(' ')), [
    'tavern road quarry mill barn cellar', 'gate shed graveyard chapel stairs crypt', 'harbour cave reef wreck tunnel temple', 'village tower pass shrine bridge lair']);
});

test('the server chooses the scene, then the words, then the kind of story', () => {
  assert.equal(sceneFor({ id: 'inn', name: 'The Inn', scene: 'castle' }, 'forest'), 'castle');
  assert.equal(sceneFor({ id: 'x', name: 'Pasar Malam', scene: 'toString' }, 'forest'), 'market');
  assert.deepEqual(['forest', 'crypt', 'coast', 'mountain', 'other'].map(theme => sceneFor({ id: 'zork', name: null }, theme)), ['forest', 'graveyard', 'harbour', 'pass', 'forest']);
});

test('everything on the maps of fights can be drawn in every style', () => {
  const maps = readFileSync(new URL('../../game/maps.txt', import.meta.url), 'utf8').split('\n\n').map(block => block.trim().split('\n').map(line => line.split(/\s+/)));
  const drawn = maps.flatMap(([names, ...rows]) => names.map((scene, i) => ({ scene, map: rows.map(r => r[i]) })));
  assert.deepEqual(drawn.map(d => d.scene).sort(), [...SCENES].sort());
  for (const { scene, map } of drawn) {
    assert.deepEqual([...map.join('')].filter(k => !LETTERS.has(k)), [], scene);
    for (const style of STYLES) whole(ground(map, scene, style), `${style} ${scene}`);
  }
});
