import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { DialogFrame } from './dialog-frame';

describe('DialogFrame', () => {
  it('keeps a strip that moves the window, over its backdrop', () => {
    const fixture = TestBed.createComponent(DialogFrame);
    fixture.componentRef.setInput('title', 'Setup');
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    const handle = host.querySelector('.backdrop + .window-handle');
    expect(handle).not.toBeNull();
    expect(getComputedStyle(handle!).getPropertyValue('--wails-draggable').trim()).toBe('drag');
    const panel = host.querySelector('.panel')!;
    expect(getComputedStyle(panel).getPropertyValue('--wails-draggable').trim()).not.toBe('drag');
  });
});
