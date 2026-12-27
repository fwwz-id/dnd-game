// Rules data and character maths. Numbers follow the D&D System Reference
// Document 5.2.1 (CC-BY-4.0, see README). Runs in the browser and in Node.

export const ABILITIES = { str: 'Strength', dex: 'Dexterity', con: 'Constitution', int: 'Intelligence', wis: 'Wisdom', cha: 'Charisma' };
export const ABILITY_KEYS = Object.keys(ABILITIES);
export const STANDARD_ARRAY = [15, 14, 13, 12, 10, 8];
export const POINT_COST = { 8: 0, 9: 1, 10: 2, 11: 3, 12: 4, 13: 5, 14: 7, 15: 9 };
export const POINT_BUDGET = 27;
export const MAX_LEVEL = 5;
export const XP_FOR = [0, 0, 300, 900, 2700, 6500]; // index = level

export const SKILLS = {
  acrobatics: ['Acrobatics', 'dex'], animal: ['Animal Handling', 'wis'], arcana: ['Arcana', 'int'],
  athletics: ['Athletics', 'str'], deception: ['Deception', 'cha'], history: ['History', 'int'],
  insight: ['Insight', 'wis'], intimidation: ['Intimidation', 'cha'], investigation: ['Investigation', 'int'],
  medicine: ['Medicine', 'wis'], nature: ['Nature', 'int'], perception: ['Perception', 'wis'],
  performance: ['Performance', 'cha'], persuasion: ['Persuasion', 'cha'], religion: ['Religion', 'int'],
  sleight: ['Sleight of Hand', 'dex'], stealth: ['Stealth', 'dex'], survival: ['Survival', 'wis'],
};
export const SKILL_KEYS = Object.keys(SKILLS);

export const SPECIES = {
  dragonborn: {
    name: 'Dragonborn', blurb: 'Proud descendants of dragons, with scales and a breath weapon.',
    traits: ['Breath weapon: 1d10 damage to a group, a few times a day', 'Resistance to your ancestry’s damage type', 'Darkvision'],
    lineageLabel: 'Draconic ancestry',
    lineages: {
      red: { name: 'Red (fire)', resist: ['fire'], breath: 'fire' }, blue: { name: 'Blue (lightning)', resist: ['lightning'], breath: 'lightning' },
      white: { name: 'White (cold)', resist: ['cold'], breath: 'cold' }, green: { name: 'Green (poison)', resist: ['poison'], breath: 'poison' },
      black: { name: 'Black (acid)', resist: ['acid'], breath: 'acid' },
    },
  },
  dwarf: { name: 'Dwarf', blurb: 'Hardy folk of stone and forge who are very difficult to kill.', traits: ['+1 hit point per level', 'Resistance to poison', 'Darkvision, and a feel for stonework'], resist: ['poison'], hpPerLevel: 1 },
  elf: {
    name: 'Elf', blurb: 'Long-lived, graceful and touched by old magic.', traits: ['Keen Senses: one extra skill', 'Hard to charm', 'Darkvision'],
    extraSkills: 1, extraSkillFrom: ['insight', 'perception', 'survival'], lineageLabel: 'Elven lineage',
    lineages: {
      high: { name: 'High elf', cantrips: ['prestidigitation'] }, wood: { name: 'Wood elf', cantrips: ['druidcraft'] },
      drow: { name: 'Drow', cantrips: ['light'], note: 'Superior darkvision' },
    },
  },
  gnome: {
    name: 'Gnome', blurb: 'Small, curious and stubbornly clever.', traits: ['Advantage on Intelligence, Wisdom and Charisma saves', 'Darkvision'],
    mentalSaves: true, lineageLabel: 'Gnomish lineage',
    lineages: { forest: { name: 'Forest gnome', cantrips: ['minor-illusion'], note: 'Speaks with small animals' }, rock: { name: 'Rock gnome', cantrips: ['prestidigitation'], note: 'Builds tiny clockwork devices' } },
  },
  goliath: {
    name: 'Goliath', blurb: 'Towering mountain folk with giant blood.', traits: ['A gift from your giant ancestor, a few times a day', 'Powerful build'],
    lineageLabel: 'Giant ancestry',
    lineages: {
      fire: { name: 'Fire giant', giant: 'fire', note: 'Your hits can burn for +1d10 fire' }, frost: { name: 'Frost giant', giant: 'frost', note: 'Your hits can chill for +1d6 cold' },
      hill: { name: 'Hill giant', giant: 'hill', note: 'Your hits can knock a foe prone' }, stone: { name: 'Stone giant', giant: 'stone', note: 'Shrug off 1d12 + Constitution damage' },
    },
  },
  halfling: { name: 'Halfling', blurb: 'Cheerful, brave and suspiciously lucky.', traits: ['Lucky: reroll any natural 1', 'Advantage against being frightened'], lucky: true, brave: true },
  human: {
    name: 'Human', blurb: 'Adaptable and ambitious. Good at anything.', traits: ['One extra skill', 'Starts each day with Heroic Inspiration', 'An extra talent of your choice'],
    extraSkills: 1, inspiration: true, lineageLabel: 'Talent',
    lineages: { alert: { name: 'Alert', feat: 'alert', note: 'Add your proficiency bonus to initiative' }, savage: { name: 'Savage Attacker', feat: 'savage', note: 'Roll weapon damage twice each turn and keep the best' }, skilled: { name: 'Skilled', feat: 'skilled', extraSkills: 3, note: 'Three more skills' } },
  },
  orc: { name: 'Orc', blurb: 'Relentless, fierce and loyal to a fault.', traits: ['Relentless Endurance: drop to 1 HP instead of 0, once a day', 'Adrenaline Rush: a burst of temporary hit points', 'Darkvision'], relentless: true, rush: true },
  tiefling: {
    name: 'Tiefling', blurb: 'Horned folk with a trace of the lower planes in their blood.', traits: ['Resistance and a cantrip from your legacy', 'Darkvision'],
    lineageLabel: 'Fiendish legacy',
    lineages: { infernal: { name: 'Infernal (fire)', resist: ['fire'], cantrips: ['fire-bolt'] }, abyssal: { name: 'Abyssal (poison)', resist: ['poison'], cantrips: ['poison-spray'] }, chthonic: { name: 'Chthonic (necrotic)', resist: ['necrotic'], cantrips: ['chill-touch'] } },
  },
};

