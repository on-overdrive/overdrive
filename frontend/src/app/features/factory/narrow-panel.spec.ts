import { afterEach, beforeEach, describe, expect, it } from 'vitest';

describe('the buttons of a narrow panel', () => {
  const panel = document.createElement('div');

  beforeEach(async () => {
    const { readFileSync } = await import('node:fs' as string);
    const styles = document.createElement('style');
    styles.textContent = readFileSync('src/styles.css', 'utf8') as string;
    panel.className = 'narrow';
    panel.append(styles);
    document.body.append(panel);
  });
  afterEach(() => {
    panel.replaceChildren();
    panel.remove();
  });

  it.each(['button', 'button small', 'button primary', 'button small ghost'])(
    'put a long label on more lines, in a %s',
    (classes) => {
      const button = document.createElement('button');
      button.className = classes;
      panel.append(button);
      const style = getComputedStyle(button);
      expect(style.whiteSpace).toBe('normal');
      expect(style.overflowWrap).toBe('anywhere');
      expect(style.height).toBe('auto');
      expect(style.maxWidth).toBe('100%');
    },
  );

  it('are those of the panel beside the graph', async () => {
    const { readFileSync } = await import('node:fs' as string);
    const template = readFileSync('src/app/features/factory/factory.html', 'utf8') as string;
    expect(template).toContain('<aside class="narrow">');
  });
});
