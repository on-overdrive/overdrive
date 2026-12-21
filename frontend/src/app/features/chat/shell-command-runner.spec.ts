import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { MarkdownText } from './markdown-text/markdown-text';
import { shellModeMessage, ShellCommandRunner } from './shell-command-runner';

describe('shellModeMessage', () => {
  it.each([
    ['', '! git push origin main\n', '! git push origin main'],
    ['bash', '!git status', '!git status'],
    ['', 'git status', ''],
    ['', '! git tag v1\n! git push', ''],
    ['', '!', ''],
    ['', '!= other', ''],
    ['ts', '!ready', ''],
  ])('reads %j %j as %j', (language, code, expected) => {
    expect(shellModeMessage(language, code)).toBe(expected);
  });
});

describe('the run button of a block of code', () => {
  async function draw(providers: unknown[]) {
    TestBed.configureTestingModule({ providers: providers as [] });
    const fixture = TestBed.createComponent(MarkdownText);
    fixture.componentRef.setInput('text', '```\n! bash snap.sh\n```\n\n```\nplain\n```');
    await fixture.whenStable();
    const buttons = () =>
      (fixture.nativeElement as HTMLElement).querySelectorAll<HTMLButtonElement>('.run button');
    return { fixture, buttons };
  }

  it('runs the command once the agent can take it', async () => {
    const { fixture, buttons } = await draw([ShellCommandRunner]);
    const runner = TestBed.inject(ShellCommandRunner);
    const run = vi.fn();
    runner.use(run);
    expect(buttons()).toHaveLength(1);
    expect(buttons()[0].disabled).toBe(true);

    runner.available.set(true);
    await fixture.whenStable();
    buttons()[0].click();
    expect(run).toHaveBeenCalledExactlyOnceWith('! bash snap.sh');
  });

  it('is absent where nothing runs commands', async () => {
    expect((await draw([])).buttons()).toHaveLength(0);
  });
});
