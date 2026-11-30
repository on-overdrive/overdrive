import type { ITheme } from '@xterm/xterm';
import type { Appearance } from './theme-definition';

const LIGHT_TERMINAL_PALETTE: ITheme = {
  background: '#fbfbfc',
  foreground: '#2b2f36',
  cursor: '#5d866c',
  cursorAccent: '#fbfbfc',
  selectionBackground: 'rgba(93, 134, 108, 0.28)',
  black: '#2b2f36',
  red: '#b52d38',
  green: '#176d3c',
  yellow: '#8c5400',
  blue: '#245fbf',
  magenta: '#8a3fc0',
  cyan: '#0b706c',
  white: '#666d78',
  brightBlack: '#6b717c',
  brightRed: '#c93843',
  brightGreen: '#1c7e46',
  brightYellow: '#9e5f00',
  brightBlue: '#2a6bd3',
  brightMagenta: '#9a4fd0',
  brightCyan: '#0c7d79',
  brightWhite: '#7a828f',
};

const DARK_TERMINAL_PALETTE: ITheme = {
  background: '#121418',
  foreground: '#d3d6dc',
  cursor: '#d96868',
  cursorAccent: '#121418',
  selectionBackground: 'rgba(217, 104, 104, 0.28)',
  black: '#1c1f25',
  red: '#f0626d',
  green: '#4cc47f',
  yellow: '#e5a23a',
  blue: '#6b9ff0',
  magenta: '#c08af0',
  cyan: '#2cc7bf',
  white: '#d3d6dc',
  brightBlack: '#5f6570',
  brightRed: '#ff7f89',
  brightGreen: '#6fdc9c',
  brightYellow: '#f5bd62',
  brightBlue: '#8fb8ff',
  brightMagenta: '#d6a8ff',
  brightCyan: '#5fdcd5',
  brightWhite: '#f2f3f5',
};

/** Returns the built-in terminal palette of an appearance. */
export function terminalPaletteFor(appearance: Appearance): ITheme {
  return appearance === 'dark' ? DARK_TERMINAL_PALETTE : LIGHT_TERMINAL_PALETTE;
}