export const BACKGROUNDS = {
  acolyte: { name: 'Acolyte', blurb: 'You served in a temple.', abilities: ['int', 'wis', 'cha'], skills: ['insight', 'religion'], cantrips: ['sacred-flame', 'guidance'], free: { 'cure-wounds': 1 }, castWith: 'wis', feat: 'Magic Initiate (Cleric)', gold: 8 },
  criminal: { name: 'Criminal', blurb: 'You know locks, alleys and people who owe favours.', abilities: ['dex', 'con', 'int'], skills: ['sleight', 'stealth'], alert: true, feat: 'Alert', gold: 16 },
  sage: { name: 'Sage', blurb: 'You grew up among books and older questions.', abilities: ['con', 'int', 'wis'], skills: ['arcana', 'history'], cantrips: ['fire-bolt', 'light'], free: { 'magic-missile': 1 }, castWith: 'int', feat: 'Magic Initiate (Wizard)', gold: 8 },
  soldier: { name: 'Soldier', blurb: 'You marched, fought and kept your friends alive.', abilities: ['str', 'dex', 'con'], skills: ['athletics', 'intimidation'], savage: true, feat: 'Savage Attacker', gold: 14 },
};

export const WEAPONS = {
  greataxe: { name: 'Greataxe', dmg: '1d12', type: 'slashing', two: true }, handaxe: { name: 'Handaxe', dmg: '1d6', type: 'slashing', mastery: 'vex' },
  greatsword: { name: 'Greatsword', dmg: '2d6', type: 'slashing', two: true, mastery: 'graze' }, longsword: { name: 'Longsword', dmg: '1d8', type: 'slashing', mastery: 'sap' },
  javelin: { name: 'Javelin', dmg: '1d6', type: 'piercing', thrown: true }, flail: { name: 'Flail', dmg: '1d8', type: 'bludgeoning', mastery: 'sap' },
  dagger: { name: 'Dagger', dmg: '1d4', type: 'piercing', finesse: true }, mace: { name: 'Mace', dmg: '1d6', type: 'bludgeoning', mastery: 'sap' },
  sickle: { name: 'Sickle', dmg: '1d4', type: 'slashing' }, quarterstaff: { name: 'Quarterstaff', dmg: '1d6', type: 'bludgeoning', mastery: 'topple' },
  spear: { name: 'Spear', dmg: '1d6', type: 'piercing', mastery: 'sap' }, scimitar: { name: 'Scimitar', dmg: '1d6', type: 'slashing', finesse: true },
  shortsword: { name: 'Shortsword', dmg: '1d6', type: 'piercing', finesse: true, mastery: 'vex' }, shortbow: { name: 'Shortbow', dmg: '1d6', type: 'piercing', ranged: true, two: true, mastery: 'vex' },
  longbow: { name: 'Longbow', dmg: '1d8', type: 'piercing', ranged: true, two: true }, unarmed: { name: 'Unarmed strike', dmg: '1d1', type: 'bludgeoning', unarmed: true },
};
export const ARMOR = {
  none: { name: 'No armor', base: 10 }, leather: { name: 'Leather armor', base: 11 }, studded: { name: 'Studded leather', base: 12 },
  chainshirt: { name: 'Chain shirt', base: 13, maxDex: 2 }, chainmail: { name: 'Chain mail', base: 16, maxDex: 0, heavy: true },
};

const FULL = [[], [2], [3], [4, 2], [4, 3], [4, 3, 2]];
const HALF = [[], [2], [2], [3], [3], [4, 2]];
const PACT = [[], [1], [2], [0, 2], [0, 2], [0, 0, 2]];

