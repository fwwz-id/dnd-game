import { useState } from 'preact/hooks';
import * as api from './api';
import { ThemeArt } from './art';
import { lang, t } from './text';
import { Button, HeroPicker, go, picked, toast, useLoad } from './ui';

export function Choose({ session }: { session: api.Session }) {
  const data = useLoad(() => Promise.all([api.heroes(), api.adventures()])), [mine, addMine] = useState<api.Tale[]>([]), [idea, setIdea] = useState(''), [tale, setTale] = useState(picked.tale);
  if (!data) return null;
  const [heroes, written] = data, tales = [...written, ...mine], chosen = tales.find(a => a.id === tale)?.id ?? tales[0].id;
  if (!heroes.length) { go('create'); return null; }
  const pick = (id: string) => setTale(picked.tale = id);
  const start = async () => go('play-' + (await api.start({ heroId: picked.hero!, adventureId: chosen, lang })).code);
  const write = async () => {
    if (idea.trim().length < 4) throw new Error('Give the narrator an idea to work with.');
    const a = await api.write(idea.trim(), heroes.find(h => h.id === picked.hero)?.level || 1);
    addMine(m => [...m, a]); pick(a.id); setIdea(''); toast(t`“${a.title}” is ready.`);
  };
  return <>
    <section><div class="wrap"><div class="row"><h2>{t`Choose a story`}</h2><button class="link" onClick={() => go('home')}>{t`Back`}</button></div>
      <div class="tales">{tales.map(a => <button key={a.id} class="tale" aria-pressed={a.id === chosen} onClick={() => pick(a.id)}><ThemeArt theme={a.theme} /><div><h3>{t(a.title)}</h3><p>{t(a.tagline)}</p><small>{a.custom && t`Written for you.`} {t`Best at level ${a.level}.`} {t(a.length)}.</small></div></button>)}</div></div></section>
    {session.narrator === 'ai' && <section><div class="wrap"><div class="writer"><h3>{t`Or have a new one written`}</h3><label><span>{t`Your idea`}</span><textarea rows={2} maxLength={500} placeholder={t`A haunted night market where the stalls sell memories`} value={idea} onInput={e => setIdea(e.currentTarget.value)} /></label><div class="row"><Button class="btn" busy={t`Writing your adventure…`} act={write}>{t`Write this adventure`}</Button><span class="note">{t`It gets its own map, people and secrets.`}</span></div></div></div></section>}
    <section class="dark"><div class="wrap"><h2>{t`Choose your hero`}</h2><br /><HeroPicker heroes={heroes} /><br /><Button class="btn gold" busy={t`Setting the table…`} act={start}>{t`Begin the adventure`}</Button></div></section>
  </>;
}
