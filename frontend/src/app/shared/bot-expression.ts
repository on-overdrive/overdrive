import { arePlain, type BotEyes, type BotMood, type BotTemperament } from './bot-avatar-parts';

/** An eye of a bot, as an ellipse of its face. */
export interface BotEye {
  x: number;
  y: number;
  radiusX: number;
  radiusY: number;
}

/**
 * How one eye looks. Edges go from -1, the top of the eye, to 1, its bottom.
 * A positive slant lowers the side of the nose, as in anger, and a negative
 * one raises it, as in worry.
 */
export interface EyeExpression {
  /** Where the upper lid stops; undefined leaves the eye wide open. */
  upperLid?: number;
  /** Where the lower lid stops, raised by a smile. */
  lowerLid?: number;
  /** How far the brow is lifted; undefined draws none. */
  brow?: number;
  slant: number;
  gazeX: number;
  gazeY: number;
  /** The size of the pupil, 1 being the usual one. */
  pupil: number;
}

/** What a temperament does to a face, whatever its parts. */
export interface BotExpression {
  left: EyeExpression;
  right: EyeExpression;
  /** The tilt of the head, in degrees. */
  tilt: number;
  /** The opacity of the cheeks. */
  blush: number;
  /** How the chosen mouth is drawn, as an SVG transform around its center. */
  mouth: string;
  tongue: boolean;
}

const NEUTRAL: EyeExpression = { slant: 0, gazeX: 0, gazeY: 0, pupil: 1 };
const MOUTH_AS_CHOSEN = '';
/** Upside down: a smile turns into a frown. */
const MOUTH_FROWNING = 'translate(0 97) scale(1 -1)';
/** Pulled to one side. */
const MOUTH_SMIRKING = 'translate(5 4) rotate(-12 32 48)';
const MOUTH_SMALL = 'translate(11.2 17.5) scale(0.65)';

function both(expression: Partial<EyeExpression>): { left: EyeExpression; right: EyeExpression } {
  const eye = { ...NEUTRAL, ...expression };
  return { left: eye, right: eye };
}

const EXPRESSIONS: Record<BotTemperament, BotExpression> = {
  cheerful: {
    ...both({ lowerLid: 0.4, brow: 2, slant: -0.15, gazeY: -1.2, pupil: 1.2 }),
    tilt: 0,
    blush: 0.4,
    mouth: MOUTH_AS_CHOSEN,
    tongue: false,
  },
  curious: {
    left: { ...NEUTRAL, brow: 0, gazeX: 2, gazeY: -2, pupil: 1.1 },
    right: { ...NEUTRAL, brow: 4, slant: -0.25, gazeX: 2, gazeY: -2, pupil: 1.1 },
    tilt: 9,
    blush: 0.2,
    mouth: MOUTH_AS_CHOSEN,
    tongue: false,
  },
  grumpy: {
    ...both({ upperLid: -0.2, brow: -3, slant: 0.45, gazeY: 1, pupil: 0.9 }),
    tilt: 0,
    blush: 0,
    mouth: MOUTH_FROWNING,
    tongue: false,
  },
  smug: {
    left: { ...NEUTRAL, upperLid: -0.05, gazeX: 2.5, gazeY: 1 },
    right: { ...NEUTRAL, upperLid: -0.25, brow: 3, slant: -0.2, gazeX: 2.5, gazeY: 1 },
    tilt: -5,
    blush: 0,
    mouth: MOUTH_SMIRKING,
    tongue: false,
  },
  shy: {
    ...both({ brow: 1, slant: -0.45, gazeX: -2, gazeY: 2, pupil: 1.3 }),
    tilt: -7,
    blush: 0.6,
    mouth: MOUTH_SMALL,
    tongue: false,
  },
  dreamy: {
    ...both({ upperLid: -0.5, brow: 3, slant: -0.35, gazeX: 1, gazeY: -1, pupil: 1.35 }),
    tilt: 7,
    blush: 0.3,
    mouth: MOUTH_AS_CHOSEN,
    tongue: false,
  },
  deadpan: {
    ...both({ upperLid: -0.1, gazeY: 1.2, pupil: 0.85 }),
    tilt: 0,
    blush: 0,
    mouth: MOUTH_AS_CHOSEN,
    tongue: false,
  },
  zany: {
    left: { ...NEUTRAL, brow: 4, slant: -0.3, gazeX: 2, gazeY: -1.5, pupil: 0.6 },
    right: { ...NEUTRAL, brow: 0, slant: 0.3, gazeX: -1.5, gazeY: 2, pupil: 1.2 },
    tilt: -10,
    blush: 0.35,
    mouth: MOUTH_AS_CHOSEN,
    tongue: true,
  },
};

/** How far the lids open and the brows rise when a bot waits for an answer. */
const WAITING_LID = 0.45;
const WAITING_BROW = 2.5;

/** The face a temperament makes in a mood. */
export function expressionOf(temperament: BotTemperament, mood: BotMood): BotExpression {
  const expression = EXPRESSIONS[temperament];
  if (mood !== 'waiting') {
    return expression;
  }
  // It looks at the user, in its own way: a grumpy bot still frowns.
  const asking = (eye: EyeExpression): EyeExpression => ({
    ...eye,
    upperLid: eye.upperLid === undefined ? undefined : eye.upperLid - WAITING_LID,
    lowerLid: undefined,
    brow: (eye.brow ?? 0) + WAITING_BROW,
    gazeX: 0,
    gazeY: 0,
  });
  return { ...expression, left: asking(expression.left), right: asking(expression.right) };
}