export const CLASSES = {
  barbarian: { name: 'Barbarian', blurb: 'Rage, muscle and a very large axe.', hd: 12, prime: ['str', 'con', 'dex', 'wis', 'cha', 'int'], saves: ['str', 'con'], pick: 2, skills: ['animal', 'athletics', 'intimidation', 'nature', 'perception', 'survival'], weapons: ['greataxe', 'handaxe'], armor: 'none', gold: 15, mastery: true, features: { 1: ['Rage', 'Unarmored Defense', 'Weapon Mastery'], 2: ['Reckless Attack'], 5: ['Extra Attack'] } },
  bard: { name: 'Bard', blurb: 'Music, wit and magic that lifts the whole party.', hd: 8, prime: ['cha', 'dex', 'con', 'wis', 'int', 'str'], saves: ['dex', 'cha'], pick: 3, skills: SKILL_KEYS, weapons: ['dagger'], armor: 'leather', items: ['Lute'], gold: 19, cast: 'cha', slots: FULL, cantrips: 2, spells: 4, features: { 1: ['Bardic Inspiration', 'Spellcasting'], 2: ['Jack of All Trades'] } },
  cleric: { name: 'Cleric', blurb: 'A holy healer in solid armor.', hd: 8, prime: ['wis', 'con', 'str', 'cha', 'dex', 'int'], saves: ['wis', 'cha'], pick: 2, skills: ['history', 'insight', 'medicine', 'persuasion', 'religion'], weapons: ['mace'], armor: 'chainshirt', shield: true, items: ['Holy symbol'], gold: 7, cast: 'wis', slots: FULL, cantrips: 3, spells: 4, features: { 1: ['Spellcasting'], 2: ['Channel Divinity: Divine Spark'] } },
  druid: { name: 'Druid', blurb: 'The wild answers when you call.', hd: 8, prime: ['wis', 'con', 'dex', 'int', 'cha', 'str'], saves: ['int', 'wis'], pick: 2, skills: ['animal', 'arcana', 'insight', 'medicine', 'nature', 'perception', 'religion', 'survival'], weapons: ['sickle', 'quarterstaff'], armor: 'leather', shield: true, items: ['Herbalism kit'], gold: 9, cast: 'wis', slots: FULL, cantrips: 2, spells: 4, features: { 1: ['Spellcasting', 'Druidic'] } },
  fighter: { name: 'Fighter', blurb: 'Master of weapons, and hard to put down.', hd: 10, prime: ['str', 'con', 'dex', 'wis', 'cha', 'int'], saves: ['str', 'con'], pick: 2, skills: ['acrobatics', 'animal', 'athletics', 'history', 'insight', 'intimidation', 'persuasion', 'perception', 'survival'], weapons: ['greatsword', 'flail', 'javelin'], armor: 'chainmail', gold: 4, mastery: true, defense: true, features: { 1: ['Fighting Style: Defense', 'Second Wind', 'Weapon Mastery'], 2: ['Action Surge'], 5: ['Extra Attack'] } },
  monk: { name: 'Monk', blurb: 'Fists faster than most people’s swords.', hd: 8, prime: ['dex', 'wis', 'con', 'str', 'int', 'cha'], saves: ['str', 'dex'], pick: 2, skills: ['acrobatics', 'athletics', 'history', 'insight', 'religion', 'stealth'], weapons: ['unarmed', 'spear', 'dagger'], armor: 'none', gold: 11, features: { 1: ['Martial Arts', 'Unarmored Defense'], 2: ['Flurry of Blows'], 5: ['Extra Attack'] } },
  paladin: { name: 'Paladin', blurb: 'A sworn knight whose oath can heal or smite.', hd: 10, prime: ['str', 'cha', 'con', 'wis', 'dex', 'int'], saves: ['wis', 'cha'], pick: 2, skills: ['athletics', 'insight', 'intimidation', 'medicine', 'persuasion', 'religion'], weapons: ['longsword', 'javelin'], armor: 'chainmail', shield: true, items: ['Holy symbol'], gold: 9, cast: 'cha', slots: HALF, cantrips: 0, spells: 2, mastery: true, features: { 1: ['Lay on Hands', 'Spellcasting', 'Weapon Mastery'], 2: ['Divine Smite'], 5: ['Extra Attack'] } },
  ranger: { name: 'Ranger', blurb: 'Tracker, archer and friend of wild places.', hd: 10, prime: ['dex', 'wis', 'con', 'str', 'int', 'cha'], saves: ['str', 'dex'], pick: 3, skills: ['animal', 'athletics', 'insight', 'investigation', 'nature', 'perception', 'stealth', 'survival'], weapons: ['longbow', 'shortsword', 'scimitar'], armor: 'studded', gold: 7, cast: 'wis', slots: HALF, cantrips: 0, spells: 2, free: { 'hunters-mark': 2 }, mastery: true, features: { 1: ['Favored Enemy: Hunter’s Mark', 'Spellcasting', 'Weapon Mastery'], 5: ['Extra Attack'] } },
  rogue: { name: 'Rogue', blurb: 'Quick, quiet and devastating from the shadows.', hd: 8, prime: ['dex', 'con', 'cha', 'wis', 'int', 'str'], saves: ['dex', 'int'], pick: 4, skills: ['acrobatics', 'athletics', 'deception', 'insight', 'intimidation', 'investigation', 'perception', 'persuasion', 'sleight', 'stealth'], weapons: ['shortsword', 'shortbow', 'dagger'], armor: 'leather', items: ['Thieves’ tools'], gold: 8, mastery: true, expertise: 2, features: { 1: ['Sneak Attack', 'Expertise', 'Weapon Mastery'], 2: ['Cunning Action: Hide'] } },
  sorcerer: { name: 'Sorcerer', blurb: 'Raw magic in the blood, barely contained.', hd: 6, prime: ['cha', 'con', 'dex', 'wis', 'int', 'str'], saves: ['con', 'cha'], pick: 2, skills: ['arcana', 'deception', 'insight', 'intimidation', 'persuasion', 'religion'], weapons: ['spear', 'dagger'], armor: 'none', items: ['Crystal focus'], gold: 28, cast: 'cha', slots: FULL, cantrips: 4, spells: 2, features: { 1: ['Innate Sorcery', 'Spellcasting'] } },
  warlock: { name: 'Warlock', blurb: 'Power borrowed from something that remembers.', hd: 8, prime: ['cha', 'con', 'dex', 'wis', 'int', 'str'], saves: ['wis', 'cha'], pick: 2, skills: ['arcana', 'deception', 'history', 'intimidation', 'investigation', 'nature', 'religion'], weapons: ['sickle', 'dagger'], armor: 'leather', items: ['Book of occult lore'], gold: 15, cast: 'cha', slots: PACT, pact: true, cantrips: 2, spells: 2, features: { 1: ['Pact Magic (slots return on a short rest)'] } },
  wizard: { name: 'Wizard', blurb: 'Studied, prepared and fond of explosions.', hd: 6, prime: ['int', 'con', 'dex', 'wis', 'cha', 'str'], saves: ['int', 'wis'], pick: 2, skills: ['arcana', 'history', 'insight', 'investigation', 'medicine', 'nature', 'religion'], weapons: ['dagger', 'quarterstaff'], armor: 'none', items: ['Spellbook'], gold: 5, cast: 'int', slots: FULL, cantrips: 3, spells: 4, features: { 1: ['Spellcasting', 'Arcane Recovery'] } },
};

