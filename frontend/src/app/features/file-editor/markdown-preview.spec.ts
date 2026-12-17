import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { MarkdownPreview } from './markdown-preview';

describe('MarkdownPreview', () => {
  function render(text: string) {
    const fixture = TestBed.createComponent(MarkdownPreview);
    fixture.componentRef.setInput('text', text);
    fixture.componentRef.setInput('filePath', 'docs/start.md');
    fixture.detectChanges();
    return { fixture, element: fixture.nativeElement as HTMLElement };
  }

  it('leaves out what a file could run', () => {
    vi.spyOn(console, 'warn').mockImplementation(() => undefined);
    const { element } = render(
      '# Hi\n\n<script>alert(1)</script><img src="x" onerror="alert(1)"><iframe src="x"></iframe>',
    );
    expect(element.querySelector('h1')?.textContent).toBe('Hi');
    expect(element.querySelector('script, iframe, [onerror]')).toBeNull();
  });

  it('asks for the file a link leads to, without leaving the page', () => {
    const { fixture, element } = render('[other](../other.md)');
    const requested = vi.fn();
    fixture.componentInstance.fileRequested.subscribe(requested);
    const click = new MouseEvent('click', { bubbles: true, cancelable: true });
    element.querySelector('a')!.dispatchEvent(click);
    expect(click.defaultPrevented).toBe(true);
    expect(requested).toHaveBeenCalledWith('other.md');
  });
});
