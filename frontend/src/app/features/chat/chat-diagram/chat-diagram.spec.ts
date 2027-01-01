import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { MarkdownText } from '../markdown-text/markdown-text';

const DIAGRAM = 'flowchart LR\n  A[First] --> B[Second]';

describe('ChatDiagram', () => {
  function shown(text: string) {
    const fixture = TestBed.createComponent(MarkdownText);
    fixture.componentRef.setInput('text', text);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const drawn = () =>
      vi.waitFor(
        () => {
          fixture.detectChanges();
          expect(element.querySelector('img')).not.toBeNull();
        },
        { timeout: 10_000 },
      );
    return { fixture, element, drawn };
  }

  it('draws a diagram as an image of its own size, and shows its code again', async () => {
    const { fixture, element, drawn } = shown(`\`\`\`mermaid\n${DIAGRAM}\n\`\`\``);
    expect(element.querySelector('code')?.textContent).toBe(DIAGRAM);
    await drawn();

    const source = element.querySelector('img')!.getAttribute('src')!;
    expect(source).toMatch(/^data:image\/svg\+xml/);
    const svg = decodeURIComponent(source);
    expect(svg).toContain('First');
    expect(svg).toMatch(/<svg[^>]* width="\d/);
    expect(element.querySelector('code')).toBeNull();
    expect(element.querySelector('svg')).toBeNull();

    element.querySelector<HTMLButtonElement>('.switch button')!.click();
    fixture.detectChanges();
    expect(element.querySelector('code')?.textContent).toBe(DIAGRAM);
    expect(element.querySelector('img')).toBeNull();
  });

  it('keeps the code of a diagram still being written', async () => {
    const { element, fixture } = shown(`\`\`\`mermaid\n${DIAGRAM}`);
    expect(element.querySelector('app-chat-diagram')).toBeNull();
    expect(element.querySelector('code')?.textContent).toBe(DIAGRAM);
    fixture.componentRef.setInput('text', `\`\`\`mermaid\n${DIAGRAM}\n\`\`\``);
    fixture.detectChanges();
    expect(element.querySelector('app-chat-diagram')).not.toBeNull();
  });

  it('keeps the code of a wrong diagram, beside one that draws', async () => {
    const wrong = 'flowchart LR\n  A -->';
    const { element, drawn } = shown(
      `\`\`\`mermaid\n${wrong}\n\`\`\`\n\n\`\`\`mermaid\n${DIAGRAM}\n\`\`\``,
    );
    await drawn();
    const diagrams = element.querySelectorAll('app-chat-diagram');
    expect(diagrams[0].querySelector('code')?.textContent).toBe(wrong);
    expect(diagrams[0].querySelector('.switch')).toBeNull();
    expect(diagrams[1].querySelector('img')).not.toBeNull();
  });
});
