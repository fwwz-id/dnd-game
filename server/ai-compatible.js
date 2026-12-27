// The narrator on any service that speaks the OpenAI chat format, such as
// SumoPod, OpenRouter or a model on your own machine. Same two functions as ai.js.
import { ADVENTURE_SCHEMA, writerPrompt, cleanAdventure } from '../public/adventures.js';

const MAX_STEPS = 10, wait = ms => new Promise(r => setTimeout(r, ms));
const oops = (message, friendly) => Object.assign(new Error(message), { friendly });
/** Some models leave their private thinking or raw tool syntax in the answer. */
const clean = t => t.replace(/<think>[\s\S]*?(<\/think>|$)/g, '').replace(/<\|?tool_call[\s\S]*$/, '').trimStart();

export function makeCompatibleAI({ url, key, model, extra = {} }) {
  const usage = { calls: 0, input: 0, cached: 0, output: 0 };

  /** One streamed request. Resolves with the text and tool calls the model produced. */
  async function ask(body, onText = () => {}) {
    let r;
    for (let tries = 0; ; tries++) {
      try {
        r = await fetch(`${url.replace(/\/+$/, '')}/chat/completions`, { method: 'POST', signal: AbortSignal.timeout(180_000), headers: { 'Content-Type': 'application/json', ...(key ? { Authorization: `Bearer ${key}` } : {}) }, body: JSON.stringify({ model, stream: true, stream_options: { include_usage: true }, ...extra, ...body }) });
      } catch (err) { if (tries < 2) { await wait(1000 * (tries + 1)); continue; } throw oops(err.message, 'The narrator cannot be reached right now. Try again shortly.'); }
      if (r.ok) break;
      const text = (await r.text()).slice(0, 300);
      if ((r.status === 429 || r.status >= 500) && tries < 2) { await wait(1500 * (tries + 1)); continue; }
      throw oops(`${r.status} ${text}`, r.status === 401 || r.status === 403 ? 'The narrator cannot sign in. Check the narrator key on the server.' : r.status === 402 || /balance|credit|budget|quota/i.test(text) ? 'The narrator’s account may be out of credit. Whoever runs this server can top it up.' : r.status === 429 ? 'The narrator is catching their breath. Try again in a minute.' : `The narrator had a problem (${r.status}). Nothing you did is lost.`);
    }
    let text = '', thinking = '', finish = null, spent = null, buffer = ''; const calls = [], decoder = new TextDecoder();
    const line = l => {
      if (!l.startsWith('data:')) return;
      const data = l.slice(5).trim(); if (!data || data === '[DONE]') return;
      const j = JSON.parse(data); if (j.error) throw oops(j.error.message || 'stream error');
      if (j.usage) spent = j.usage;
      const c = j.choices?.[0]; if (!c) return;
      const d = c.delta || {}; if (c.finish_reason) finish = c.finish_reason;
      if (d.reasoning_content) thinking += d.reasoning_content;
      if (d.content) { text += d.content; onText(clean(text)); }
      for (const t of d.tool_calls || []) { const k = calls[t.index ?? 0] ??= { id: '', type: 'function', function: { name: '', arguments: '' } }; if (t.id) k.id = t.id; if (t.function?.name) k.function.name = t.function.name; if (t.function?.arguments) k.function.arguments += t.function.arguments; }
    };
    try { for await (const chunk of r.body) { buffer += decoder.decode(chunk, { stream: true }); const lines = buffer.split('\n'); buffer = lines.pop(); lines.forEach(l => line(l.trim())); } line(buffer.trim()); } catch (err) { throw err.friendly !== undefined ? err : oops(err.message, 'The narrator was cut off. Nothing you did is lost.'); }
    usage.calls++; usage.input += spent?.prompt_tokens || 0; usage.cached += spent?.prompt_tokens_details?.cached_tokens || 0; usage.output += spent?.completion_tokens || 0;
    return { text: clean(text).trim(), thinking, finish, calls: calls.filter(Boolean).map((c, i) => ({ ...c, id: c.id || `call_${i}` })) };
  }

  async function narrate({ system, prompt, tools, onText }) {
    const byName = Object.fromEntries(tools.map(t => [t.name, t])), messages = [{ role: 'system', content: system }, { role: 'user', content: prompt }];
    const spec = tools.map(t => ({ type: 'function', function: { name: t.name, description: t.description, parameters: t.inputSchema } }));
    let story = '', empty = 0;
    const join = t => (story && t ? `${story}\n\n${t}` : story || t);
    for (let step = 0; step < MAX_STEPS; step++) {
      const m = await ask({ messages, tools: spec, max_tokens: 8000 }, t => onText(join(t)));
      if (m.finish === 'content_filter') throw oops('filtered', 'The narrator would rather not go there. Try a different action.');
      if (!m.calls.length) {
        if (!m.text) { if (empty++) throw oops(`Empty reply (${m.finish})`); messages.push({ role: 'user', content: 'Please narrate now, ending with the OPTIONS line.' }); continue; }
        // Smaller models often narrate before a tool call and then again after it. A full reply replaces the early draft.
        return m.text.length > 200 ? m.text : join(m.text);
      }
      story = join(m.text);
      messages.push({ role: 'assistant', content: m.text || null, tool_calls: m.calls, ...(m.thinking ? { reasoning_content: m.thinking } : {}) });
      for (const c of m.calls) {
        let content;
        try {
          let input; try { input = JSON.parse(c.function.arguments || '{}'); } catch { throw new Error('The arguments were not valid JSON. Call the tool again.'); }
          if (!Object.hasOwn(byName, c.function.name)) throw new Error('Unknown tool.');
          content = await byName[c.function.name].execute(input);
        } catch (err) { content = 'Error: ' + err.message; }
        messages.push({ role: 'tool', tool_call_id: c.id, content });
      }
    }
    if (story) return story;
    throw oops('Too many steps');
  }

  async function write(idea, level, id) {
    const messages = [{ role: 'user', content: `${writerPrompt(idea, level)}\n\nReply with only one JSON object that matches this JSON schema:\n${JSON.stringify(ADVENTURE_SCHEMA)}` }];
    // Light thinking is enough for this and takes seconds instead of a minute. Services that don't know the setting get a plain request.
    let light = { reasoning_effort: 'low' };
    for (let tries = 0; ; tries++) {
      const request = () => ask({ messages, response_format: { type: 'json_object' }, max_tokens: 24000, ...light });
      const m = await request().catch(err => { if (!light.reasoning_effort || !/^400/.test(err.message)) throw err; light = {}; return request(); });
      try { return cleanAdventure(JSON.parse(m.text.slice(m.text.indexOf('{'), m.text.lastIndexOf('}') + 1)), id, level); } catch (err) { if (tries) throw oops(err.message, 'That idea did not turn into a story. Try again or word it differently.'); }
    }
  }
  return { narrate, write, model, usage };
}
