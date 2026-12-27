// All pictures are drawn here as SVG: hero portraits, monsters, maps, the title scene.
import type { ComponentChildren } from 'preact';
import type { Game } from './api';
import { t } from './text';

export type Look = { species: string; cls: string; look: number };
type Table<T> = Record<string, T>;
/** The only raw markup in the app: drawings from this file. Never pass text from a player, the server or the AI. */
const Svg = ({ art, ...rest }: { art: string; class?: string; viewBox: string; width?: number; height?: number; preserveAspectRatio?: string }) => <svg aria-hidden="true" {...rest} dangerouslySetInnerHTML={{ __html: art }} />;

const SKIN: Table<string[]> = {
  human: ['#f0c9a4', '#d9a273', '#b87a4b', '#8c5630', '#6b3f24', '#f5d9bf'], elf: ['#f3d6b8', '#dcb088', '#9a6a45', '#7a7596', '#c9d3b0', '#5d5878'],
  halfling: ['#f0c4a0', '#dca67c', '#b97c50', '#8a5a36', '#f4d2b4', '#6d452b'], dwarf: ['#eab996', '#cf9266', '#a86f45', '#7f4e2f', '#e0a884', '#93877f'],
  gnome: ['#f2c6a6', '#d8a27c', '#b98360', '#8d6146', '#e8b48f', '#a9907a'], orc: ['#7f9a5d', '#5f7f4c', '#93a36c', '#6b7a6a', '#8b8f5a', '#4e6b4a'],
  goliath: ['#a9adb3', '#8b9199', '#c2bdb4', '#75808c', '#9a8f88', '#6a7078'], tiefling: ['#c4473f', '#8f2f55', '#6d4a94', '#d9775a', '#4f5fa3', '#a33a3a'],
  dragonborn: ['#b8392f', '#2f6fae', '#dfe7ea', '#4c8a47', '#3a3d44', '#b9822f'],
};
const HAIR = ['#3a2418', '#8a4a1f', '#d8a441', '#1d1b22', '#b5361f', '#e9e4dc'];
const CLOTH: Table<string[]> = { barbarian: ['#8a4b2a', '#c98a4b'], bard: ['#b3265e', '#f2c14e'], cleric: ['#e9e2cf', '#c79a2e'], druid: ['#4f6b35', '#a58a4a'], fighter: ['#6f7f8f', '#b7c2cc'], monk: ['#c8641f', '#f0d9b0'], paladin: ['#dfe3e6', '#d6a92e'], ranger: ['#3f5a3c', '#8a6b3f'], rogue: ['#33323d', '#7a1f2b'], sorcerer: ['#5b2c83', '#ff8a4c'], warlock: ['#26233a', '#57c7a5'], wizard: ['#26479b', '#e8c654'] };
const BACK: Table<string> = { barbarian: '#e7a158', bard: '#f3b7b0', cleric: '#f2d98b', druid: '#b8cf8c', fighter: '#e88f6a', monk: '#f1cf9a', paladin: '#9cc7dc', ranger: '#a9c7a0', rogue: '#c9a2a8', sorcerer: '#f0a7a0', warlock: '#9fd6c6', wizard: '#a9c0ee' };
const dark = (c: string, k = 0.75) => '#' + [1, 3, 5].map(i => Math.round(parseInt(c.slice(i, i + 2), 16) * k).toString(16).padStart(2, '0')).join('');
const GEAR: Table<string> = {
  barbarian: '<path d="M98 140 88 34" stroke="#6b4526" stroke-width="6"/><path d="M70 30q18-20 40-2-4 22-22 26-14-4-18-24Z" fill="#c9d1d6"/><path d="M88 54q18-4 22-26l-14 4Z" fill="#98a4ab"/>',
  bard: '<path d="M92 96 112 40" stroke="#7b4a24" stroke-width="7"/><ellipse cx="88" cy="112" rx="21" ry="24" transform="rotate(20 88 112)" fill="#d08a3e"/><circle cx="90" cy="108" r="7" fill="#5a3216"/><path d="M84 122 112 42M90 124 115 43" stroke="#fff3d6"/>',
  cleric: '<path d="M101 140V48" stroke="#8b5e34" stroke-width="6"/><path d="m101 22 14 12-4 18H91l-4-18Z" fill="#cfd6da"/><path d="m101 22 14 12-4 18H101Z" fill="#9faab1"/>',
  druid: '<path d="M102 140q-8-40 0-74t-10-40" stroke="#7a5630" stroke-width="7" fill="none"/><path d="M92 26q-14-2-16 10 14 2 16-10Zm8 22q16-6 18 6-14 6-18-6Z" fill="#7fae4a"/>',
  fighter: '<path d="M98 122V26l6-10 6 10v96Z" fill="#d7dee2"/><path d="M104 16l6 10v96h-6Z" fill="#a5b1b8"/><path d="M88 112h32v7H88z" fill="#c79a2e"/>',
  monk: '<path d="M104 140V18" stroke="#8b5e34" stroke-width="6"/><path d="M100 30h8M100 38h8" stroke="#f0d9b0" stroke-width="3"/>',
  paladin: '<path d="M80 84q18-2 26-10 8 8 26 10 2 38-26 52-28-14-26-52Z" transform="translate(-12 6) scale(.95)" fill="#d6a92e"/><path d="M98 88v44M80 104h36" stroke="#fff" stroke-width="6"/>',
  ranger: '<path d="M96 22q36 52 0 108" stroke="#7a4f28" stroke-width="6" fill="none"/><path d="M96 22v108" stroke="#f3ead8" stroke-width="1.5"/><path d="M70 76h48m-8-5 9 5-9 5" stroke="#e6d9bf" stroke-width="3" fill="none"/>',
  rogue: '<path d="m96 118 14-46 7-6 0 9-13 46Z" fill="#d7dee2"/><path d="m90 112 18 6" stroke="#c79a2e" stroke-width="6"/>',
  sorcerer: '<path d="M98 112q-14-14-2-30 0 10 7 11-2-16 9-24-2 14 6 22 8 14-5 22Z" fill="#ff8a4c"/><path d="M100 111q-6-8 2-17 2 8 8 9 1 6-4 9Z" fill="#ffe08a"/>',
  warlock: '<circle cx="100" cy="96" r="16" fill="#2f8f78"/><circle cx="100" cy="96" r="16" fill="none" stroke="#a9f0dc" stroke-width="2"/><path d="M88 96q12-13 24 0-12 13-24 0Z" fill="#d8fff3"/><circle cx="100" cy="96" r="4.500" fill="#1a1330"/>',
  wizard: '<path d="M102 140V44" stroke="#6b4526" stroke-width="6"/><circle cx="102" cy="34" r="12" fill="#7ad7f0"/><circle cx="98" cy="30" r="4" fill="#fff"/>',
};
const portrait = ({ species, cls, look }: Look) => {
  const sk = SKIN[species][look % 6], sh = dark(sk, 0.82), hr = HAIR[(look * 5 + 1) % 6], [c1, c2] = CLOTH[cls], beast = species === 'dragonborn', small = ['halfling', 'gnome', 'dwarf'].includes(species), big = ['goliath', 'orc'].includes(species);
  const y = small ? 10 : big ? -4 : 0, hood = ['rogue', 'warlock'].includes(cls), w = big ? 27 : small ? 25 : 23;
  const ears = { elf: `<path d="M${61 - w} 58 ${44 - w} 44l${w - 6} 22Zm${2 * w - 2} 0 17-14-${w - 6} 22Z" fill="${sk}"/>`, gnome: `<path d="M${61 - w} 56l-17-6 14 20Zm${2 * w - 2} 0 17-6-14 20Z" fill="${sk}"/>`, orc: `<path d="M${61 - w} 58l-13-8 8 18Zm${2 * w - 2} 0 13-8-8 18Z" fill="${sh}"/>` }[species] || (beast ? '' : `<circle cx="${61 - w}" cy="62" r="6" fill="${sh}"/><circle cx="${59 + w}" cy="62" r="6" fill="${sh}"/>`);
  const horns = species === 'tiefling' ? '<path d="M44 44q-16-6-12-26 6 14 22 16Zm32 0q16-6 12-26-6 14-22 16Z" fill="#3b2a2a"/>' : beast ? `<path d="M42 44 26 22l26 12Zm36 0 16-22-26 12Z" fill="${dark(sk, 0.55)}"/>` : '';
  const style = look % 3;
  const hair = beast ? `<path d="M52 32 60 18l8 14Z" fill="${dark(sk, 0.6)}"/>` : species === 'goliath' ? '<path d="M52 36q8 6 8 20M70 38q-2 10 4 16" stroke="#4c5560" stroke-width="3" fill="none"/>' : hood ? '' : [`<path d="M${59 - w} 58q-4-32 ${w + 1}-32t${w + 1} 32q-8-14-20-15-16 2-${2 * w - 18} 15Z" fill="${hr}"/>`, `<path d="M${58 - w} 88q-6-62 ${w + 2}-62t${w + 2} 62q-6-6-6-30-16-4-24-16-8 14-18 16 0 22-6 30Z" fill="${hr}"/>`, `<path d="M${60 - w} 54q0-28 ${w}-28t${w} 28q-10-10-${w}-10t-${w} 10Z" fill="${hr}"/><circle cx="60" cy="22" r="10" fill="${hr}"/>`][style];
  const face = beast
    ? `<path d="M38 56q0-24 22-24t22 24l-6 22q-4 16-16 16t-16-16Z" fill="${sk}"/><path d="M60 32q22 0 22 24l-6 22q-4 16-16 16Z" fill="${sh}"/><path d="M50 82q10 6 20 0" stroke="${dark(sk, 0.45)}" stroke-width="2.500" fill="none"/><circle cx="55" cy="76" r="1.800" fill="#221"/><circle cx="65" cy="76" r="1.800" fill="#221"/><path d="m44 58 11 4-10 3Zm32 0-11 4 10 3Z" fill="#ffe27a"/>`
    : `<path d="M${60 - w} 56q0-26 ${w}-26t${w} 26v8q-2 26-${w} 28-${w - 2}-2-${w}-28Z" fill="${sk}"/><path d="M60 30q${w} 0 ${w} 26v8q-2 26-${w} 28Z" fill="${sh}" opacity=".55"/><path d="M46 55q5-4 10 0m8 0q5-4 10 0" stroke="${species === 'goliath' ? '#444' : dark(hr, 0.8)}" stroke-width="2.600" fill="none"/><ellipse cx="51" cy="62" rx="3" ry="3.600" fill="${species === 'tiefling' ? '#ffe27a' : '#22191a'}"/><ellipse cx="69" cy="62" rx="3" ry="3.600" fill="${species === 'tiefling' ? '#ffe27a' : '#22191a'}"/><path d="M60 63v8h-4" stroke="${dark(sk, 0.6)}" stroke-width="2" fill="none"/><path d="M53 79q7 5 14 0" stroke="${dark(sk, 0.45)}" stroke-width="2.400" fill="none"/>${species === 'orc' ? '<path d="m51 81 3-8 3 8Zm12 0 3-8 3 8Z" fill="#fff8e6"/>' : ''}`;
  const beard = species === 'dwarf' || (species === 'gnome' && style === 1) ? `<path d="M${60 - w} 66q4 8 14 7 10-5 ${2 * w - 28} 0 10 1 14-7 2 34-${w} 48-${w + 2}-14-${w}-48Z" fill="${hr}"/><path d="M53 79q7 4 14 0" stroke="${dark(sk, 0.5)}" stroke-width="2.400" fill="none"/>` : '';
  const hat = { wizard: `<path d="M24 42q36-14 72 0-6 6-36 6t-36-6Z" fill="${c1}"/><path d="M38 38 66-2l18 40q-22-8-46 0Z" fill="${c1}"/><path d="M66-2 84 38q-10-4-18-4Z" fill="${dark(c1)}"/><path d="M38 38q22-9 46 0l-1-5q-22-8-43 0Z" fill="${c2}"/>`, bard: `<path d="M30 40q30-18 62-4-4-20-30-20-26 2-32 24Z" fill="${c1}"/><path d="M84 28q18-22 24-14-4 16-24 20Z" fill="${c2}"/>`, fighter: `<path d="M${58 - w} 54q-2-32 ${w + 2}-32t${w + 2} 32l-8-2q-4-8-${w - 6}-8t-${w - 6} 8Z" fill="${c1}"/><path d="M60 22q${w + 2} 0 ${w + 2} 32l-8-2q-4-8-${w - 6}-8Z" fill="${dark(c1)}"/><path d="M56 24q4-18 22-12-6 4-10 12Z" fill="#c0392b"/>`, paladin: `<path d="M${60 - w} 48q${w}-10 ${2 * w} 0l-2-12-10 6-${w - 12}-12-${w - 12} 12-10-6Z" fill="${c2}"/>`, cleric: `<path d="M${59 - w} 52q${w + 1}-12 ${2 * w + 2} 0v-6q-${w + 1}-12-${2 * w + 2} 0Z" fill="${c2}"/><circle cx="60" cy="41" r="5" fill="#fff6d8"/>`, druid: '<path d="M40 44q20-12 40 0" stroke="#5f8a35" stroke-width="5" fill="none"/><path d="m42 40-6-9 10 4Zm18-4-3-11 8 8Zm18 4 8-8-3 11Z" fill="#7fae4a"/>', monk: `<path d="M${60 - w} 50q${w}-10 ${2 * w} 0v-7q-${w}-10-${2 * w} 0Z" fill="${c1}"/>`, ranger: `<path d="M${56 - w} 90q-8-68 ${w + 4}-68t${w + 4} 68l-8-8q4-44-${w - 4}-46-${w - 2} 2-${w - 4} 46Z" fill="${c1}"/>` }[cls] || '';
  const cowl = hood ? `<path d="M${54 - w} 96q-10-76 ${w + 6}-76t${w + 6} 76l-10-6q6-46-${w - 4}-50-${w - 2} 4-${w - 4} 50Z" fill="${c1}"/><path d="M60 20q${w + 12} 0 ${w + 6} 76l-10-6q6-46-${w - 4}-50Z" fill="${dark(c1, 0.7)}"/>` : '';
  const wide = big ? 6 : 0;
  return `<rect width="120" height="140" fill="${BACK[cls]}"/><circle cx="60" cy="62" r="50" fill="#fff" opacity=".28"/>${GEAR[cls]}<g transform="translate(0 ${y})">${horns}<path d="M${16 - wide} 150q0-48 32-52h24q32 4 32 52v10H${16 - wide}Z" fill="${c1}"/><path d="M72 98q32 4 32 52v10H60V98Z" fill="${dark(c1, 0.8)}"/><path d="M46 98q14 22 28 0l5 2q-19 36-38 0Z" fill="${c2}"/><path d="M50 84h20v16q-10 9-20 0Z" fill="${sh}"/>${ears}${face}${hair}${beard}${hat}${cowl}</g>`;
}

