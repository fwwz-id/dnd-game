// Two friends play on two phones, against the real server with an empty save file.
// Practice narrator: a whole adventure, free. REAL=1: a short, limited game with the real AI.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { appendFileSync, mkdirSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { chromium } from 'playwright';
import { t } from '../web/src/text.ts';
import { meter } from './narrator.ts';
import { Player, play, settle } from './player.ts';

const real = !!process.env.REAL, wait = real ? 180 : 15, port = 20_000 + process.pid % 10_000, url = `http://127.0.0.1:${port}/`;
const { NARRATOR_URL = 'https://ai.sumopod.com/v1', NARRATOR_MODEL = 'deepseek-v4.1-flash-1214', NARRATOR_KEY, ...env } = process.env;

test('two friends split up, meet again and fight', { timeout: 15 * 60_000 }, async () => {
  if (real) assert(NARRATOR_KEY, 'The real narrator needs its key. Add NARRATOR_KEY to the secrets of the repository.');
  const ai = real ? await meter(NARRATOR_URL, NARRATOR_KEY!) : null;
  const dir = mkdtempSync(join(tmpdir(), 'e2e-'));
  const server = spawn(process.env.GAME || '../dungeon-night', { stdio: 'inherit', env: { ...env, ADDR: `127.0.0.1:${port}`, DB_FILE: join(dir, 'game.db'), INVITE_CODE: 'e2e', ...(ai && { NARRATOR_URL: ai.url, NARRATOR_MODEL }) } });
  const browser = await chromium.launch(), both: Player[] = [], story: string[] = [];
  try {
    for (let i = 0; !await fetch(url).catch(() => null); i++) { assert(i < 100, 'The server did not start.'); await new Promise(r => setTimeout(r, 100)); }
    both.push(...await Promise.all([Player.join(browser, url, 'Ana', 'Fighter'), Player.join(browser, url, 'Budi', 'Ranger')]));
    await adventure(both, story);
  } catch (err) {
    mkdirSync('screens', { recursive: true });
    for (const p of both) await p.page.screenshot({ path: `screens/${p.name}.png` }).catch(() => {});
    throw err;
  } finally {
    if (real) report(both, story, ai!.spent);
    await browser.close();
    server.kill();
    ai?.close();
    rmSync(dir, { recursive: true });
  }
  assert.equal(ai?.spent.refused ?? 0, 0, 'The test reached its spending limit.');
  assert.deepEqual(story, [], 'The story has mistakes.');
});

