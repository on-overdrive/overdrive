import type { ITheme } from '@xterm/xterm';
import type { Appearance } from './theme-definition';

const LIGHT_TERMINAL_PALETTE: ITheme = {
  background: '#fbfbfc',
  foreground: '#2b2f36',
  cursor: '#0f8f8a',
  cursorAccent: '#fbfbfc',
  selectionBackground: 'rgba(15, 143, 138, 0.22)',
  black: '#2b2f36',
  red: '#c93a45',
  green: '#1f8a4c',
  yellow: '#a46200',
  blue: '#2f6fd6',
  magenta: '#9a4fd0',
  cyan: '#0f8f8a',
  white: '#c9ccd2',
  brightBlack: '#6b717c',
  brightRed: '#e0505b',
  brightGreen: '#27a35c',
  brightYellow: '#c27a00',
  brightBlue: '#4a86ea',
  brightMagenta: '#b06ae6',
  brightCyan: '#14a9a3',
  brightWhite: '#ffffff',
};

const DARK_TERMINAL_PALETTE: ITheme = {
  background: '#121418',
  foreground: '#d3d6dc',
  cursor: '#2cc7bf',
  cursorAccent: '#121418',
  selectionBackground: 'rgba(44, 199, 191, 0.28)',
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
