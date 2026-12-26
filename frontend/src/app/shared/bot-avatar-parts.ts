import type { Avatar } from '@backend/features/bots';

/** The parts a bot's face is made of, each with its choices. */
export const BOT_SHAPES = [
  'round',
  'square',
  'drop',
  'hexagon',
  'capsule',
  'cat',
  'egg',
  'bunny',
] as const;
export type BotShape = (typeof BOT_SHAPES)[number];
export const BOT_EYES = [
  'dots',
  'ovals',
  'visor',
  'cyclops',
  'sleepy',
  'uneven',
  'bars',
  'specks',
] as const;
export type BotEyes = (typeof BOT_EYES)[number];
export const BOT_MOUTHS = ['smile', 'flat', 'open', 'grin', 'fang', 'none'] as const;
export const BOT_ACCESSORIES = [
  'none',
  'antenna',
  'horns',
  'leaf',
  'headphones',
  'beanie',
  'cap',
  'top-hat',
  'cowboy',
  'detective',
  'wizard',
  'crown',
] as const;
/** What a bot wears on its eyes, whatever they are. */
export const BOT_EYEWEAR = ['none', 'round', 'square', 'sunglasses', 'monocle'] as const;
export type BotEyewearPart = (typeof BOT_EYEWEAR)[number];
/** What a bot holds; the magnifying glass goes up to its eye. */
export const BOT_HELD = ['none', 'magnifier', 'mug', 'wrench'] as const;
export type BotHeldPart = (typeof BOT_HELD)[number];
/** Soft colors, on which dark eyes read well and cheeks show. */
export const BOT_COLORS = [
  '#ff9b85',
  '#ffbf69',
  '#ffd966',
  '#b5e48c',
  '#7dd3c0',
  '#7cc6fe',
  '#a5b4fc',
  '#c9a7f5',
  '#f9a8d4',
  '#cbd5e1',
  '#6f7077',
  '#e8b04f',
  '#e65fae',
] as const;

/**
 * How many choices a name draws from. Later ones are left to the user and the
 * dice: drawing from them would change the face of the bots already made.
 */
const GENERATED_SHAPES = 5;
const GENERATED_EYES = 6;
const GENERATED_COLORS = 10;

const CREATURES: readonly string[] = ['cat', 'egg', 'bunny'];
const PLAIN_EYES: readonly string[] = ['bars', 'specks'];

/** Whether a shape is a soft, matte creature, without the feet and shine of the jellies. */
export function isCreature(shape: string): boolean {
  return CREATURES.includes(shape);
}

/** Whether eyes are mere marks, without white, lids, brows or cheeks. */
export function arePlain(eyes: string): boolean {
  return PLAIN_EYES.includes(eyes);
}

/** How much lower than on a round body a shape has its face and what its head wears. */
export function placementOf(shape: string): { face: number; head: number } {
  switch (shape) {
    case 'cat':
      return { face: -7, head: -5 };
    case 'egg':
      return { face: 0, head: -4 };
    case 'bunny':
      return { face: 5, head: 8 };
    default:
      return { face: 0, head: 0 };
  }
}

/** How a bot moves while it works, the first being how it did before the choice. */
export const BOT_MOTIONS = [
  { value: 'look', label: 'Looks around' },
  { value: 'type', label: 'Types on a laptop' },
  { value: 'think', label: 'Thinks' },
  { value: 'gear', label: 'Turns a gear' },
  { value: 'hop', label: 'Hops' },
  { value: 'dance', label: 'Dances' },
  { value: 'none', label: 'Stays still' },
] as const;
export type BotMotion = (typeof BOT_MOTIONS)[number]['value'];

const MOTION_VALUES: readonly BotMotion[] = BOT_MOTIONS.map((motion) => motion.value);
/** The motions a face drawn by chance takes: a still one is a choice. */
const LIVELY_MOTIONS = MOTION_VALUES.filter((motion) => motion !== 'none');

/** The character of a bot, which its whole face shows whatever its parts. */
export const BOT_TEMPERAMENTS = [
  { value: 'cheerful', label: 'Cheerful' },
  { value: 'curious', label: 'Curious' },
  { value: 'grumpy', label: 'Grumpy' },
  { value: 'smug', label: 'Smug' },
  { value: 'shy', label: 'Shy' },
  { value: 'dreamy', label: 'Dreamy' },
  { value: 'deadpan', label: 'Deadpan' },
  { value: 'zany', label: 'Zany' },
] as const;
export type BotTemperament = (typeof BOT_TEMPERAMENTS)[number]['value'];

const TEMPERAMENT_VALUES: readonly BotTemperament[] = BOT_TEMPERAMENTS.map(
  (temperament) => temperament.value,
);

/** A face with every part chosen. */
export type BotFace = Required<Avatar> & {
  eyes: BotEyes;
  eyewear: BotEyewearPart;
  held: BotHeldPart;
  motion: BotMotion;
  temperament: BotTemperament;
};

