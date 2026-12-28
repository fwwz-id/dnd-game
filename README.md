# Dungeon Night

A private D&D-style game for friends and family. Players build heroes, keep a roster of them, pick one for each adventure, and play a story told by an AI narrator. The game rolls the dice and keeps the rules.

## Run it

    cp .env.example .env     # add your narrator key and an invite code
    docker compose up -d --build

The game now answers on http://127.0.0.1:3000, for this computer only. To open it to your friends, install [Caddy](https://caddyserver.com) on the same computer, point a domain at it, and add this to `/etc/caddy/Caddyfile`. Caddy gets the https certificate by itself.

    your.domain {
        encode
        reverse_proxy 127.0.0.1:3000
    }

Then run `sudo systemctl reload caddy`. To update the game, run `git pull && docker compose up -d --build`. A turn in progress is finished first.

The live game does this by itself: after each merge to `main`, [GitHub](.github/workflows/deploy.yml) runs the tests and then has the server run `deploy.sh`. If the tests or the build fail, the running version stays up.

Everything is saved in one SQLite file in the `data` volume. To back it up:

    docker run --rm -v dungeon-night_data:/data -v "$PWD":/backup alpine tar czf /backup/game-backup.tgz /data

### While developing

You need Go 1.27 and Node 22. The Go program contains the built screens, so build them first.

    npm --prefix web ci --ignore-scripts && npm --prefix web run build && npm --prefix web test
    go test ./...
    set -a; . ./.env; set +a; go run .

To work on the screens, keep the server running and use `npm --prefix web run dev`, which reloads as you edit.

### A full game as a test

`e2e/` plays the game on two phone-sized browsers: two friends sign up, make heroes, split up, meet again and fight. Every push to a branch other than `main` plays a whole adventure with the practice narrator, for free.

    go build -o dungeon-night . && cd e2e && npm ci && npx playwright install chromium && npm test

