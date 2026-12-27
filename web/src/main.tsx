import { render } from 'preact';
import { useEffect, useLayoutEffect, useReducer, useState } from 'preact/hooks';
import * as api from './api';
import { Choose } from './choose';
import { Create } from './create';
import { HeroSheet } from './hero';
import { Door, Home, Join } from './home';
import { Play } from './play';
import { setStyle } from './art';
import './style.css';
import { t } from './text';
import { go, keep, speakIn } from './ui';

function App({ first }: { first: api.Session }) {
  const [session, set] = useState(first), [, redraw] = useReducer<number, Event>(n => n + 1, 0);
  const user = session.user, [page, arg] = location.hash.slice(1).split(/-(.*)/s);
  useEffect(() => {
    const out = () => { set(s => ({ ...s, user: null })); go('home'); };
    addEventListener('hashchange', redraw); addEventListener('signed-out', out);
    return () => { removeEventListener('hashchange', redraw); removeEventListener('signed-out', out); };
  }, []);
  useLayoutEffect(() => scrollTo(0, 0), [page, arg]);
  if (!user) return <Door session={session} onEnter={u => set({ ...session, user: u })} />;
  switch (page) {
    case 'create': return <Create />;
    case 'choose': return <Choose session={session} />;
    case 'join': return <Join />;
    case 'hero': return <HeroSheet key={arg} id={arg} />;
    case 'play': return <Play key={arg} code={arg} user={user} />;
    default: return <Home session={session} />;
  }
}

speakIn(keep.get('lang')); setStyle(keep.get('look'));
const root = document.getElementById('app')!;
api.me().then(session => { root.textContent = ''; render(<App first={session} />, root); }, (err: Error) => { root.firstElementChild!.textContent = t(err.message); });
