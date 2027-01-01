import { TestBed } from '@angular/core/testing';
import { afterEach, expect, it, vi } from 'vitest';
import { MarkdownText } from '../markdown-text/markdown-text';

afterEach(() => vi.unstubAllGlobals());

it('copies the code of its own block, as it was written', async () => {
  const runtimeCalls = vi.fn(async (_url: unknown, _request: RequestInit) => new Response(''));
  vi.stubGlobal('fetch', runtimeCalls);
  const fixture = TestBed.createComponent(MarkdownText);
  const code = 'if true; then\n    echo "a"\nfi';
  fixture.componentRef.setInput('text', `\`\`\`\nfirst\n\`\`\`\n\n\`\`\`sh\n${code}\n\`\`\``);
  fixture.detectChanges();

  const buttons = (fixture.nativeElement as HTMLElement).querySelectorAll('button');
  expect(buttons).toHaveLength(2);
  buttons[1].click();
  await vi.waitFor(() => expect(runtimeCalls).toHaveBeenCalledOnce());
  expect(JSON.stringify(JSON.parse(String(runtimeCalls.mock.calls[0][1].body)))).toContain(
    JSON.stringify(code),
  );
});

it('colours the code in the language of its block, without adding blanks', async () => {
  const fixture = TestBed.createComponent(MarkdownText);
  fixture.componentRef.setInput('text', '```sh\necho "a"\n```');
  fixture.detectChanges();
  const code = (fixture.nativeElement as HTMLElement).querySelector('code')!;
  expect(code.textContent).toBe('echo "a"');

  await vi.waitFor(() => {
    fixture.detectChanges();
    expect([...code.querySelectorAll('span')].some((span) => span.className !== '')).toBe(true);
  });
  expect(code.textContent).toBe('echo "a"');
});
