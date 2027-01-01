import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { TerminalPermission } from './terminal-permission';

describe('TerminalPermission', () => {
  it('offers every answer of the terminal, and tells which was chosen', async () => {
    const fixture = TestBed.createComponent(TerminalPermission);
    fixture.componentRef.setInput('menu', {
      question: 'Allow api.github.com in the sandbox?',
      options: ['always', 'this session', 'deny'].map((label) => ({ label, detail: '' })),
      selected: 0,
      asksPermission: true,
    });
    const chosen: number[] = [];
    fixture.componentInstance.answered.subscribe((option) => chosen.push(option));
    await fixture.whenStable();
    const host = fixture.nativeElement as HTMLElement;
    const buttons = [...host.querySelectorAll('button')];

    expect(host.querySelector('.title')?.textContent).toContain(
      'Allow api.github.com in the sandbox?',
    );
    expect(buttons.map((button) => button.textContent?.trim())).toEqual([
      'Always allow',
      'Allow for this session',
      'Deny',
    ]);
    buttons[2].click();
    expect(chosen).toEqual([2]);
  });
});
