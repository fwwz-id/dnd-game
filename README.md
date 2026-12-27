# Dungeon Night

A private D&D-style game for friends and family. Players build heroes, keep a roster of them, pick one for each adventure, and play a story told by an AI narrator. The game rolls the dice and keeps the rules.

## Run it

You need Node 22.13 or newer.

    npm install
    npm run build            # builds the screens into web/dist
    cp .env.example .env     # add your narrator key and an invite code
    npm start                # http://localhost:3000

Or with Docker:

    docker build -t dungeon-night .
    docker run -d -p 3000:3000 --env-file .env -v dungeon-data:/data dungeon-night

Put it behind HTTPS before sharing it (Caddy does this in two lines), then set `SECURE_COOKIES=1` and `TRUST_PROXY=1`. Everything is saved in one file, `data/game.db`. Back that file up.

## The narrator

Any AI service with an OpenAI-style address works. Set three lines in `.env`:

    NARRATOR_URL=https://ai.sumopod.com/v1
    NARRATOR_MODEL=glm-5.3-flash
    NARRATOR_KEY=your key

Put the key only in `.env` on your server. The start-up log says which narrator is in use.

Measured on SumoPod on 27 December 2026 with `glm-5.3-flash`: about $0.0004 per narrated turn, so around $0.05 for an evening of 120 turns, and usually 5 to 13 seconds per turn. SumoPod charged $0.015 per million tokens in and $0.25 per million out. For cleaner Bahasa Indonesia, change the model to `deepseek-v4.1-flash-1214` ($0.15 in, $0.60 out), which costs several times more but is still cheap. `DAILY_TURNS` caps what each player can use.

To use Claude instead, leave the NARRATOR lines out and set `ANTHROPIC_API_KEY`. The model is Claude Opus 5.6 unless you set `DM_MODEL`; it requires 30-day data retention at Anthropic, and the API's fallback model answers if a safety filter declines a turn. With neither, the game runs with a simple practice narrator that only knows the written adventures.

## How it works

| File | What it does |
|---|---|
| `public/rules.js` | Races, classes, spells, monsters and character maths |
| `public/engine.js` | Dice, turns, combat, rest, level-ups. No AI |
| `public/dm.js` | The narrator's instructions, and the tools it may use to change the game |
| `public/adventures.js` | The four written adventures, and the format for AI-written ones |
| `web/src/*.tsx`, `style.css` | The screens and drawings, in TypeScript with Preact |
| `web/src/rules.ts` | The only place the screens touch the rules, with their types |
| `web/src/text.ts` | Every translation and explanation. Write screens in English with `` t`...` ``, then add the Indonesian here; a test lists what is missing |
| `web/src/api.ts` | Talks to the server |
| `server/` | Accounts, saved data, live games, and the AI services |

To work on the screens, run the server, then `npm --prefix web run dev`, which reloads as you edit.

The AI never rolls dice or edits a character. It asks the engine to, and narrates the result.

`npm test` plays all adventures with every class and checks the server against stand-ins for the AI services.

## Rules and simplifications

Based on the D&D System Reference Document 5.2.1 (the 2024 rules). Levels 1 to 5. To keep it playable on a phone there is no grid or movement distance, area spells hit a fixed number of foes, and subclasses, Wild Shape and most feats are not in yet. Level 4 raises your main ability, and new spells are chosen for you. Solo heroes face weaker foes. If the whole party falls, they wake up at the start and lose half their gold instead of dying for good.

This work includes material from the System Reference Document 5.2.1 ("SRD 5.2.1") by Wizards of the Coast LLC, available at https://www.dndbeyond.com/srd. The SRD 5.2.1 is licensed under the Creative Commons Attribution 4.0 International License, available at https://creativecommons.org/licenses/by/4.0/legalcode. This project is not affiliated with or endorsed by Wizards of the Coast.
