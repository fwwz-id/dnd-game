// Plays the game the way a person does: on a phone, by tapping what is on the screen.
import assert from 'node:assert/strict';
import type { Browser, Locator, Page } from 'playwright';
import type { Game } from '../web/src/api.ts';
import { t } from '../web/src/text.ts';

declare global { interface Window { game?: Game; changes: number; stream: EventSource } }

export class Player {
  /** The game as this player's screen last received it, and how often it changed. */
  g!: Game; changes = 0;
  readonly name: string; readonly page: Page;
  private constructor(name: string, page: Page) { this.name = name; this.page = page; }

  static async join(browser: Browser, url: string, name: string, cls: string) {
    const page = await (await browser.newContext({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true })).newPage();
    page.setDefaultTimeout(10_000);
    await page.addInitScript(() => {
      window.changes = 0;
      window.EventSource = class extends EventSource {
        constructor(url: string | URL) { super(url); window.stream = this; this.addEventListener('game', e => { window.game = JSON.parse(e.data); window.changes++; }); }
      };
    });
    const p = new Player(name, page);
    await page.goto(url);
    await p.tap(t`New here? Create an account`);
    for (const [field, value] of [['name', name], ['password', 'only-for-this-test'], ['invite', 'e2e']]) await page.fill(`[name=${field}]`, value);
    await p.tap(t`Create account`);
    await p.tap(t`Create a hero`);
    await p.tap(t`Next`);
    await page.locator('.opt', { hasText: cls }).first().click();
    await p.tap(t`Next`);
    await p.tap(t`Skip to the name`);
    await page.fill('[name=hero]', name);
    await p.tap(t`Save hero`);
    await page.waitForURL(/#hero-/);
    await page.goto(url + '#home');
    return p;
  }

  button(name: string): Locator { return this.page.getByRole('button', { name, exact: true }); }
  tap(name: string) { return this.button(name).click(); }
  get me() { return this.g.seats.find(s => s.player === this.name)!; }
  get turn() { return (this.g.combat ? this.g.combat.turn : this.g.turn)?.id; }
  get up() { return this.g.status === 'playing' && this.me.hp > 0 && (this.turn === this.me.id || !this.g.combat && !this.g.turn); }
  get place() { return this.g.adventure.places.find(x => x.id === this.g.place)?.name; }

  async look() {
    const seen = await this.page.evaluate(() => window.game && { g: window.game, changes: window.changes });
    if (seen) Object.assign(this, seen);
    return !!seen;
  }

  async say(text: string) {
    await this.page.locator('.say textarea').fill(text);
    await this.tap(t`Do it`);
  }

  /** Drags the story with a finger while the narrator keeps talking, down for earlier text. Gives the distance to the newest text after each drag. */
  async reread(...drags: number[]) {
    const log = this.page.locator('.tale-log'), touch = await this.page.context().newCDPSession(this.page), gaps: number[] = [];
    const talking = await this.page.evaluate(() => {
      let text = 'Once upon a time. '.repeat(60);
      window.stream.dispatchEvent(new MessageEvent('game', { data: JSON.stringify({ ...window.game, busy: true }) }));
      return window.setInterval(() => window.stream.dispatchEvent(new MessageEvent('speak', { data: JSON.stringify({ text: text += 'And then? ' }) })), 100);
    });
    await this.page.waitForTimeout(200);
    for (const far of drags) {
      const box = (await log.boundingBox())!, x = box.x + box.width / 2, y = box.y + box.height / 2;
      for (let i = 0; i <= 20; i++) await touch.send('Input.dispatchTouchEvent', { type: i ? 'touchMove' : 'touchStart', touchPoints: [{ x, y: y + far * i / 20 }] });
      await touch.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
      await this.page.waitForTimeout(300);
      gaps.push(await log.evaluate(b => b.scrollHeight - b.scrollTop - b.clientHeight));
    }
    await this.page.evaluate(id => {
      clearInterval(id);
      window.stream.dispatchEvent(new MessageEvent('game', { data: JSON.stringify({ ...window.game, busy: false }) }));
    }, talking);
    return gaps;
  }

  async travel(place: string, alone = false) {
    await this.page.locator('.menu button').nth(4).click();
    await this.page.locator('.spot').nth(this.g.adventure.places.findIndex(p => p.id === place)).click();
    await this.tap(alone ? t`Go alone` : this.g.seats.some(s => s !== this.me && !s.dead) ? t`Go together` : t`Go`);
  }

  async sleep() {
    await this.tap(t`Heal and rest`);
    await this.page.locator('dialog button', { hasText: t`Long rest` }).click();
  }

  /** One tap or two in a fight: attack when a foe is in reach, else walk to one, else end the turn. */
  async fight() {
    const { page, g, me } = this, c = g.combat!, turn = c.turn!, board = g.board!;
    const start = page.locator('.btn.start');
    if (await start.isVisible()) await start.click();
    const weapon = me.sheet.attacks.findIndex(a => Object.keys(board.aims[a.id] || {}).length);
    if ((turn.action || turn.attacks) && weapon >= 0) {
      await page.locator('.act8 button').first().click();
      await page.locator('.arms button').nth(weapon).click();
      return page.locator('.yes .btn:not(.plain)').click();
    }
    const far = (a: number, b: number) => Math.max(Math.abs(a % 8 - b % 8), Math.abs((a >> 3) - (b >> 3)));
    const nearest = (at: number) => Math.min(...c.foes.filter(f => f.hp > 0 && !f.fled).map(f => far(at, c.spots[f.id])));
    const goal = board.reach.map((q, i) => ({ i, d: nearest(q.at) })).sort((a, b) => a.d - b.d)[0];
    if (turn.action && turn.steps && goal && goal.d < nearest(c.spots[me.id])) {
      await page.locator('.sq.go').nth(goal.i).click();
      return this.button(t`Walk here`).or(this.button(t`Go anyway`)).click();
    }
    return page.locator('.yes').getByRole('button', { name: t`End turn` }).click();
  }
}

/** Taps every die that waits, until the game is quiet on all phones. */
export async function settle(players: Player[], seconds: number) {
  let quiet = 0;
  for (const end = Date.now() + seconds * 1000; quiet < 3;) {
    assert(Date.now() < end, 'The game got stuck: ' + players.map(p => `${p.name} busy=${p.g?.busy} die=${p.g?.roll?.label}`).join(', '));
    quiet++;
    for (const p of players) {
      const die = p.page.locator('.throw .btn:enabled');
      if (await die.isVisible()) { quiet = 0; await die.click({ timeout: 2000 }).catch(() => {}); } // it may have rolled by itself
      if (!await p.look() || p.g.busy || p.g.roll) quiet = 0;
    }
    await players[0].page.waitForTimeout(60);
  }
}

/** Does something on one phone and waits until its result is there. */
export async function play(p: Player, players: Player[], seconds: number, action: () => Promise<unknown>) {
  const before = p.changes;
  await action();
  for (const end = Date.now() + 10_000; p.changes === before; await p.page.waitForTimeout(30)) {
    await p.look();
    assert(Date.now() < end, `Nothing happened for ${p.name}. The screen says: ${await p.page.locator('#toast').textContent({ timeout: 100 }).catch(() => 'nothing')}`);
  }
  await settle(players, seconds);
}