// kind: attack | save | missile | heal | ward | control | mark | story. up = extra dice per higher slot.
const S = (level, name, classes, kind, more, text) => ({ level, name, classes: classes.split(' '), kind, text, ...more });
export const SPELLS = {
  'acid-splash': S(0, 'Acid Splash', 'sorcerer wizard', 'save', { save: 'dex', dmg: '1d6', type: 'acid', targets: 2 }, 'A bubble of acid bursts over up to two foes.'),
  'chill-touch': S(0, 'Chill Touch', 'sorcerer warlock wizard', 'attack', { dmg: '1d10', type: 'necrotic' }, 'The cold of the grave at your fingertips.'),
  'druidcraft': S(0, 'Druidcraft', 'druid', 'story', {}, 'Small wonders of nature.'),
  'eldritch-blast': S(0, 'Eldritch Blast', 'warlock', 'attack', { dmg: '1d10', type: 'force', beams: true }, 'A crackling beam of force. A second beam at level 5.'),
  'fire-bolt': S(0, 'Fire Bolt', 'sorcerer wizard', 'attack', { dmg: '1d10', type: 'fire' }, 'Hurl a mote of fire.'),
  'guidance': S(0, 'Guidance', 'cleric druid', 'story', {}, 'Lend a friend a little divine help.'),
  'light': S(0, 'Light', 'bard cleric sorcerer wizard', 'story', {}, 'An object glows like a torch.'),
  'mage-hand': S(0, 'Mage Hand', 'bard sorcerer warlock wizard', 'story', {}, 'A spectral hand moves small things.'),
  'minor-illusion': S(0, 'Minor Illusion', 'bard sorcerer warlock wizard', 'story', {}, 'A sound or an image that is not there.'),
  'poison-spray': S(0, 'Poison Spray', 'druid sorcerer warlock wizard', 'attack', { dmg: '1d12', type: 'poison' }, 'A puff of toxic mist.'),
  'prestidigitation': S(0, 'Prestidigitation', 'bard sorcerer warlock wizard', 'story', {}, 'Small magical tricks.'),
  'ray-of-frost': S(0, 'Ray of Frost', 'sorcerer wizard', 'attack', { dmg: '1d8', type: 'cold' }, 'A beam of blue-white cold.'),
  'sacred-flame': S(0, 'Sacred Flame', 'cleric', 'save', { save: 'dex', dmg: '1d8', type: 'radiant' }, 'Radiant fire falls on a foe.'),
  'shocking-grasp': S(0, 'Shocking Grasp', 'sorcerer wizard', 'attack', { dmg: '1d8', type: 'lightning' }, 'Lightning leaps from your hand.'),
  'starry-wisp': S(0, 'Starry Wisp', 'bard druid', 'attack', { dmg: '1d8', type: 'radiant' }, 'Launch a mote of starlight.'),
  'thaumaturgy': S(0, 'Thaumaturgy', 'cleric', 'story', {}, 'A minor wonder: booming voice, trembling ground.'),
  'vicious-mockery': S(0, 'Vicious Mockery', 'bard', 'save', { save: 'wis', dmg: '1d6', type: 'psychic', rider: 'sapped' }, 'An insult so good it hurts, and throws off their next attack.'),
  'bless': S(1, 'Bless', 'cleric paladin', 'ward', { effect: 'bless', party: true, conc: true }, 'The party adds 1d4 to attacks and saves.'),
  'burning-hands': S(1, 'Burning Hands', 'sorcerer wizard', 'save', { save: 'dex', dmg: '3d6', type: 'fire', half: true, targets: 3, up: '1d6' }, 'A sheet of flame hits up to three foes.'),
  'charm-person': S(1, 'Charm Person', 'bard druid sorcerer warlock wizard', 'story', {}, 'Someone sees you as a friend for an hour.'),
  'chromatic-orb': S(1, 'Chromatic Orb', 'sorcerer wizard', 'attack', { dmg: '3d8', type: 'fire', up: '1d8' }, 'A sphere of elemental energy.'),
  'command': S(1, 'Command', 'bard cleric paladin', 'control', { save: 'wis', effect: 'stunned', once: true, max: 1 }, 'One word. A foe loses its next turn.'),
  'cure-wounds': S(1, 'Cure Wounds', 'bard cleric druid paladin ranger', 'heal', { dmg: '2d8', up: '2d8' }, 'Restore 2d8 + your modifier hit points.'),
  'detect-magic': S(1, 'Detect Magic', 'bard cleric druid paladin ranger sorcerer warlock wizard', 'story', {}, 'Sense magic nearby.'),
  'disguise-self': S(1, 'Disguise Self', 'bard sorcerer wizard', 'story', {}, 'Look like someone else for an hour.'),
  'dissonant-whispers': S(1, 'Dissonant Whispers', 'bard', 'save', { save: 'wis', dmg: '3d6', type: 'psychic', half: true, up: '1d6' }, 'A melody only one foe can hear, and it is awful.'),
  'entangle': S(1, 'Entangle', 'druid ranger', 'control', { save: 'str', effect: 'restrained', max: 3, conc: true }, 'Vines hold up to three foes.'),
  'faerie-fire': S(1, 'Faerie Fire', 'bard druid', 'control', { save: 'dex', effect: 'outlined', max: 3, conc: true, lasts: true }, 'Outlined foes are easier to hit.'),
  'guiding-bolt': S(1, 'Guiding Bolt', 'cleric', 'attack', { dmg: '4d6', type: 'radiant', up: '1d6', rider: 'exposed' }, 'A flash of light. The next attack on that foe has advantage.'),
  'healing-word': S(1, 'Healing Word', 'bard cleric druid', 'heal', { dmg: '2d4', up: '2d4', bonus: true }, 'A quick word restores 2d4 + your modifier.'),
  'heroism': S(1, 'Heroism', 'bard paladin', 'ward', { effect: 'heroism', conc: true }, 'A friend gains temporary hit points every turn.'),
  'hex': S(1, 'Hex', 'warlock', 'mark', { bonus: true, type: 'necrotic', conc: true }, 'Curse a foe. Your hits deal +1d6.'),
  'hunters-mark': S(1, 'Hunter’s Mark', 'ranger', 'mark', { bonus: true, type: 'force', conc: true }, 'Mark your quarry. Your hits deal +1d6.'),
  'inflict-wounds': S(1, 'Inflict Wounds', 'cleric', 'save', { save: 'con', dmg: '2d10', type: 'necrotic', half: true, up: '1d10' }, 'Your touch withers.'),
  'mage-armor': S(1, 'Mage Armor', 'sorcerer wizard', 'ward', { effect: 'magearmor', self: true }, 'Your AC becomes 13 + Dexterity until a long rest.'),
  'magic-missile': S(1, 'Magic Missile', 'sorcerer wizard', 'missile', { type: 'force' }, 'Three darts that never miss.'),
  'ray-of-sickness': S(1, 'Ray of Sickness', 'sorcerer wizard', 'attack', { dmg: '2d8', type: 'poison', up: '1d8', rider: 'poisoned' }, 'A sickly green ray that poisons.'),
  'shield-of-faith': S(1, 'Shield of Faith', 'cleric paladin', 'ward', { effect: 'faith', bonus: true, conc: true }, '+2 AC for a friend.'),
  'sleep': S(1, 'Sleep', 'bard sorcerer wizard', 'control', { save: 'wis', effect: 'asleep', max: 2, conc: true }, 'Up to two foes nod off.'),
  'speak-with-animals': S(1, 'Speak with Animals', 'bard druid ranger warlock', 'story', {}, 'Talk to beasts for ten minutes.'),
  'thunderwave': S(1, 'Thunderwave', 'bard druid sorcerer wizard', 'save', { save: 'con', dmg: '2d8', type: 'thunder', half: true, targets: 3, up: '1d8' }, 'A boom that hits up to three foes.'),
  'acid-arrow': S(2, 'Acid Arrow', 'wizard', 'attack', { dmg: '4d4', type: 'acid', up: '1d4' }, 'A shimmering green arrow.'),
  'aid': S(2, 'Aid', 'bard cleric druid paladin ranger', 'ward', { effect: 'aid', party: true }, 'The party gains 5 hit points.'),
  'hold-person': S(2, 'Hold Person', 'bard cleric druid sorcerer warlock wizard', 'control', { save: 'wis', effect: 'paralyzed', max: 1, conc: true, humanoid: true }, 'Freeze one humanoid in place.'),
  'invisibility': S(2, 'Invisibility', 'bard sorcerer warlock wizard', 'story', {}, 'Vanish until you attack.'),
  'mind-spike': S(2, 'Mind Spike', 'sorcerer warlock wizard', 'save', { save: 'wis', dmg: '3d8', type: 'psychic', half: true, up: '1d8' }, 'Drive a spike into a mind.'),
  'misty-step': S(2, 'Misty Step', 'sorcerer warlock wizard', 'story', {}, 'Teleport 30 feet in a puff of mist.'),
  'moonbeam': S(2, 'Moonbeam', 'druid', 'save', { save: 'con', dmg: '2d10', type: 'radiant', half: true, targets: 2, up: '1d10' }, 'Pale light burns up to two foes.'),
  'shatter': S(2, 'Shatter', 'bard sorcerer wizard', 'save', { save: 'con', dmg: '3d8', type: 'thunder', half: true, targets: 3, up: '1d8' }, 'A ringing blast hits up to three foes.'),
  'spiritual-weapon': S(2, 'Spiritual Weapon', 'cleric', 'attack', { dmg: '1d8', type: 'force', addMod: true, bonus: true, up: '1d8' }, 'A floating weapon strikes.'),
  'fireball': S(3, 'Fireball', 'sorcerer wizard', 'save', { save: 'dex', dmg: '8d6', type: 'fire', half: true, targets: 6, up: '1d6' }, 'You know what it does.'),
  'mass-healing-word': S(3, 'Mass Healing Word', 'bard cleric', 'heal', { dmg: '2d4', up: '1d4', bonus: true, party: true }, 'Heal the whole party.'),
  'vampiric-touch': S(3, 'Vampiric Touch', 'sorcerer warlock wizard', 'attack', { dmg: '3d6', type: 'necrotic', up: '1d6', drain: true }, 'Steal life from a foe.'),
};
export const spellsFor = (cls, level) => Object.keys(SPELLS).filter(id => SPELLS[id].level === level && SPELLS[id].classes.includes(cls));