const EYES: Record<BotEyes, readonly BotEye[]> = {
  dots: pair(7, 7),
  ovals: pair(6, 8.5),
  visor: pair(3.8, 4.8),
  cyclops: [{ x: 32, y: 34, radiusX: 10.5, radiusY: 10.5 }],
  sleepy: pair(7, 7),
  bars: pair(2.1, 6),
  specks: pair(1.7, 1.7),
  uneven: [
    { x: 22, y: 34, radiusX: 8.5, radiusY: 8.5 },
    { x: 42, y: 36, radiusX: 5.5, radiusY: 5.5 },
  ],
};

function pair(radiusX: number, radiusY: number): BotEye[] {
  return [
    { x: 23, y: 35, radiusX, radiusY },
    { x: 41, y: 35, radiusX, radiusY },
  ];
}

/** How much larger an eye looks behind a magnifying glass. */
const MAGNIFICATION = 1.35;

/** How far plain eyes stand from the middle of the face when nothing frames them. */
const PLAIN_EYE_DISTANCE = 6;
const FACE_MIDDLE = 32;

/**
 * The eyes of a face, the last one larger when it looks through a magnifying
 * glass. Plain eyes are close together, and move apart to leave room for what
 * is `spread` over them.
 */
export function eyesOf(eyes: BotEyes, magnified = false, spread = magnified): readonly BotEye[] {
  const all =
    arePlain(eyes) && !spread
      ? EYES[eyes].map((eye) => ({
          ...eye,
          x: FACE_MIDDLE + Math.sign(eye.x - FACE_MIDDLE) * PLAIN_EYE_DISTANCE,
        }))
      : EYES[eyes];
  return all.map((eye, index) =>
    magnified && index === all.length - 1
      ? { ...eye, radiusX: eye.radiusX * MAGNIFICATION, radiusY: eye.radiusY * MAGNIFICATION }
      : eye,
  );
}

/** A plain eye, as a rounded bar leaning around its middle. */
export interface PlainEye {
  x: number;
  y: number;
  width: number;
  height: number;
  lean: number;
}

/** How far plain eyes move with the gaze, as they have no pupil; less in a frame. */
const PLAIN_GAZE = 1.5;
const FRAMED_PLAIN_GAZE = 0.5;
/** How much of the size of a pupil a plain eye takes. */
const PLAIN_PUPIL_SHARE = 0.5;
/** How much of a lid shortens a plain eye. */
const PLAIN_LID_SHARE = 0.4;
/** How far a plain eye leans with the slant, in degrees. */
const PLAIN_LEAN = 30;

/** A plain eye in an expression: its lids shorten it, its slant leans it. */
export function plainEyeOf(
  eye: BotEye,
  state: EyeExpression,
  slant: number,
  framed: boolean,
): PlainEye {
  const size = 1 + (state.pupil - 1) * PLAIN_PUPIL_SHARE;
  const gaze = framed ? FRAMED_PLAIN_GAZE : PLAIN_GAZE;
  const top = -1 + Math.max((state.upperLid ?? -1) + 1, 0) * PLAIN_LID_SHARE;
  const bottom = 1 - Math.max(1 - (state.lowerLid ?? 1), 0) * PLAIN_LID_SHARE;
  const width = eye.radiusX * 2 * size;
  // Never shorter than wide: a speck stays round.
  const height = Math.max(eye.radiusY * (bottom - top) * size, width);
  return {
    x: rounded(eye.x + state.gazeX * gaze - width / 2),
    y: rounded(eye.y + state.gazeY * gaze - height / 2),
    width: rounded(width),
    height: rounded(height),
    lean: rounded(-slant * PLAIN_LEAN),
  };
}

/** The space between an eye and the frame around it, and the smallest frame. */
const FRAME_GAP = 1.6;
const SMALLEST_FRAME = 8;

/** The radius of a frame, or a lens, around an eye. */
export function frameRadiusOf(eye: BotEye): number {
  return Math.max(eye.radiusX + FRAME_GAP, eye.radiusY + FRAME_GAP, SMALLEST_FRAME);
}

/** The part of the eye a lid covers, and the line where an upper one stops. */
export interface LidShape {
  cover: string;
  line?: string;
}

/** Lids reach a little past the eye, so none of its white shows around them. */
const LID_MARGIN = 0.5;
/** How far a cheek pushes the lower lid up in its middle, as a share of the eye. */
const CHEEK_RISE = 0.5;

/**
 * Draws a lid over an eye: what lies above, or below, a line crossing the
 * ellipse at the edge, slanted. Undefined when the line misses the eye.
 */
export function lidOf(
  eye: BotEye,
  edge: number,
  slant: number,
  side: 'upper' | 'lower',
): LidShape | undefined {
  // On the unit circle: the points where y = edge + slant × x.
  const discriminant = slant * slant + 1 - edge * edge;
  if (discriminant <= 0) {
    return undefined;
  }
  const radiusX = eye.radiusX + LID_MARGIN;
  const radiusY = eye.radiusY + LID_MARGIN;
  const point = (direction: 1 | -1): string => {
    const x = (-edge * slant + direction * Math.sqrt(discriminant)) / (1 + slant * slant);
    return `${rounded(eye.x + x * radiusX)} ${rounded(eye.y + (edge + slant * x) * radiusY)}`;
  };
  const [start, end] = [point(-1), point(1)];
  const large = (side === 'upper') === edge > 0 ? 1 : 0;
  if (side === 'lower') {
    const cheek = `${eye.x} ${rounded(eye.y + (edge - CHEEK_RISE) * radiusY)}`;
    return { cover: `M${start} A${radiusX} ${radiusY} 0 ${large} 0 ${end} Q${cheek} ${start} Z` };
  }
  return {
    cover: `M${start} A${radiusX} ${radiusY} 0 ${large} 1 ${end} Z`,
    line: `M${start} L${end}`,
  };
}

function rounded(value: number): number {
  return Math.round(value * 100) / 100;
}