To try the real narrator, open [Full game](https://github.com/fwwz-id/dnd-game/actions/workflows/e2e.yml) and press **Run workflow**. It plays about ten turns, shows the story on the page of the run, and costs 1 to 2 cents. It stops at $0.03 or 60 requests (`e2e/narrator.ts`). It needs the narrator key as `NARRATOR_KEY` in the [secrets of the repository](https://github.com/fwwz-id/dnd-game/settings/secrets/actions).

## The narrator

Any AI service with an OpenAI-style address works. Set three lines in `.env`:

    NARRATOR_URL=https://ai.sumopod.com/v1
    NARRATOR_MODEL=glm-5.3-flash
    NARRATOR_KEY=your key

Put the key only in `.env` on your server. The start-up log says which narrator is in use.

Measured on SumoPod on 27 December 2026 with `glm-5.3-flash`: about $0.0004 per narrated turn, so around $0.05 for an evening of 120 turns, and usually 5 to 13 seconds per turn. SumoPod charged $0.015 per million tokens in and $0.25 per million out. For cleaner Bahasa Indonesia, change the model to `deepseek-v4.1-flash-1214` ($0.15 in, $0.60 out), which costs several times more but is still cheap. `DAILY_TURNS` caps what each player can use.

Without a narrator the game runs with a simple practice narrator that only knows the written adventures, in English.

## How it works

| File | What it does |
|---|---|
| `game/rules.json` | Races, classes, spells and monsters. The screens are built with the same file |
| `game/rules.go` | Making heroes, character maths, level-ups |
| `game/choices.go` | What a class lets its player choose: fighting style, prepared spells, animal shapes and so on |
| `game/engine.go` | Dice, turns, combat, rest. No AI |
| `game/pack.go` | Weapons, armor, giving things away, stealing, using skills and things from the pack. No AI |
| `game/party.go` | Splitting up, clocks, walking, camps and meeting again. No AI |
| `game/narrator.go`, `narrator.txt` | The narrator's instructions, and the tools it may use to change the game |
| `game/adventures.json`, `adventures.go` | The four written adventures, and checks for AI-written ones |
| `server.go` | Accounts and the web API |
| `room.go` | Live games: one action at a time, sent to every player as it happens |
| `narrator.go` | Talks to the AI service |
| `store.go` | The SQLite file |
| `web/src/*.tsx`, `style.css` | The screens, in TypeScript with Preact. Colours and fonts of the four looks are at the top of `style.css` |
| `web/src/heroes.ts`, `world.ts` | The drawings of heroes, monsters, places and maps in all four looks |
| `web/src/rules.ts` | The rules data with its types, and suggestions for new heroes |
| `web/src/text.ts` | Every translation and explanation. Write screens in English with `` t`...` ``, then add the Indonesian here; a test lists what is missing |
| `web/src/api.ts` | Talks to the server |

The AI never rolls dice or edits a character. It asks the engine to, and narrates the result. Events during play are written in the game's own language, English or Bahasa Indonesia.

A hero can be on one adventure at a time, so two games never overwrite each other's experience and gold.

`go test ./...` plays every adventure with every class and checks the server with a stand-in for the AI service.

## Rules and simplifications

Based on the D&D System Reference Document 5.2.1 (the 2024 rules). Levels 1 to 20. Fights are on a board of 8 by 10 squares of 1.5 m (`game/grid.go`), with one map for every kind of place in `game/maps.txt`. Every class has its powers with the one subclass the SRD gives it. Every hero starts with good picks for all choices, and players change them when the rules allow it; a pick that nobody has looked at yet can be made at any time outside a fight.

All spells of levels 0 to 9 are in: those that matter in a fight follow the rules, and for the others the narrator tells what happens. Shield, Counterspell and Hellish Rebuke happen by themselves when they help, and a player can switch them off.

The built-in adventures are for levels 1 to 3; adventures that players make up fit their level. Of the class powers these are missing: Fast Hands, Wild Companion, Memorize Spell, the poison of Cunning Strike, throwing back a deflected attack, the Pacts of the Tome and the Chain, and a part of the invocations. Simpler than in the rules: a cleric picks the spell of Divine Intervention after a long rest, a foe under Abjure Foes stays where it is, Step of the Wind takes no friend along, and a banished foe comes back once no other foe is left. A cleric’s Wish from Divine Intervention needs no longer rest than other spells, a Dragon Companion needs concentration, the Boon of Fate and Peerless Skill help only your own rolls, and Truesight, Feral Senses and Use Magic Device matter only in the story. Some powers that ask for a quick answer at the table happen by themselves, such as Cutting Words, Deflect Attacks and Tactical Mind.

Some spells are simpler than in the rules: Enlarge/Reduce only enlarges, Blindness/Deafness only blinds, Grease only makes foes fall, Gust of Wind pushes only foes, Heat Metal always hurts the same foe, Goodberry heals at once, Expeditious Retreat and Jump simply give more squares, and True Strike uses the weapon in hand. Prayer of Healing works once a day for each hero. Spells that last while you concentrate can be used again from your next turn on. Bestow Curse only adds damage, Protection from Energy covers all five kinds, Revivify needs no diamond, and clouds, ice and spirits bother only foes. Darkness, Silence and Fog Cloud have no effect on the board. Of the strongest spells, the largest blasts reach six squares from their center, Wish heals the whole party in a fight and is up to the narrator outside, Flesh to Stone ends only with concentration, Forcecage and Maze take a foe off the board, Reverse Gravity holds foes in place, Time Stop ends when you touch a foe, and Shapechange, Antimagic Field and Animal Shapes are only for the story. A new spell goes at the end of `SPELLS` in `game/rules.json`, so that heroes keep the magic the game picked for them.

Every weapon, armor and feat is in. Where an adventure starts there is a shop with the official prices, rounded up to whole gold; gear sells for half. Ammunition does not run out, long weapons threaten only the squares next to you when a foe walks away, a held foe tries to break free at the end of its turn, and moving away from it lets it go. The talent Magic Initiate comes with fixed spells.

The 90 monsters have their official attacks and powers: grips, webs, songs, paralysing claws, life drain, charges, parries and more (`game/grid.go`, from `foeTurn` on). A held or webbed hero gets a Break free action; a web always gives way on a check of 10. A paralysed hero loses a turn. Left out: hiding, walking through walls, weakness to sunlight, swimming, the spells of the cultist fanatic besides Hold Person and Spiritual Weapon, and the mimic’s disguise. The strongest ones act again at the end of their turn, which stands for legendary actions, and can shrug off a few spells that would stop them. Alone, a hero is attacked once a turn. Of the shapes a druid takes, only the wolves’ bite does more than damage.

House rules: large monsters take one square too. A class with Weapon Mastery masters every weapon it owns. Everyone owns their own weapons and armor. Changing weapons is free, a shield takes an action in a fight, and armor cannot be changed there. Heroes cannot wear armor that their class is not trained for, where the rules only make it a bad idea. Handing something to a friend next to you is free once a turn, then takes an action. A hero can steal from a friend: Sleight of Hand against 10 plus the friend's Perception. A thief who is caught gets nothing, and stealing from that friend is 5 harder until they sleep. Solo heroes face weaker foes. If the whole party falls, they wake up at the start and lose half their gold instead of dying for good.

This work includes material from the System Reference Document 5.2.1 ("SRD 5.2.1") by Wizards of the Coast LLC, available at https://www.dndbeyond.com/srd. The SRD 5.2.1 is licensed under the Creative Commons Attribution 4.0 International License, available at https://creativecommons.org/licenses/by/4.0/legalcode. This project is not affiliated with or endorsed by Wizards of the Coast.