const M = (name, kind, ac, hp, abilities, xp, attacks, more = {}) => ({ name, kind, ac, hp, abilities, xp, attacks, count: 1, ...more });
const A = (name, hit, dmg, type, more) => ({ name, hit, dmg, type, ...more });
// abilities: str dex con int wis cha
export const MONSTERS = {
  'giant-rat': M('Giant Rat', 'beast', 13, 7, [7, 16, 11, 2, 10, 4], 25, [A('Bite', 5, '1d4+3', 'piercing')]),
  'wolf': M('Wolf', 'beast', 12, 11, [14, 15, 12, 3, 12, 6], 50, [A('Bite', 4, '1d6+2', 'piercing')]),
  'dire-wolf': M('Dire Wolf', 'beast', 14, 22, [17, 15, 15, 3, 12, 7], 200, [A('Bite', 5, '1d10+3', 'piercing')]),
  'giant-spider': M('Giant Spider', 'spider', 14, 26, [14, 16, 12, 2, 11, 4], 200, [A('Bite', 5, '1d8+3', 'piercing', { plus: '2d6', plusType: 'poison' })]),
  'giant-crab': M('Giant Crab', 'beast', 15, 13, [13, 13, 11, 1, 9, 3], 25, [A('Claw', 3, '1d6+1', 'bludgeoning')]),
  'owlbear': M('Owlbear', 'beast', 13, 59, [20, 12, 17, 3, 12, 7], 700, [A('Rend', 7, '2d8+5', 'slashing')], { count: 2 }),
  'goblin-minion': M('Goblin Minion', 'goblin', 12, 7, [8, 15, 10, 10, 8, 8], 25, [A('Dagger', 4, '1d4+2', 'piercing')]),
  'goblin-warrior': M('Goblin Warrior', 'goblin', 15, 10, [8, 15, 10, 10, 8, 8], 50, [A('Scimitar', 4, '1d6+2', 'slashing')]),
  'goblin-boss': M('Goblin Boss', 'goblin', 17, 21, [10, 15, 10, 10, 8, 10], 200, [A('Scimitar', 4, '1d6+2', 'slashing')], { count: 2 }),
  'kobold-warrior': M('Kobold Warrior', 'goblin', 14, 7, [7, 15, 9, 8, 7, 8], 25, [A('Dagger', 4, '1d4+2', 'piercing')]),
  'bugbear-warrior': M('Bugbear Warrior', 'goblin', 14, 33, [15, 14, 13, 8, 11, 9], 200, [A('Light hammer', 4, '3d4+2', 'bludgeoning')]),
  'bandit': M('Bandit', 'person', 12, 11, [11, 12, 12, 10, 10, 10], 25, [A('Scimitar', 3, '1d6+1', 'slashing')], { humanoid: true }),
  'bandit-captain': M('Bandit Captain', 'person', 15, 52, [15, 16, 14, 14, 11, 14], 450, [A('Scimitar', 5, '1d6+3', 'slashing')], { count: 2, humanoid: true }),
  'cultist': M('Cultist', 'person', 12, 9, [11, 12, 10, 10, 11, 10], 25, [A('Ritual sickle', 3, '1d4+1', 'slashing', { plus: '1d1', plusType: 'necrotic' })], { humanoid: true }),
  'cultist-fanatic': M('Cultist Fanatic', 'person', 13, 44, [11, 14, 12, 10, 14, 13], 450, [A('Pact blade', 4, '1d8+2', 'slashing', { plus: '2d6', plusType: 'necrotic' })], { humanoid: true }),
  'skeleton': M('Skeleton', 'undead', 14, 13, [10, 16, 15, 6, 8, 5], 50, [A('Shortsword', 5, '1d6+3', 'piercing')], { immune: ['poison'], weak: ['bludgeoning'] }),
  'zombie': M('Zombie', 'undead', 8, 15, [13, 6, 16, 3, 6, 5], 50, [A('Slam', 3, '1d8+1', 'bludgeoning')], { immune: ['poison'], fortitude: true }),
  'ghoul': M('Ghoul', 'undead', 12, 22, [13, 15, 10, 7, 10, 6], 200, [A('Bite', 4, '1d6+2', 'piercing', { plus: '1d6', plusType: 'necrotic' })], { count: 2, immune: ['poison'] }),
  'specter': M('Specter', 'undead', 12, 22, [1, 14, 11, 10, 10, 11], 200, [A('Life drain', 4, '2d6', 'necrotic')], { immune: ['poison', 'necrotic'], resist: ['acid', 'bludgeoning', 'cold', 'fire', 'lightning', 'piercing', 'slashing', 'thunder'] }),
  'wight': M('Wight', 'undead', 14, 82, [15, 14, 16, 10, 13, 15], 700, [A('Necrotic sword', 4, '1d8+2', 'slashing', { plus: '1d8', plusType: 'necrotic' })], { count: 2, immune: ['poison'], resist: ['necrotic'] }),
  'animated-armor': M('Animated Armor', 'armor', 18, 33, [14, 11, 13, 1, 3, 1], 200, [A('Slam', 4, '1d6+2', 'bludgeoning')], { count: 2, immune: ['poison', 'psychic'] }),
  'mimic': M('Mimic', 'ooze', 12, 58, [17, 12, 15, 5, 13, 8], 450, [A('Bite', 5, '1d8+3', 'piercing', { plus: '1d8', plusType: 'acid' })], { immune: ['acid'] }),
  'ogre': M('Ogre', 'goblin', 11, 68, [19, 8, 16, 5, 7, 7], 450, [A('Greatclub', 6, '2d8+4', 'bludgeoning')]),
  'harpy': M('Harpy', 'beast', 11, 38, [12, 13, 12, 7, 10, 13], 200, [A('Claw', 3, '2d4+1', 'slashing')]),
  'sahuagin-warrior': M('Sahuagin Warrior', 'sea', 12, 22, [13, 11, 12, 12, 13, 9], 100, [A('Claw', 3, '1d6+1', 'slashing')], { count: 2 }),
  'merrow': M('Merrow', 'sea', 13, 45, [18, 15, 15, 8, 10, 9], 450, [A('Claw', 6, '2d4+4', 'slashing')], { count: 2 }),
  'white-dragon-wyrmling': M('White Dragon Wyrmling', 'dragon', 16, 32, [14, 10, 14, 5, 10, 11], 450, [A('Rend', 4, '1d8+2', 'slashing', { plus: '1d4', plusType: 'cold' })], { count: 2, immune: ['cold'], breath: { name: 'Cold Breath', dc: 12, save: 'con', dmg: '5d8', type: 'cold' } }),
  'red-dragon-wyrmling': M('Red Dragon Wyrmling', 'dragon', 17, 75, [19, 10, 17, 12, 11, 15], 1100, [A('Rend', 6, '1d10+4', 'slashing', { plus: '1d6', plusType: 'fire' })], { count: 2, immune: ['fire'], breath: { name: 'Fire Breath', dc: 13, save: 'dex', dmg: '7d6', type: 'fire' } }),
};

