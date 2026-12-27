// Heroes in the four styles. Species, class and look decide the parts; each style has its own body and shares hats and gear.
export type Look = { species: string; cls: string; look: number };
export type Style = 'dark' | 'story' | 'pixel' | 'cute';
type Table<T> = Record<string, T>;

export const shade = (c: string, k = 0.75) => '#' + [1, 3, 5].map(i => Math.min(255, Math.round(parseInt(c.slice(i, i + 2), 16) * k)).toString(16).padStart(2, '0')).join('');
/** Outline colour and width; the dark style is drawn with light instead of lines, and pixel pictures are outlined pixel by pixel. */
export const LINE: Record<Style, [ink: string, width: number]> = { dark: ['none', 0], story: ['#3a2417', 2.6], pixel: ['none', 0], cute: ['#3b2145', 6] };
export const path = (d: string, fill: string, stroke = 'none', width = 0) => `<path d="${d}" fill="${fill}" stroke="${stroke}" stroke-width="${width}" stroke-linejoin="round" stroke-linecap="round"/>`;
export const oval = (x: number, y: number, rx: number, ry: number, fill: string, stroke = 'none', width = 0) => `<ellipse cx="${x}" cy="${y}" rx="${rx}" ry="${ry}" fill="${fill}" stroke="${stroke}" stroke-width="${width}"/>`;
/** Puts a flat drawing on top of its own thick silhouette, which leaves an outline around it. */
export const outlined = (art: string, ink: string, width: number) => width ? `<g stroke="${ink}" stroke-width="${width}" stroke-linejoin="round">${art.replace(/ stroke="[^"]*"/g, '').replace(/ fill="(?!none)[^"]*"/g, ` fill="${ink}"`).replace(/stroke-width="([\d.]+)"/g, (_, n) => `stroke-width="${+n + width}"`)}</g>${art}` : art;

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

/** What each class carries, on a 120 by 140 card. */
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

/** What each class wears, around a head from 37 to 83 across and 30 to 92 down. */
const hat = (cls: string, c1: string, c2: string) => {
  const cowl = `<path d="M31 96q-10-76 29-76t29 76l-10-6q6-46-19-50-21 4-19 50Z" fill="${c1}"/><path d="M60 20q35 0 29 76l-10-6q6-46-19-50Z" fill="${shade(c1, 0.7)}"/>`;
  return ({ wizard: `<path d="M24 42q36-14 72 0-6 6-36 6t-36-6Z" fill="${c1}"/><path d="M38 38 66-2l18 40q-22-8-46 0Z" fill="${c1}"/><path d="M66-2 84 38q-10-4-18-4Z" fill="${shade(c1)}"/><path d="M38 38q22-9 46 0l-1-5q-22-8-43 0Z" fill="${c2}"/>`, bard: `<path d="M30 40q30-18 62-4-4-20-30-20-26 2-32 24Z" fill="${c1}"/><path d="M84 28q18-22 24-14-4 16-24 20Z" fill="${c2}"/>`, fighter: `<path d="M35 54q-2-32 25-32t25 32l-8-2q-4-8-17-8t-17 8Z" fill="${c1}"/><path d="M60 22q25 0 25 32l-8-2q-4-8-17-8Z" fill="${shade(c1)}"/><path d="M56 24q4-18 22-12-6 4-10 12Z" fill="#c0392b"/>`, paladin: `<path d="M37 48q23-10 46 0l-2-12-10 6-11-12-11 12-10-6Z" fill="${c2}"/>`, cleric: `<path d="M36 52q24-12 48 0v-6q-24-12-48 0Z" fill="${c2}"/><circle cx="60" cy="41" r="5" fill="#fff6d8"/>`, druid: '<path d="M40 44q20-12 40 0" stroke="#5f8a35" stroke-width="5" fill="none"/><path d="m42 40-6-9 10 4Zm18-4-3-11 8 8Zm18 4 8-8-3 11Z" fill="#7fae4a"/>', monk: `<path d="M37 50q23-10 46 0v-7q-23-10-46 0Z" fill="${c1}"/>`, rogue: cowl, warlock: cowl } as Table<string>)[cls] || '';
};