/** What a bot is doing, which its face shows. */
export type BotMood = 'idle' | 'working' | 'waiting' | 'sleeping' | 'error';

/** The parts a face is made of, in the order the editor shows them. */
export const BOT_PARTS = [
  { key: 'shape', label: 'Shape', choices: BOT_SHAPES },
  { key: 'eyes', label: 'Eyes', choices: BOT_EYES },
  { key: 'mouth', label: 'Mouth', choices: BOT_MOUTHS },
  { key: 'accessory', label: 'On the head', choices: BOT_ACCESSORIES },
  { key: 'eyewear', label: 'Eyewear', choices: BOT_EYEWEAR },
  { key: 'held', label: 'In hand', choices: BOT_HELD },
] as const;

function hashOf(text: string): number {
  let hash = 2166136261;
  for (const character of text) {
    hash = Math.imul(hash ^ character.codePointAt(0)!, 16777619) >>> 0;
  }
  return hash;
}

function pick<T>(choices: readonly T[], hash: number, salt: number): T {
  return choices[(Math.imul(hash ^ salt, 2654435761) >>> 0) % choices.length];
}

/** The face a name gives, the same on every launch. */
export function generatedFace(name: string): BotFace {
  const hash = hashOf(name.trim().toLowerCase() || 'bot');
  return {
    shape: pick(BOT_SHAPES.slice(0, GENERATED_SHAPES), hash, 1),
    eyes: pick(BOT_EYES.slice(0, GENERATED_EYES), hash, 2),
    mouth: pick(BOT_MOUTHS, hash, 3),
    accessory: pick(BOT_ACCESSORIES, hash, 4),
    eyewear: 'none',
    held: 'none',
    color: pick(BOT_COLORS.slice(0, GENERATED_COLORS), hash, 5),
    motion: MOTION_VALUES[0],
    temperament: pick(TEMPERAMENT_VALUES, hash, 6),
  };
}

/** A face drawn by chance, for the dice of the editor. */
export function randomFace(random: () => number = Math.random): BotFace {
  const draw = <T>(choices: readonly T[]): T => choices[Math.floor(random() * choices.length)];
  // Worn by every other bot, so that they still stand out on it.
  const sometimes = <T>(choices: readonly T[]): T => (random() < 0.5 ? choices[0] : draw(choices));
  return {
    shape: draw(BOT_SHAPES),
    eyes: draw(BOT_EYES),
    mouth: draw(BOT_MOUTHS),
    accessory: draw(BOT_ACCESSORIES),
    eyewear: sometimes(BOT_EYEWEAR),
    held: sometimes(BOT_HELD),
    color: draw(BOT_COLORS),
    motion: draw(LIVELY_MOTIONS),
    temperament: draw(TEMPERAMENT_VALUES),
  };
}

/** The face of a bot: its saved parts, the unknown or missing ones from its name. */
export function faceOf(avatar: Partial<Avatar> | undefined, name: string): BotFace {
  const generated = generatedFace(name);
  // Glasses were a kind of eyes before any eyes could wear them.
  const glassesAsEyes = avatar?.eyes === 'glasses';
  const worn = glassesAsEyes ? 'round' : generated.eyewear;
  const known = <T extends string>(
    value: string | undefined,
    choices: readonly T[],
    fallback: T,
  ) => (choices.includes(value as T) ? (value as T) : fallback);
  return {
    shape: known(avatar?.shape, BOT_SHAPES, generated.shape as BotShape),
    eyes: glassesAsEyes ? 'dots' : known(avatar?.eyes, BOT_EYES, generated.eyes),
    mouth: known(avatar?.mouth, BOT_MOUTHS, generated.mouth as (typeof BOT_MOUTHS)[number]),
    accessory: known(
      avatar?.accessory,
      BOT_ACCESSORIES,
      generated.accessory as (typeof BOT_ACCESSORIES)[number],
    ),
    eyewear: known(avatar?.eyewear, BOT_EYEWEAR, worn),
    held: known(avatar?.held, BOT_HELD, generated.held),
    color: /^#[0-9a-f]{6}$/i.test(avatar?.color ?? '') ? avatar!.color! : generated.color,
    motion: known(avatar?.motion, MOTION_VALUES, generated.motion),
    temperament: known(avatar?.temperament, TEMPERAMENT_VALUES, generated.temperament),
  };
}

/** Dark eyes on a light body, white ones on a dark body. */
export function inkFor(color: string): string {
  const match = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(color);
  if (!match) {
    return DARK_INK;
  }
  const [red, green, blue] = match.slice(1).map((channel) => parseInt(channel, 16) / 255);
  const luminance = 0.299 * red + 0.587 * green + 0.114 * blue;
  return luminance > LIGHT_BODY_LUMINANCE ? DARK_INK : '#ffffff';
}

const DARK_INK = '#2b2d42';
/** Perceived luminance above which a body takes dark eyes. */
const LIGHT_BODY_LUMINANCE = 0.4;