export const mod = score => Math.floor((score - 10) / 2);
export const signed = n => (n >= 0 ? '+' : '−') + Math.abs(n);
const lineage = h => SPECIES[h.species].lineages?.[h.lineage] || {};
const sum = (a, b) => a + b;

/** How many skills this combination may pick on top of the background's two. */
export function skillPicks({ species, lineage: l, cls }) {
  const s = SPECIES[species], c = CLASSES[cls];
  return { cls: c?.pick || 0, extra: (s?.extraSkills || 0) + (s?.lineages?.[l]?.extraSkills || 0), extraFrom: s?.extraSkillFrom || SKILL_KEYS };
}

/** Turn untrusted player choices into a new level-1 hero, or throw a readable error. */
export function buildHero(c) {
  const fail = m => { throw Object.assign(new Error(m), { status: 400 }); };
  const has = (o, k) => typeof k === 'string' && Object.hasOwn(o, k);
  const name = String(c.name || '').trim().slice(0, 30);
  if (!name) fail('Give your hero a name.');
  if (!has(SPECIES, c.species)) fail('Choose a species.');
  if (!has(CLASSES, c.cls)) fail('Choose a class.');
  if (!has(BACKGROUNDS, c.background)) fail('Choose a background.');
  const sp = SPECIES[c.species], cl = CLASSES[c.cls], bg = BACKGROUNDS[c.background];
  if (sp.lineages && !has(sp.lineages, c.lineage)) fail(`Choose your ${sp.lineageLabel.toLowerCase()}.`);
  const base = {}, bonus = {};
  for (const k of ABILITY_KEYS) { base[k] = Math.trunc(Number(c.base?.[k])); bonus[k] = Math.trunc(Number(c.bonus?.[k] || 0)); }
  const vals = Object.values(base);
  const standard = [...vals].sort((a, b) => b - a).join() === STANDARD_ARRAY.join();
  const bought = vals.every(v => v in POINT_COST) && vals.map(v => POINT_COST[v]).reduce(sum) <= POINT_BUDGET;
  if (!standard && !bought) fail('Those ability scores go over the point budget.');
  const spread = bg.abilities.map(k => bonus[k]).sort((a, b) => b - a).join();
  if (!['2,1,0', '1,1,1'].includes(spread) || ABILITY_KEYS.some(k => !bg.abilities.includes(k) && bonus[k])) fail('Place your background bonus: +2 and +1, or +1 three times.');
  const picks = skillPicks(c), chosen = [...new Set(Array.isArray(c.skills) ? c.skills : [])];
  if (chosen.some(s => !has(SKILLS, s) || bg.skills.includes(s))) fail('Check your skill choices.');
  if (chosen.length !== picks.cls + picks.extra) fail(`Choose ${picks.cls + picks.extra} skills.`);
  // Class picks must come from the class list; the rest from the species' list.
  const notClass = chosen.filter(s => !cl.skills.includes(s)), notExtra = chosen.filter(s => !picks.extraFrom.includes(s));
  if (notClass.length > picks.extra || notExtra.length > picks.cls || notClass.some(s => notExtra.includes(s))) fail('Some of those skills are not on your class list.');
  const list = (v, n, level, label) => {
    const l = [...new Set(Array.isArray(v) ? v : [])], ok = spellsFor(c.cls, level);
    if (l.length !== n || l.some(s => !ok.includes(s))) fail(`Choose ${n} ${label}.`);
    return l;
  };
  return {
    name, species: c.species, lineage: sp.lineages ? c.lineage : null, cls: c.cls, background: c.background, base, bonus,
    skills: chosen, cantrips: list(c.cantrips, cl.cantrips || 0, 0, 'cantrips'), spells: list(c.spells, cl.spells || 0, 1, 'level 1 spells'),
    look: Math.abs(Math.trunc(Number(c.look) || 0)) % 6, bio: String(c.bio || '').trim().slice(0, 600),
    level: 1, xp: 0, asi: {}, gold: bg.gold + cl.gold, potions: 2, items: [...(cl.items || [])], victories: 0,
  };
}

