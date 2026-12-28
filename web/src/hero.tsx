import { useState } from 'preact/hooks';
import * as api from './api';
import { Portrait } from './art';
import { Choices } from './choices';
import { ABILITIES, ABILITY_KEYS, BACKGROUNDS, CLASSES, MAX_LEVEL, SKILLS, SKILL_KEYS, SPECIES, SPELLS, XP_FOR, signed } from './rules';
import { t } from './text';
import { Button, Feature, Glossary, confirm, go, picked, purse, spellText, toHit, useLoad, who } from './ui';

export function HeroSheet({ id }: { id: string }) {
  const [saved, save] = useState(0), heroes = useLoad(api.heroes, `${id} ${saved}`); if (!heroes) return null;
  const h = heroes.find(x => x.id === id); if (!h) { go('home'); return null; }
  const s = h.sheet, background = BACKGROUNDS[h.background], magic = [...s.cantrips, ...s.spells].map(i => SPELLS[i]);
  const retire = async () => { if (await confirm(t`Retire ${h.name}?`, t`This removes the hero from your roster for good. Adventures already under way keep going.`, t`Retire hero`)) { await api.dropHero(id); go('home'); } };
  return <div class="wrap"><div class="row between"><button class="link" onClick={() => go('home')}>{t`Back to roster`}</button><Button class="link" act={retire}>{t`Retire hero`}</Button></div>
    <div class="sheet"><div class="sticky"><Portrait hero={h} size={260} /><p>{h.level < MAX_LEVEL ? t`${h.xp} of ${XP_FOR[h.level + 1]} XP to level ${h.level + 1}` : t`${h.xp} XP, top level`}</p><p>{purse(h)} {h.victories > 0 && t`Adventures won: ${h.victories}.`}</p></div>
      <div><h1>{h.name}</h1><p class="note">{t`Level ${h.level} ${who(h)}`}, {t(background.name)}</p>{h.bio && <p>{h.bio}</p>}
        <div class="facts"><div><b>{s.hpMax}</b>{t`Hit points`}</div><div><b>{s.ac}</b>{t`Armor class`}</div><div><b>{signed(s.init)}</b>{t`Initiative`}</div>{CLASSES[h.cls].cast && <div><b>{s.spellDC}</b>{t`Spell DC`}</div>}</div><Glossary />
        <div class="scores">{ABILITY_KEYS.map(k => <div key={k} class="score">{t(ABILITIES[k])}<b>{signed(s.mods[k])}</b><small>{t`${s.scores[k]}, save ${signed(s.saves[k])}`}</small></div>)}</div>
        <h3>{t`Attacks`}</h3><ul class="list">{s.attacks.map(a => <li key={a.id}>{t(a.name)}: {toHit(a)} {t(a.type)}</li>)}</ul>
        <h3>{t`Skills`}</h3><ul class="cols">{SKILL_KEYS.map(k => <li key={k} class={s.trained.includes(k) ? 'on' : ''}><span>{t(SKILLS[k][0])}</span><span>{signed(s.skills[k])}</span></li>)}</ul>
        {magic.length > 0 && <><h3>{t`Magic`}</h3><ul class="list">{magic.map(m => <li key={m.name}><b>{m.name}</b>{m.level > 0 && ` (${t`level ${m.level}`})`}: {spellText(m)}</li>)}</ul></>}
        <Choices list={h.choices} choose={async (k, picks) => { await api.choose(id, k, picks); save(saved + 1); }} />
        <h3>{t`Traits and features`}</h3><ul class="list">{SPECIES[h.species].traits.map(x => <li key={x}>{t(x)}</li>)}{[...s.features, background.feat].map(f => <Feature key={f} name={f} />)}</ul>
        <h3>{t`Pack`}</h3><p>{[...s.kit.filter(k => k.id !== 'unarmed').map(k => k.name), ...h.items].map(x => t(x)).join(', ')}</p><br /><button class="btn" onClick={() => { picked.hero = id; go('choose'); }}>{t`Start an adventure with ${h.name}`}</button></div></div></div>;
}