const EYES = ['#4f9a4a', '#4c86c4', '#8a5a2b', '#5f6f86', '#4f9a4a', '#8a5a2b'];
/** Mirrors a drawing made around the middle of a 390 wide picture. */
const both = (art: string) => art + `<g transform="matrix(-1 0 0 1 390 0)">${art}</g>`;

/** Head and shoulders in natural proportions, for the dark and storybook styles. */
function bust({ species, cls, look }: Look, style: Style) {
  const [ink, w] = LINE[style], sk = SKIN[species][look % 6], ss = shade(sk, 0.74), hair = HAIR[(look * 5 + 1) % 6], [c1, c2] = CLOTH[cls], cs = shade(c1, 0.68), cut = look % 3;
  const beast = species === 'dragonborn', bald = beast || species === 'goliath', beard = species === 'dwarf' || (species === 'gnome' && cut === 1), brow = bald ? shade(sk, 0.5) : shade(hair, 0.7);
  const p = (d: string, fill: string) => path(d, fill, ink, w), line = (d: string, c: string, n: number) => path(d, 'none', c, n);
  const face = 'M148 150C146 98 244 98 242 150C243 190 226 222 195 242C164 222 147 190 148 150Z';
  const ears = species === 'elf' ? p('M152 146C130 132 104 118 80 116C92 150 122 186 156 190Z', sk) + path('M146 154C130 144 112 134 98 130C108 150 128 172 150 178Z', ss) + p('M238 146C260 132 286 118 310 116C298 150 268 186 234 190Z', ss)
    : ['gnome', 'orc'].includes(species) ? p('M152 150C138 140 122 132 106 134C112 156 130 180 154 186Z', sk) + p('M238 150C252 140 268 132 284 134C278 156 260 180 236 186Z', ss) : beast ? '' : p('M152 152C138 146 134 176 154 188Z', sk) + p('M238 152C252 146 256 176 236 188Z', ss);
  const horns = species === 'tiefling' ? both(p('M154 112C120 104 100 72 114 34C124 68 148 78 174 88Z', '#4a2a35')) : beast ? both(p('M150 124C138 92 136 58 148 22C160 56 172 76 188 88Z', shade(sk, 0.45)) + p('M150 164C132 158 114 140 104 116C126 122 142 130 154 142Z', shade(sk, 0.6)) + p('M156 200C142 198 128 190 118 176C134 176 146 178 154 182Z', shade(sk, 0.6))) : '';
  const behind = bald ? '' : cut === 1 ? p('M195 62C120 60 112 130 118 190C122 240 104 270 96 312C140 330 250 330 294 312C286 270 268 240 272 190C278 130 270 60 195 62Z', hair) : p('M195 64C132 62 126 118 134 182C140 206 150 214 162 218H228C240 214 250 206 256 182C264 118 258 62 195 64Z', hair) + (cut === 2 ? p('M195 26C168 24 164 72 195 76C226 72 222 24 195 26Z', hair) : '');
  const fringe = bald ? '' : p('M148 176C136 130 146 84 200 76C250 78 256 128 243 178C240 148 230 128 206 108C196 132 166 142 158 150C152 158 150 166 148 176Z', hair) + line('M154 138C160 112 176 98 196 92M150 156C150 122 164 100 188 86M214 100C230 112 240 130 243 150', shade(hair, 1.45), 4);
  const eye = species === 'tiefling' || beast ? '#ffd45e' : species === 'orc' ? '#c9542f' : EYES[look % 6];
  const eyes = [[174, 1], [216, -1]].map(([x, m]) => path(`M${x - 13 * m} 165C${x - 6 * m} 156 ${x + 8 * m} 158 ${x + 11 * m} 169C${x + 4 * m} 175 ${x - 8 * m} 174 ${x - 13 * m} 165Z`, '#fbf3e4') + oval(x, 166, 5.4, 6.4, eye) + oval(x, 166, 2.6, beast ? 6 : 3.4, '#170d0a') + oval(x - 1.5, 163.5, 1.5, 1.5, '#fff')
    + line(`M${x - 14 * m} 164C${x - 6 * m} 154 ${x + 8 * m} 157 ${x + 12 * m} 169`, '#2a130c', 2.8) + line(`M${x - 17 * m} 150C${x - 6 * m} 142 ${x + 6 * m} 146 ${x + 13 * m} 153`, brow, 5)).join('');
  const lines = ink === 'none' ? ss : ink;
  const muzzle = beast ? p('M168 186C176 172 214 172 222 186C228 214 218 240 195 246C172 240 162 214 168 186Z', shade(sk, 1.12)) + oval(184, 190, 3, 4, '#2a1412') + oval(206, 190, 3, 4, '#2a1412') + line('M174 218C186 226 204 226 216 218', '#3a1a16', 3) + [106, 120, 134].map(y => path(`M185 ${y}L195 ${y - 12}L205 ${y}L195 ${y + 5}Z`, shade(sk, 0.62))).join('')
    : line('M198 172C200 184 204 192 201 197C198 200 192 200 189 197', style === 'dark' ? shade(sk, 0.55) : lines, 2.6) + path('M180 215C188 211 192 214 195 214C199 214 203 211 210 214C204 222 188 223 180 215Z', shade(sk, 0.6)) + line('M178 214C188 217 202 217 212 213', shade(sk, 0.35), 1.8);
  const marks = species === 'orc' ? path('M178 218L183 200L188 218ZM202 218L207 200L212 218Z', '#fff3da', ink, w / 2) : species === 'goliath' ? line('M168 112L176 140M186 104V132M206 104V132M222 114L214 140M158 190L172 196M232 190L218 196', shade(sk, 0.55), 5) : cls === 'ranger' || cls === 'barbarian' ? line('M156 184l16 5M155 191l14 5', c2, 3.4) : '';
  const whiskers = beard ? p('M146 158C150 196 164 204 178 204C186 196 204 196 212 204C228 204 240 196 244 158C262 220 252 300 196 336C138 300 128 220 146 158Z', hair) + line('M160 214C164 256 178 290 192 314M180 222C182 260 190 286 196 306M232 214C228 256 214 290 202 314M212 222C210 260 204 282 200 300', shade(hair, 1.35), 3.4) + path('M182 214C190 210 202 210 208 214C202 222 188 222 182 214Z', shade(sk, 0.55)) : '';
  const light = style === 'dark' ? line('M28 470C36 368 84 318 128 302', '#b9d3ff', 4) + line('M362 470C354 368 306 318 262 302', '#ff9a4a', 4) : line(Array.from({ length: 8 }, (_, i) => `M${250 + i * 13} ${318 + i * 8}l-22 ${34 + i * 2}`).join(''), ink, 1.3);
  const size = ['goliath', 'orc', 'dragonborn'].includes(species) ? 'translate(-10 -12) scale(1.05)' : ['halfling', 'gnome', 'dwarf'].includes(species) ? 'translate(16 26) scale(.92)' : 'translate(0 -6)';
  return `<g transform="translate(28 34) scale(3)">${outlined(GEAR[cls], ink, w * 0.7)}</g><g transform="${size}"><g transform="translate(0 30)">${behind}</g>${p('M168 206L166 300C186 318 204 318 224 300L222 206Z', ss)}`
    + p('M28 470C36 368 84 318 160 290L230 290C306 318 354 368 362 470Z', c1) + path('M230 290C306 318 354 368 362 470H214C236 410 240 350 230 290Z', cs) + p('M172 300C180 350 188 400 190 470H232C236 410 232 350 220 300C206 318 186 318 172 300Z', c2)
    + p('M160 284C120 296 104 318 112 340C150 330 176 340 196 362C216 340 250 330 280 340C286 318 270 296 230 284C222 308 208 322 195 326C182 322 168 308 160 284Z', c1) + path('M196 362C216 340 250 330 280 340C286 318 270 296 230 284C222 308 208 322 195 326Z', cs) + (style === 'story' ? path('M160 284C120 296 104 318 112 340C150 330 176 340 196 362C216 340 250 330 280 340C286 318 270 296 230 284C222 308 208 322 195 326C182 322 168 308 160 284Z', 'none', ink, w) : '') + p('M196 338l11 14l-11 14l-11 -14Z', shade(c2, 1.15))
    + `${light}<g transform="translate(0 30)">${ears}${p(face, sk)}${path('M206 108C214 134 204 158 212 176C216 192 204 196 206 206C208 220 200 232 195 242C226 222 243 190 242 150C241 128 226 114 206 108Z', shade(sk, 0.84))}${eyes}${muzzle}${marks}${whiskers}${fringe}${horns}<g transform="translate(3 0) scale(3.2 2.5)">${outlined(hat(cls, c1, c2), ink, w * 0.6)}</g></g></g>`;
}