/** Magic that comes with the lineage or background, so nobody spends a choice on it. */
export const granted = ({ species, lineage: l, background }) => [...(SPECIES[species].lineages?.[l]?.cantrips || []), ...(BACKGROUNDS[background].cantrips || []), ...Object.keys(BACKGROUNDS[background].free || {})];

/** Sensible defaults for a class, used by the "Pick for me" buttons. */
export function suggest({ species, lineage: l, cls, background }) {
  const c = CLASSES[cls], bg = BACKGROUNDS[background], base = {}, bonus = {};
  c.prime.forEach((k, i) => { base[k] = STANDARD_ARRAY[i]; });
  const order = [...bg.abilities].sort((a, b) => c.prime.indexOf(a) - c.prime.indexOf(b));
  ABILITY_KEYS.forEach(k => { bonus[k] = 0; }); bonus[order[0]] = 2; bonus[order[1]] = 1;
  const picks = skillPicks({ species, lineage: l, cls }), skills = [];
  const score = s => c.prime.indexOf(SKILLS[s][1]) - (['perception', 'stealth', 'persuasion', 'athletics', 'investigation'].includes(s) ? 1.5 : 0);
  const take = (from, n) => [...from].sort((a, b) => score(a) - score(b)).filter(s => !bg.skills.includes(s) && !skills.includes(s)).slice(0, n).forEach(s => skills.push(s));
  take(c.skills, picks.cls); take(picks.extraFrom, picks.extra);
  const useful = id => ({ attack: 0, save: 1, heal: 0, missile: 0, mark: 0, control: 1, ward: 2, story: 3 })[SPELLS[id].kind];
  const known = granted({ species, lineage: l, background });
  const best = (level, n) => spellsFor(cls, level).sort((a, b) => known.includes(a) - known.includes(b) || useful(a) - useful(b)).slice(0, n || 0);
  return { base, bonus, skills, cantrips: best(0, c.cantrips), spells: best(1, c.spells) };
}

