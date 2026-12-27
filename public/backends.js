// Talks to the Go server.
export async function connect() {
  const call = async (method, path, body) => {
    let r; try { r = await fetch('/api/' + path, { method, headers: body ? { 'Content-Type': 'application/json' } : {}, body: body && JSON.stringify(body) }); } catch { throw new Error('Cannot reach the server. Check your connection.'); }
    const data = await r.json().catch(() => ({}));
    if (!r.ok) throw Object.assign(new Error(data.error || 'Something went wrong.'), { status: r.status });
    return data;
  };
  const get = p => call('GET', p), post = (p, b = {}) => call('POST', p, b), enc = encodeURIComponent;
  return {
    multiplayer: true,
    me: () => get('me'), signup: b => post('signup', b), login: b => post('login', b), logout: () => post('logout'),
    heroes: () => get('heroes'), addHero: h => post('heroes', h), preview: h => post('preview', h), dropHero: id => call('DELETE', 'heroes/' + enc(id)),
    adventures: () => get('adventures'), write: (idea, level) => post('adventures', { idea, level }),
    games: () => get('games'), start: b => post('games', b), join: (code, heroId) => post(`games/${enc(code)}/join`, { heroId }),
    act: (code, a) => post(`games/${enc(code)}/act`, a), skip: code => post(`games/${enc(code)}/skip`), leave: code => post(`games/${enc(code)}/leave`),
    watch(code, on) {
      const es = new EventSource(`/api/games/${enc(code)}/stream`);
      es.addEventListener('game', e => on.game(JSON.parse(e.data))); es.addEventListener('speak', e => on.speak(JSON.parse(e.data).text));
      es.onerror = () => on.lost?.(es.readyState === 2); es.onopen = () => on.back?.();
      return () => es.close();
    },
  };
}