/** A big round head on a small body, for the cartoon style. */
function chibi({ species, cls, look }: Look) {
  const [ink, w] = LINE.cute, sk = shade(SKIN[species][look % 6], 1.08), hair = shade(HAIR[(look * 5 + 1) % 6], 1.25), [c1, c2] = CLOTH[cls].map(c => shade(c, 1.2)), cut = look % 3;
  const beast = species === 'dragonborn', bald = beast || species === 'goliath', beard = species === 'dwarf' || (species === 'gnome' && cut === 1);
  const p = (d: string, fill: string) => path(d, fill, ink, w);
  const ear = species === 'elf' ? 'M86 212C56 176 28 160 6 160C12 206 44 262 92 260Z' : ['gnome', 'orc'].includes(species) ? 'M86 206C66 184 46 176 28 178C34 214 58 250 92 252Z' : beast ? '' : 'M86 200C54 192 54 256 90 252Z';
  const horns = species === 'tiefling' ? both(p('M104 90C70 80 54 46 72 10C84 44 116 48 142 58Z', '#ffd9a0')) : beast ? both(p('M112 118C94 84 90 44 106 4C122 42 142 66 168 82Z', '#ffe3a8') + p('M84 216C60 206 38 186 26 158C54 164 76 174 92 190Z', shade(sk, 0.7)) + p('M94 272C74 270 56 260 44 244C66 242 82 244 92 250Z', shade(sk, 0.7))) : '';
  const eye = species === 'tiefling' || beast ? '#f2a51f' : EYES[look % 6];
  return p('M112 470C104 390 130 330 195 326C260 330 286 390 278 470Z', c1) + (bald ? '' : p(cut === 1 ? 'M195 34C70 30 48 140 62 230C68 290 90 330 90 372H300C300 330 322 290 328 230C342 140 320 30 195 34Z' : 'M195 34C70 30 48 140 62 230C66 270 84 300 110 312H280C306 300 324 270 328 230C342 140 320 30 195 34Z', hair)) + (cut === 2 && !bald ? oval(195, 30, 42, 36, hair, ink, w) : '')
    + p('M112 470C108 420 114 380 134 352C160 372 230 372 256 352C276 380 282 420 278 470Z', c1) + p('M150 338C170 362 220 362 240 338C262 350 262 366 250 376C222 392 168 392 140 376C128 366 128 350 150 338Z', c2) + oval(195, 384, 13, 13, '#ffd34d', ink, 5)
    + (ear && both(p(ear, sk))) + (beast ? horns : '') + p('M80 210C76 120 130 96 195 96C260 96 314 120 310 210C306 292 254 326 195 326C136 326 84 292 80 210Z', sk)
    + (beard ? p('M80 216C96 262 130 266 150 260C172 246 218 246 240 260C260 266 294 262 310 216C324 300 280 392 195 404C110 392 66 300 80 216Z', hair) : '')
    + (beast ? path('M150 252C168 238 222 238 240 252C262 280 240 316 195 320C150 316 128 280 150 252Z', shade(sk, 1.18)) + path('M176 256l8 6M214 256l-8 6', 'none', ink, 6) + [120, 144, 168].map(y => path(`M183 ${y}L195 ${y - 14}L207 ${y}L195 ${y + 7}Z`, shade(sk, 0.62))).join('') : beard ? '' : path('M182 246q13 6 26 0', 'none', shade(sk, 0.7), 5))
    + [138, 252].map((x, i) => oval(x, 222, 21, 28, ink) + oval(x, 231, 14, 16, eye) + oval(x - 7, 211, 8, 10, '#fff') + oval(x + 8, 236, 4, 5, '#fff') + (beard ? '' : oval(x + (i ? 24 : -24), 264, 15, 9, shade(sk, 0.86)))).join('')
    + path(beast ? 'M172 280C184 294 206 294 218 280Z' : 'M178 268C184 284 206 284 212 268Z', '#c23b4b', ink, 5) + (species === 'orc' ? path('M170 274L176 252L184 274ZM206 274L214 252L220 274Z', '#fff', ink, 4) : '')
    + (species === 'goliath' ? path('M130 122L142 156M172 108V144M218 108V144M260 122L248 156', 'none', shade(sk, 0.6), 9) : bald ? '' : p('M74 220C60 120 110 44 195 44C280 44 330 120 316 220C300 200 290 176 284 152C262 164 226 158 204 132C184 164 130 170 108 158C104 184 92 204 74 220Z', hair) + path('M112 106C128 82 150 70 176 66', 'none', shade(hair, 1.4), 10))
    + `${beast ? '' : horns}<g transform="translate(-147 -44) scale(5.7 3.7)">${outlined(hat(cls, c1, c2), ink, 1.3)}</g><g transform="translate(156 186) scale(2)">${outlined(GEAR[cls], ink, 5)}</g>`;
}

