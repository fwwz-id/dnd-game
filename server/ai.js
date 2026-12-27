// Talks to Claude. One function narrates a turn (with tools), one writes a new adventure.
import Anthropic from '@anthropic-ai/sdk';
import { ADVENTURE_SCHEMA, writerPrompt, cleanAdventure } from '../public/adventures.js';
import { makeCompatibleAI } from './ai-compatible.js';

const MODEL = process.env.DM_MODEL || 'claude-opus-5-6';
const EFFORT = process.env.DM_EFFORT || 'low'; // storytelling at chat speed; try "medium" for deeper plots
const FALLBACK = { betas: ['server-side-fallback-2026-07-01'], fallbacks: 'default' };
const MAX_STEPS = 10;

export function makeAI() {
  // Any OpenAI-style service wins when it is configured; otherwise Claude; otherwise practice mode.
  const { NARRATOR_URL: url, NARRATOR_KEY: key, NARRATOR_MODEL: model } = process.env;
  if (url || key || model) {
    if (!url || !model) throw new Error('Set both NARRATOR_URL and NARRATOR_MODEL to use your own AI service.');
    return makeCompatibleAI({ url, key, model, extra: JSON.parse(process.env.NARRATOR_OPTIONS || '{}') });
  }
  if (!process.env.ANTHROPIC_API_KEY && !process.env.ANTHROPIC_AUTH_TOKEN) return null;
  const client = new Anthropic({ timeout: 120_000 });
  const friendly = err => {
    if (err.friendly) return err;
    if (err instanceof Anthropic.AuthenticationError) err.friendly = 'The narrator cannot sign in. Check the API key on the server.';
    else if (err instanceof Anthropic.RateLimitError) err.friendly = 'The narrator is catching their breath. Try again in a minute.';
    else if (err instanceof Anthropic.APIConnectionError) err.friendly = 'The narrator cannot be reached right now. Try again shortly.';
    else if (err instanceof Anthropic.APIError) err.friendly = `The narrator had a problem (${err.status || 'no reply'}). Nothing you did is lost.`;
    return err;
  };

  async function narrate({ system, prompt, tools, onText }) {
    const byName = Object.fromEntries(tools.map(t => [t.name, t]));
    const messages = [{ role: 'user', content: prompt }];
    let story = '', badJson = 0;
    try {
      for (let step = 0; step < MAX_STEPS; step++) {
        let part = '', msg;
        const stream = client.beta.messages.stream({
          model: MODEL, max_tokens: 16000, ...FALLBACK,
          thinking: { type: 'adaptive' }, output_config: { effort: EFFORT },
          // The rules and this adventure's notes never change, so they are cached between turns.
          system: [{ type: 'text', text: system, cache_control: { type: 'ephemeral' } }],
          cache_control: { type: 'ephemeral' },
          tools: tools.map(t => ({ name: t.name, description: t.description, input_schema: t.inputSchema, eager_input_streaming: true })),
          messages,
        });
        stream.on('text', t => { part += t; onText(story ? `${story}\n\n${part}` : part); });
        try { msg = await stream.finalMessage(); badJson = 0; } catch (err) { if (err instanceof Anthropic.APIError || badJson++ >= 1) throw err; continue; }
        if (msg.stop_reason === 'refusal') throw Object.assign(new Error('refused'), { friendly: 'The narrator would rather not go there. Try a different action.' });
        const said = msg.content.filter(b => b.type === 'text').map(b => b.text).join('').trim();
        if (said) story = story ? `${story}\n\n${said}` : said;
        if (msg.stop_reason !== 'tool_use') { if (!story) throw new Error(`Empty reply (${msg.stop_reason})`); return story; }
        messages.push({ role: 'assistant', content: msg.content });
        const results = [];
        for (const b of msg.content) {
          if (b.type !== 'tool_use') continue;
          try { results.push({ type: 'tool_result', tool_use_id: b.id, content: await (byName[b.name]?.execute(b.input) ?? Promise.reject(new Error('Unknown tool'))) }); } catch (err) { results.push({ type: 'tool_result', tool_use_id: b.id, is_error: true, content: err.message }); }
        }
        messages.push({ role: 'user', content: results });
      }
      if (story) return story;
      throw new Error('Too many steps');
    } catch (err) { throw friendly(err); }
  }

  async function write(idea, level, id) {
    try {
      const msg = await client.beta.messages.stream({
        model: MODEL, max_tokens: 32000, ...FALLBACK, thinking: { type: 'adaptive' },
        output_config: { effort: 'medium', format: { type: 'json_schema', schema: ADVENTURE_SCHEMA } },
        messages: [{ role: 'user', content: writerPrompt(idea, level) }],
      }, { timeout: 300_000 }).finalMessage();
      if (msg.stop_reason !== 'end_turn') throw Object.assign(new Error(msg.stop_reason), { friendly: 'That idea did not turn into a story. Try wording it differently.' });
      return cleanAdventure(JSON.parse(msg.content.filter(b => b.type === 'text').map(b => b.text).join('')), id, level);
    } catch (err) { throw friendly(err); }
  }
  return { narrate, write, model: MODEL };
}