const FOE: Table<string> = {
  undead: '<path d="M22 44q0-26 28-26t28 26q0 12-8 18v12H30V62q-8-6-8-18Z" fill="#efe8d6"/><path d="M50 18q28 0 28 26 0 12-8 18v12H50Z" fill="#cfc5ab"/><circle cx="39" cy="46" r="8" fill="#2a1b20"/><circle cx="61" cy="46" r="8" fill="#2a1b20"/><circle cx="40" cy="46" r="2.500" fill="#7dffb2"/><circle cx="62" cy="46" r="2.500" fill="#7dffb2"/><path d="m50 54-4 8h8ZM38 66v8m8-8v8m8-8v8m8-8v8" stroke="#2a1b20" stroke-width="2"/>',
  goblin: '<path d="M26 46 2 30l18 30Zm48 0 24-16-18 30Z" fill="#7d9b45"/><path d="M22 46q4-26 28-26t28 26q-2 32-28 36-26-4-28-36Z" fill="#92b052"/><path d="M50 20q24 0 28 26-2 32-28 36Z" fill="#7d9b45"/><path d="m30 42 14 6-13 5Zm40 0-14 6 13 5Z" fill="#ffdf57"/><path d="M36 64q14 10 28 0" stroke="#3a2413" stroke-width="3" fill="none"/><path d="m40 66 3-7 3 9Zm14 2 3-9 3 7Z" fill="#fff"/>',
  beast: '<path d="M22 38 18 10l20 16Zm56 0 4-28-20 16Z" fill="#5d5552"/><path d="M20 40q6-18 30-18t30 18l-10 20-12 24H42L30 60Z" fill="#7b716c"/><path d="M50 22q24 0 30 18l-10 20-12 24h-8Z" fill="#625955"/><path d="m32 44 12 5-10 3Zm36 0-12 5 10 3Z" fill="#ffcf4a"/><path d="M42 74h16l-8 9Z" fill="#241a1a"/>',
  spider: '<path d="M34 50 10 26M32 58 6 54m28 14L12 84m54-34 24-24M68 58l26-4M66 68l22 16" stroke="#2c2030" stroke-width="6" fill="none"/><ellipse cx="50" cy="58" rx="22" ry="25" fill="#43304a"/><path d="M50 33q22 0 22 25T50 83Z" fill="#2c2030"/><g fill="#ff5a4d"><circle cx="42" cy="50" r="4.500"/><circle cx="58" cy="50" r="4.500"/><circle cx="37" cy="41" r="2.500"/><circle cx="63" cy="41" r="2.500"/></g><path d="m44 70 3 9m9-9-3 9" stroke="#efe8d6" stroke-width="3"/>',
  person: '<path d="M18 88q-4-74 32-74t32 74Z" fill="#6d2430"/><path d="M50 14q36 0 32 74H50Z" fill="#4c1822"/><path d="M34 48q0-16 16-16t16 16q0 24-16 28-16-4-16-28Z" fill="#d8a479"/><path d="M33 56q17 8 34 0v14q-17 14-34 0Z" fill="#2a1b20"/><circle cx="43" cy="48" r="3" fill="#221"/><circle cx="57" cy="48" r="3" fill="#221"/>',
  armor: '<path d="M22 86V40q0-26 28-26t28 26v46L50 78Z" fill="#aebbc4"/><path d="M50 14q28 0 28 26v46L50 78Z" fill="#81909b"/><path d="M28 46h44v9H28z" fill="#1e1a22"/><circle cx="41" cy="50" r="3" fill="#78e3ff"/><circle cx="59" cy="50" r="3" fill="#78e3ff"/><path d="M50 58v20M40 62v10m20-10v10" stroke="#1e1a22" stroke-width="3"/>',
  ooze: '<path d="M14 40h72v44H14z" fill="#8a5a2f"/><path d="M14 40q4-20 36-20t36 20Z" fill="#a8713d"/><path d="M18 44h64l-6 10-6-10-6 10-6-10-6 10-6-10-6 10-6-10-6 10Z" fill="#fff"/><path d="M34 58q16 6 30 24-22 6-30-24Z" fill="#d1475f"/><circle cx="50" cy="32" r="7" fill="#ffe27a"/><circle cx="50" cy="32" r="3" fill="#221"/>',
  sea: '<path d="M50 6 40 26H18l10 12-12 8 14 8-6 14 16 0 10 20 10-20h16l-6-14 14-8-12-8 10-12H60Z" fill="#1f7f86"/><path d="M26 48q2-24 24-24t24 24q-4 26-24 32-20-6-24-32Z" fill="#46b0a8"/><circle cx="39" cy="46" r="6" fill="#f6ffb0"/><circle cx="61" cy="46" r="6" fill="#f6ffb0"/><path d="M39 41v10m22-10v10" stroke="#113" stroke-width="2.500"/><path d="m36 62 4 6 5-6 5 6 5-6 5 6 4-6" stroke="#fff" stroke-width="3" fill="none"/>',
  dragon: '<path d="M30 34 16 6l26 18Zm40 0L84 6 58 24Z" fill="#54707f"/><path d="M22 40q8-20 28-20t28 20l-8 22q-6 24-20 26-14-2-20-26Z" fill="#dcebf0"/><path d="M50 20q20 0 28 20l-8 22q-6 24-20 26Z" fill="#a7c5d1"/><path d="m30 44 15 6-14 4Zm40 0-15 6 14 4Z" fill="#2aa7d8"/><circle cx="44" cy="72" r="2.500" fill="#234"/><circle cx="56" cy="72" r="2.500" fill="#234"/><path d="M40 80q10 6 20 0" stroke="#345" stroke-width="2.500" fill="none"/>',
};
export const FoeArt = ({ kind }: { kind: string }) => <Svg viewBox="0 0 100 92" art={FOE[kind] || FOE.beast} />;