/** Built from whole squares on a 64 by 72 grid. The picture is drawn that small and then enlarged. */
function sprite({ species, cls, look }: Look) {
  const sk = SKIN[species][look % 6], ss = shade(sk, 0.78), hair = HAIR[(look * 5 + 1) % 6], light = shade(hair, 1.4), [c1, c2] = CLOTH[cls], cs = shade(c1, 0.7), cut = look % 3;
  const beast = species === 'dragonborn', bald = beast || species === 'goliath', beard = species === 'dwarf' || (species === 'gnome' && cut === 1), eye = species === 'tiefling' || beast ? '#f2b01f' : EYES[look % 6];
  const box = (x: number, y: number, w: number, h: number, fill: string) => `<path d="M${x} ${y}h${w}v${h}h${-w}Z" fill="${fill}"/>`, shape = (d: string, fill: string) => `<path d="${d}" fill="${fill}"/>`;
  const mirror = (art: string) => art + `<g transform="matrix(-1 0 0 1 64 0)">${art}</g>`;
  const ears = species === 'elf' ? shape('M22 28L8 20L12 30L22 37Z', sk) + shape('M42 28L56 20L52 30L42 37Z', ss) : ['gnome', 'orc'].includes(species) ? shape('M22 28L13 25L16 33L22 37Z', sk) + shape('M42 28L51 25L48 33L42 37Z', ss) : beast ? '' : box(18, 29, 3, 6, sk) + box(43, 29, 3, 6, ss);
  const horns = species === 'tiefling' || beast ? mirror((beast ? box(20, 11, 5, 7, '#f0d0a0') + box(20, 5, 3, 7, '#f0d0a0') + box(16, 24, 5, 3, ss) + box(13, 22, 4, 3, ss) + box(17, 36, 4, 3, ss) : box(18, 15, 5, 5, '#f0d0a0') + box(15, 11, 4, 6, '#f0d0a0') + box(13, 5, 3, 8, '#f0d0a0'))) : '';
  return `<g transform="translate(5 1) scale(.5)">${GEAR[cls]}</g>` + (bald ? '' : shape(cut === 1 ? 'M16 48V22L21 12L28 8H36L43 12L48 22V48Z' : 'M17 38V22L21 12L28 8H36L43 12L47 22V38Z', hair)) + (cut === 2 && !bald ? box(27, 3, 10, 6, hair) + box(29, 4, 4, 1, light) : '')
    + shape('M6 73L8 58L18 50H46L56 58L58 73Z', c1) + shape('M40 50H46L56 58L58 73H42Z', cs) + box(27, 42, 10, 10, ss) + shape('M26 52H38L36 73H28Z', c2) + shape('M20 48H26L32 54L38 48H44L46 53L33 61H31L18 53Z', c1) + shape('M38 48H44L46 53L33 61V54Z', cs) + box(30, 56, 4, 4, '#ffcc4d')
    + ears + shape('M22 16H42L44 19V40L40 45H24L20 40V19Z', sk) + shape('M40 18H44V40L40 45H38V40H40Z', ss)
    + (beard ? shape('M18 30H21V37H27V39H37V37H43V30H46V50L40 59H24L18 50Z', hair) + [24, 29, 34, 39].map(x => box(x, 45, 1, 10, light)).join('') : '')
    + [25, 36].map(x => box(x, 28, 4, 6, '#fff') + box(x + 1, 29, 3, 5, eye) + box(x + 2, 30, 2, 3, '#1c1226') + box(x - 1, 25, 6, 1, bald ? shade(sk, 0.5) : shade(hair, 0.8)) + box(x, 27, 4, 1, '#1c1226')).join('')
    + (beast ? shape('M25 36H39L41 40L38 46H26L23 40Z', shade(sk, 1.15)) + box(28, 38, 2, 2, '#1c1226') + box(34, 38, 2, 2, '#1c1226') + box(27, 43, 10, 1, '#5c2530') + mirror(box(27, 18, 4, 2, ss)) + box(30, 21, 4, 2, ss) : box(32, 34, 1, 4, ss) + box(30, 38, 3, 1, ss) + box(29, 41, 6, 1, shade(sk, 0.45)))
    + (species === 'orc' ? box(28, 39, 2, 3, '#fff') + box(35, 39, 2, 3, '#fff') : '') + (cls === 'ranger' || cls === 'barbarian' ? box(21, 35, 4, 1, c2) + box(21, 38, 3, 1, c2) : '')
    + (species === 'goliath' ? [24, 29, 34, 39].map(x => box(x, 18, 1, 5, shade(sk, 0.6))).join('') : bald ? '' : shape('M18 32V18L24 9H40L46 18V32H44L43 24L37 18L30 22L22 24L20 32Z', hair) + box(22, 17, 2, 2, light) + box(24, 14, 3, 2, light) + box(27, 12, 7, 1, light) + box(24, 19, 4, 1, light))
    + horns + `<g transform="translate(-7 0) scale(.65 .5)">${hat(cls, c1, c2)}</g>`;
}

/** Everything needed to show one hero: the drawing, its frame, and whether it must be turned into pixels. */
export const hero = (look: Look, style: Style) => style === 'pixel' ? { art: sprite(look), box: [2, 0, 60, 70] } : style === 'cute' ? { art: chibi(look), box: [0, -14, 390, 455] } : { art: bust(look, style), box: [20, 14, 350, 408] };
export const backdrop = (cls: string, style: Style) => ({ dark: '#2c3850', story: '#c9d3b0', pixel: shade(BACK[cls], 0.72), cute: shade(BACK[cls], 1.08) })[style];
