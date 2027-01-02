import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { MarkdownText } from '@features/chat/markdown-text/markdown-text';
import { Excerpt } from '@shared/excerpt/excerpt';

const HOSTILE =
  'Done **well** <img src="x" onerror="alert(1)"> <script>alert(2)</script> [go](javascript:alert(3))';

@Component({
  imports: [Excerpt, MarkdownText],
  template: `<app-excerpt><app-markdown-text [text]="text" /></app-excerpt>`,
})
class Said {
  protected readonly text = HOSTILE;
}

describe('the text of an agent in the factory', () => {
  it('is drawn as Markdown, and never as HTML', async () => {
    const fixture = TestBed.createComponent(Said);
    await fixture.whenStable();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.querySelector('strong, .strong')?.textContent).toBe('well');
    expect(host.querySelector('img, script, a[href^="javascript:"]')).toBeNull();
    expect(host.textContent).toContain('<img src="x" onerror="alert(1)">');
  });

  it('goes through what draws Markdown in the chats', async () => {
    const { readFileSync } = await import('node:fs' as string);
    const folder = 'src/app/features/';
    const shell = readFileSync(`${folder}workspace-shell/main-area/main-area.html`, 'utf8');
    expect(shell).toContain(
      '<ng-template #agentText let-text><app-markdown-text [text]="text" /></ng-template>',
    );
    for (const name of ['task-details', 'factory-history-details', 'factory-history-line']) {
      const template = readFileSync(`${folder}factory/${name}/${name}.html`, 'utf8');
      expect(template).not.toContain('innerHTML');
    }
  });
});
