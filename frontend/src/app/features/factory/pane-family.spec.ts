import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { Island } from './island/island';

@Component({
  imports: [Island],
  template: `<app-island label="Move the graph" />`,
})
class Board {}

/** The colours of a theme, by token. */
type Colors = Record<string, string>;

/** How light a colour such as #1a2b3c is, from 0 to 1, as contrast counts it. */
function luminance(color: string): number {
  const [red, green, blue] = [1, 3, 5].map((start) => {
    const value = parseInt(color.slice(start, start + 2), 16) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function contrast(first: string, second: string): number {
  const [darker, lighter] = [luminance(first), luminance(second)].sort((one, two) => one - two);
  return (lighter + 0.05) / (darker + 0.05);
}

function colorsIn(styles: string): Colors {
  return Object.fromEntries(
    [...styles.matchAll(/(--color-[\w-]+): (#\w{6});/g)].map(([, name, color]) => [name, color]),
  );
}

describe('the islands of the factory', () => {
  it('look like the panes of a workspace: a surface without an edge', () => {
    const root = document.documentElement.style;
    root.setProperty('--color-background', '#123456');
    root.setProperty('--color-border', '#654321');
    const fixture = TestBed.createComponent(Board);
    document.body.append(fixture.nativeElement as HTMLElement);
    fixture.detectChanges();
    const content = (fixture.nativeElement as HTMLElement).querySelector('.content')!;
    const style = getComputedStyle(content);
    expect(style.display).toBe('grid');
    expect(style.borderTopStyle).not.toBe('solid');
    expect(style.backgroundColor).toBe('rgb(18, 52, 86)');
    root.removeProperty('--color-background');
    root.removeProperty('--color-border');
  });

  it('stand out from the window in every theme', async () => {
    const { readdirSync, readFileSync } = await import('node:fs' as string);
    const styles = readFileSync('src/styles.css', 'utf8') as string;
    const light = colorsIn(styles.split('@media')[0]);
    const dark = colorsIn(styles.split(":root[data-theme='dark'] {")[1].split('}')[0]);
    const folder = '../src/features/themes/bundled/';
    const themes: [string, Colors][] = [
      ['light', light],
      ['dark', dark],
      ...(readdirSync(folder) as string[]).map((file): [string, Colors] => {
        const { appearance, tokens } = JSON.parse(readFileSync(folder + file, 'utf8') as string);
        return [file, { ...(appearance === 'light' ? light : dark), ...tokens }];
      }),
    ];
    expect(themes.length).toBeGreaterThan(5);
    for (const [name, colors] of themes) {
      // The panes of the terminals start at 1.05, in the darkest themes.
      const difference = contrast(colors['--color-background'], colors['--color-window']);
      expect(difference, name).toBeGreaterThan(1.05);
    }
  });
});