/** The title picture: a party with a lantern at the mouth of a dragon's cave. */
const SCENE = `<defs><linearGradient id="ts" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#e2543a"/><stop offset="1" stop-color="#f6a45c"/></linearGradient><radialGradient id="tl"><stop offset="0" stop-color="#ffe9a8" stop-opacity=".95"/><stop offset="1" stop-color="#ffb85c" stop-opacity="0"/></radialGradient><linearGradient id="tc" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1d0a14"/><stop offset="1" stop-color="#4c1222"/></linearGradient></defs>
<rect width="1200" height="520" fill="url(#ts)"/><circle cx="250" cy="170" r="84" fill="#ffe2ab"/>
<path d="M0 330 110 190l70 70L320 110l120 150 90-80 130 160v180H0Z" fill="#c23a35"/><path d="M320 110l120 150 40 90-90-60-30-90Z" fill="#a82d30"/>
<path d="M0 400q120-90 260-40t250-60 200 60v160H0Z" fill="#8c1f2c"/>
<path d="M520 520q-30-260 110-380 60-60 130-70 60-70 150-30 90-50 170 30 90 20 120 110v340Z" fill="#5e1424"/><path d="M910 40q90-50 170 30 90 20 120 110v340H980q60-240-70-480Z" fill="#48101e"/>
<path d="M640 520q-20-210 90-290 110-70 220 0 110 90 90 290Z" fill="url(#tc)"/>
<g><path d="M742 300q20-70 100-74 82 4 102 74l-34 62q-22 58-68 62-46-4-68-62Z" fill="#a8202c"/><path d="M842 226q82 4 102 74l-34 62q-22 58-68 62Z" fill="#7f1523"/><path d="M768 264q-50-26-62-84 46 28 100 52Zm148 0q50-26 62-84-46 28-100 52Z" fill="#e9c79a"/><path d="M748 296q-44 2-64-22 40-2 74 0Zm188 0q44 2 64-22-40-2-74 0Z" fill="#7f1523"/><path d="m776 300 52 20q-32 18-48 4Zm132 0-52 20q32 18 48 4Z" fill="#ffd84d"/><path d="m806 306 4 18m68-18-4 18" stroke="#2a0a10" stroke-width="7"/><ellipse cx="822" cy="378" rx="6" ry="9" fill="#2a0a10"/><ellipse cx="862" cy="378" rx="6" ry="9" fill="#2a0a10"/><path d="M790 394q52 30 104 0l-8 14-12 2-8 14-10-10-14 6-14-6-10 10-8-14-12-2Z" fill="#ffeccd"/><path d="M842 236l-10 34 10 24 10-24Z" fill="#e9c79a"/></g>
<path d="M0 470q200-60 460-30t420 30 320-10v60H0Z" fill="#2b0c18"/><circle cx="470" cy="378" r="150" fill="url(#tl)"/>
<g fill="#1d0812"><path d="M352 462q-6-66 10-86-8-26 14-30 22 4 14 30 20 20 14 86Z"/><path d="m330 456 4-150 6-10 4 10-2 150Z"/><path d="M432 464q-8-80 14-98l-22-2 26-44 22 46-14 2q20 18 14 96Z"/><path d="M516 464q-2-48 10-62-8-22 12-24 20 2 12 24 14 14 12 62Z"/><path d="M560 404q28 24 0 54" fill="none" stroke="#1d0812" stroke-width="5"/></g><path d="M470 390h14" stroke="#1d0812" stroke-width="5"/><path d="M478 390h16l3 22h-22Z" fill="#ffe9a8"/><path d="M476 388h20M474 413h24" stroke="#1d0812" stroke-width="4"/>`;
export const TitleScene = () => <Svg class="scene" viewBox="0 0 1200 520" preserveAspectRatio="xMidYMid slice" art={SCENE} />;