/** Everything derived from a hero: scores, AC, HP, attacks, slots. */
export function sheet(h, effects = []) {
  const c = CLASSES[h.cls], sp = SPECIES[h.species], ln = lineage(h), bg = BACKGROUNDS[h.background];
  const prof = 2 + Math.floor((h.level - 1) / 4), scores = {}, mods = {};
  for (const k of ABILITY_KEYS) { scores[k] = Math.min(20, h.base[k] + h.bonus[k] + (h.asi?.[k] || 0)); mods[k] = mod(scores[k]); }
  const trained = new Set([...bg.skills, ...h.skills]);
  const expert = c.expertise ? [...trained].sort((a, b) => c.prime.indexOf(SKILLS[a][1]) - c.prime.indexOf(SKILLS[b][1])).slice(0, c.expertise) : [];
  const jack = h.cls === 'bard' && h.level >= 2 ? Math.floor(prof / 2) : 0;
  const skills = {}, saves = {};
  for (const s of SKILL_KEYS) skills[s] = mods[SKILLS[s][1]] + (expert.includes(s) ? prof * 2 : trained.has(s) ? prof : jack);
  for (const k of ABILITY_KEYS) saves[k] = mods[k] + (c.saves.includes(k) ? prof : 0);
  const hpMax = c.hd + mods.con + (h.level - 1) * Math.max(1, c.hd / 2 + 1 + mods.con) + (sp.hpPerLevel || 0) * h.level;
  const armor = ARMOR[c.armor];
  let ac = armor.base + Math.min(mods.dex, armor.maxDex ?? 99);
  if (h.cls === 'barbarian') ac = 10 + mods.dex + mods.con;
  if (h.cls === 'monk') ac = 10 + mods.dex + mods.wis;
  if (c.armor === 'none' && effects.includes('magearmor')) ac = Math.max(ac, 13 + mods.dex);
  // A two-handed weapon and a shield do not mix; shield classes here only carry one-handers.
  if (c.shield) ac += 2;
  if (c.defense) ac += 1;
  if (effects.includes('faith')) ac += 2;
  const monkDie = h.level >= 5 ? '1d8' : '1d6';
  const attacks = c.weapons.map(id => {
    const w = WEAPONS[id], monk = h.cls === 'monk';
    const ability = w.ranged ? 'dex' : (w.finesse || monk) && mods.dex > mods.str ? 'dex' : 'str';
    return { id, name: w.name, hit: mods[ability] + prof, dmg: monk ? monkDie : w.dmg, bonus: mods[ability], ability, type: w.type, ranged: !!w.ranged, finesse: !!w.finesse, two: !!w.two, mastery: c.mastery ? w.mastery : null };
  });
  const castAbility = c.cast || bg.castWith || (ln.cantrips ? ['int', 'wis', 'cha'].reduce((a, b) => (mods[b] > mods[a] ? b : a)) : null);
  const cantrips = [...new Set([...h.cantrips, ...(ln.cantrips || []), ...(bg.cantrips || [])])];
  const free = { ...(bg.free || {}), ...(c.free || {}) };
  return {
    prof, scores, mods, skills, saves, trained: [...trained], expert, hpMax, ac, attacks, cantrips,
    spells: [...new Set([...h.spells, ...Object.keys(free)])], free, slots: c.slots ? [...c.slots[h.level]] : [],
    castAbility, spellHit: castAbility ? mods[castAbility] + prof : 0, spellDC: castAbility ? 8 + mods[castAbility] + prof : 0, spellMod: castAbility ? mods[castAbility] : 0,
    init: mods.dex + (bg.alert || ln.feat === 'alert' ? prof : 0), savage: !!(bg.savage || ln.feat === 'savage'),
    resist: [...(sp.resist || []), ...(ln.resist || [])], breath: ln.breath, giant: ln.giant,
    features: Object.entries(c.features).filter(([l]) => l <= h.level).flatMap(([, f]) => f), attacksPerTurn: h.level >= 5 && Object.values(c.features).flat().includes('Extra Attack') ? 2 : 1,
    armorName: c.armor === 'none' ? 'Unarmored' : armor.name + (c.shield ? ' and shield' : ''),
  };
}

/** Add XP. Applies level-ups in place and returns a list of what changed. */
export function gainXp(h, xp) {
  const news = [], c = CLASSES[h.cls];
  h.xp += Math.max(0, Math.trunc(xp) || 0);
  while (h.level < MAX_LEVEL && h.xp >= XP_FOR[h.level + 1]) {
    h.level++;
    const got = [...(c.features[h.level] || [])];
    if (h.level === 4) {
      const s = sheet(h), k = c.prime.find(p => s.scores[p] <= 18) || c.prime[1];
      h.asi = { ...h.asi, [k]: (h.asi?.[k] || 0) + 2 }; got.push(`+2 ${ABILITIES[k]}`);
    }
    if (c.slots) {
      const top = c.slots[h.level].length;
      for (let l = top; l >= 1; l--) {
        const next = spellsFor(h.cls, l).find(id => !h.spells.includes(id) && SPELLS[id].kind !== 'story') || spellsFor(h.cls, l).find(id => !h.spells.includes(id));
        if (next) { h.spells.push(next); got.push(`new spell: ${SPELLS[next].name}`); break; }
      }
    }
    news.push({ level: h.level, got });
  }
  return news;
}
export const describe = h => `${lineage(h).name && ['elf', 'gnome'].includes(h.species) ? lineage(h).name : SPECIES[h.species].name} ${CLASSES[h.cls].name.toLowerCase()}`;