async function adventure(both: Player[], wrong: string[]) {
  const [ana, budi] = both, secret = 'Aku diam-diam sembunyiin koin perak punyaku di bawah kursi.';
  const act = async (p: Player, action: () => Promise<unknown>) => { await play(p, both, wait, action); check(both, wrong); };
  const apart = () => ana.g.groups.length > 1;

  await ana.tap(t`New adventure`);
  await ana.page.locator('.tale', { hasText: 'Thornwick' }).click();
  await ana.tap(t`Begin the adventure`);
  await ana.page.waitForURL(/#play-/);
  await settle([ana], wait);
  const [up, down] = await ana.reread(60, -300);
  assert(up > 40, `The story pulled Ana back down while she was reading: ${up}px from the end.`);
  assert(down < 2, `The story stopped following after Ana went back to the end: ${down}px from it.`);
  await budi.tap(t`Join with a code`);
  await budi.page.fill('[name=code]', ana.g.code);
  await budi.tap(t`Join the party`);
  await budi.page.waitForURL(/#play-/);
  await settle(both, wait);
  assert.equal(ana.g.seats.length, 2);

  // Ana leaves alone, and Budi does something she must not know about.
  if (!ana.up) await act(ana, () => ana.page.getByRole('button', { name: t`Skip their turn` }).click());
  await act(ana, () => ana.travel('road', true));
  assert(apart() && ana.g.seats.length === 1 && budi.g.place === 'inn', 'Ana did not leave alone.');
  await act(budi, () => budi.say(secret));
  await act(ana, () => ana.g.combat ? ana.fight() : ana.say('Aku lihat sekeliling pelan-pelan.'));
  assert(!JSON.stringify(ana.g.log).includes('koin perak'), 'Ana can read what Budi did without her.');

  for (let i = 0; apart(); i++) { // Ana may have moved on, or woken up at the start after a lost fight
    assert(i < 6, 'They never met again.');
    if (budi.g.combat) { await act(budi, () => budi.fight()); continue; }
    const links = budi.g.adventure.places.find(p => p.id === budi.g.place)!.links;
    await act(budi, () => budi.travel(links.includes(ana.g.place) ? ana.g.place : 'road'));
  }
  assert.deepEqual([ana.g.seats.length, ana.g.place, ana.g.log.at(-1)?.id], [2, budi.g.place, budi.g.log.at(-1)?.id], 'They do not share one story again.');

  // The practice game goes on until the story is won. The real one ends after a few rounds of one fight.
  for (let taps = 0, rounds = 0, now = ''; ana.g.status === 'playing'; taps++) {
    assert(taps < 600, 'The adventure never ends.');
    const p = both.find(p => p.up) ?? assert.fail('Nobody can act.'), c = ana.g.combat;
    if (real) {
      if (c && now !== (now = `${c.round}:${c.turn!.id}`)) rounds++;
      if (rounds > 4 || rounds && !c) return;
      assert(c || taps < 5, 'The narrator never started a fight.');
    }
    await act(p, () => c ? p.fight() : real ? p.say('Aku cari goblin yang nyerang gerobak, terus langsung aku serang!') : onward(p));
  }
  assert.equal(ana.g.status, 'won');
  await ana.button(t`Choose another adventure`).waitFor();
}

/** The next step to the end of the practice adventure. */
async function onward(p: Player) {
  const { g } = p, tired = g.seats.some(s => s.hp < s.sheet.hpMax);
  if (tired && ((g.rests?.long ?? 0) < 2 || g.walked >= 480)) return p.sleep();
  // Talking works only once. The practice narrator knows English words for a fight.
  if (g.place === 'cellar') return p.say(g.log.some(e => e.t === 'say' && e.text.includes('ngobrol')) ? 'Attack!' : 'Aku ajak Skrag ngobrol.');
  return p.travel({ inn: 'road', road: 'mill', mill: 'cellar' }[g.place]!);
}

/** Looks for mistakes a program can see. Reading the story in the report finds the rest. */
function check(both: Player[], wrong: string[]) {
  const add = (text: string) => { if (!wrong.includes(text)) wrong.push(text); };
  for (const { g, name } of both) {
    for (const e of g.log) {
      if (e.t === 'error') add(`${name} saw an error: ${e.text}`);
      if (!real || e.t !== 'narration') continue;
      if (/OPTIONS|OPSI:|PILIHAN:|<\/?\w+>|tool_call|\*\*/.test(e.text) || g.seats.some(s => e.text.includes(s.id))) add(`Technical text in the story: ${e.text}`);
      if ((e.text.match(/\b(and|you|your|with|is|are|they)\b/gi)?.length ?? 0) > 2) add(`English in the story: ${e.text}`);
    }
    if (g.stuck) add(`The narrator got stuck for ${name}.`);
    if (real && !g.combat && g.status === 'playing' && (g.options?.length ?? 0) < 2) add(`${name} got no options after: ${JSON.stringify(g.log.at(-1))}`);
  }
}

/** The story of each player and what it cost, for the page of the run on GitHub. */
function report(both: Player[], wrong: string[], spent: { requests: number; dollars: number }) {
  const line = (e: Player['g']['log'][number]) => e.t === 'roll' ? `*${e.who}, ${e.label}: ${e.total}${e.attack ? '' : ` / ${e.dc}`}, ${e.ok ? 'ok' : 'no'}*` : e.t === 'say' ? `**${e.who}:** ${e.text}` : e.t === 'event' ? `*${e.text}*` : e.text;
  const text = [`## Real narrator: ${spent.requests} requests, $${spent.dollars.toFixed(4)}`, ...wrong.map(w => `- ⚠️ ${w}`), ...both.filter(p => p.g).map(p => `### ${p.name} reads\n\n${p.g.log.map(line).join('\n\n')}`)].join('\n\n') + '\n';
  if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, text);
  else console.log(text);
}