const LAND: Table<{ bg: string; dim: string; ink: string; bits: string }> = {
  forest: { bg: '#a9c27a', dim: '#93b066', ink: '#24401f', bits: Array.from({ length: 34 }, (_, i) => { const x = (i * 37 + 11) % 100, y = (i * 23 + 7) % 72 + 2; return `<path d="M${x} ${y}l3.200 6h-6.400Zm0 3 3.800 6h-7.600Z" fill="${i % 3 ? '#6f9350' : '#5c8145'}"/>`; }).join('') + '<path d="M0 66q24-10 44 0t60-6v6q-36 12-58 6T0 72Z" fill="#6db4c4"/>' },
  crypt: { bg: '#8d86a3', dim: '#7c7593', ink: '#231c38', bits: Array.from({ length: 26 }, (_, i) => { const x = (i * 41 + 9) % 98, y = (i * 29 + 5) % 70 + 3; return i % 4 ? `<path d="M${x} ${y + 6}v-4q2-3 4 0v4Z" fill="#b9b3ca"/>` : `<path d="M${x} ${y + 7}V${y}m0 3-3-3m3 1 3-3" stroke="#544c70" stroke-width=".9" fill="none"/>`; }).join('') },
  coast: { bg: '#5fb3bf', dim: '#4fa3b1', ink: '#0d3540', bits: '<path d="M0 0h26q8 20-4 34t8 30-6 16H0Z" fill="#e9d3a0"/><path d="M0 0h18q6 20-4 34t6 30-4 16H0Z" fill="#b7bf7a"/>' + Array.from({ length: 22 }, (_, i) => { const x = 34 + (i * 31) % 62, y = 4 + (i * 17) % 70; return `<path d="M${x} ${y}q1.500-2 3 0t3 0" stroke="#d8f3f3" stroke-width=".7" fill="none"/>`; }).join('') },
  mountain: { bg: '#cfdde6', dim: '#b9ccd8', ink: '#1f3344', bits: Array.from({ length: 20 }, (_, i) => { const x = (i * 43 + 6) % 98, y = (i * 27 + 9) % 66 + 4; return `<path d="m${x} ${y} 7 11H${x - 7}Z" fill="#8fa6b5"/><path d="m${x} ${y} 7 11h-7Z" fill="#7690a1"/><path d="m${x} ${y} 2.600 4-2.600-1-2.600 1Z" fill="#fff"/>`; }).join('') },
};
const D20 = '<path d="M20 1 38 11v22L20 43 2 33V11Z"/><path d="M20 1 9 28h22ZM2 11l7 17-7 5m36-22-7 17 7 5M9 28l11 15 11-15" fill="none" stroke="#0004" stroke-width="1.500"/>';
export const D20Art = () => <Svg viewBox="0 0 40 44" art={D20} />;
export const Portrait = ({ hero, size }: { hero: Look; size: number }) => <Svg class="portrait" viewBox="0 0 120 140" width={size} height={Math.round(size * 7 / 6)} art={portrait(hero)} />;
const land = (theme: string) => LAND[theme] || LAND.forest;
export const ThemeArt = ({ theme }: { theme: string }) => <Svg viewBox="0 8 100 44" preserveAspectRatio="xMidYMid slice" art={`<rect y="0" width="100" height="80" fill="${land(theme).bg}"/>${land(theme).bits}`} />;

/** The adventure map. Places you can walk to right now are buttons. */
export function MapView({ g, canMove, onMove }: { g: Game; canMove: boolean; onMove: (place: string) => void }) {
  const { places, theme } = g.adventure, L = land(theme), by = new Map(places.map(p => [p.id, p])), here = by.get(g.place)!;
  const Y = (y: number) => y * 0.8, roads = new Map<string, ComponentChildren>();
  for (const p of places) for (const l of p.links) {
    const q = by.get(l), k = [p.id, l].sort().join(); if (!q || roads.has(k)) continue;
    const known = g.seen.includes(p.id) || g.seen.includes(l);
    roads.set(k, <path key={k} d={`M${p.x} ${Y(p.y)}Q${(p.x + q.x) / 2 + (q.y - p.y) * 0.12} ${Y((p.y + q.y) / 2) - (q.x - p.x) * 0.08} ${q.x} ${Y(q.y)}`} fill="none" stroke={known ? '#fff8e6' : L.dim} stroke-width="1.4" stroke-dasharray={known ? '2.5 1.6' : '1 2'} stroke-linecap="round" />);
  }
  return <div class="map" style={{ '--land': L.bg, '--mapink': L.ink }}>
    <Svg viewBox="0 0 100 80" preserveAspectRatio="none" art={L.bits} /><svg viewBox="0 0 100 80" preserveAspectRatio="none" aria-hidden="true">{[...roads.values()]}</svg>
    {places.map(p => {
      const at = p.id === g.place, near = here.links.includes(p.id), go = near && canMove, name = p.name || t`Unknown`;
      return <button key={p.id} class={`spot ${at ? 'here' : g.seen.includes(p.id) ? 'seen' : near ? 'near' : 'far'}`} style={{ left: `${p.x}%`, top: `${p.y}%` }} disabled={!go} onClick={() => onMove(p.id)} aria-label={at ? t`You are at ${name}` : go ? t`Travel to ${name}` : name}>
        <i>{at ? g.seats.slice(0, 5).map(s => <b key={s.id}><Portrait hero={s.hero} size={22} /></b>) : g.cleared.includes(p.id) ? <svg viewBox="0 0 20 20"><path d="m4 10 4 5 8-10" fill="none" stroke="currentColor" stroke-width="3" /></svg> : p.name ? '' : '?'}</i><span>{name}</span>
      </button>;
    })}
  </div>;
}
