import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { MiddleClick } from './middle-click';

@Component({
  imports: [MiddleClick],
  template: `<div (appMiddleClick)="clicks = clicks + 1"><span>Tab</span></div>`,
})
class Host {
  clicks = 0;
}

describe('MiddleClick', () => {
  it('tells the clicks of the wheel only, wherever they land in the element', () => {
    const fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
    const label = (fixture.nativeElement as HTMLElement).querySelector('span')!;
    const press = (type: string, button: number) => {
      const event = new MouseEvent(type, { button, bubbles: true, cancelable: true });
      label.dispatchEvent(event);
      return event;
    };

    press('click', 0);
    press('auxclick', 2);
    expect(fixture.componentInstance.clicks).toBe(0);
    expect(press('mousedown', 0).defaultPrevented).toBe(false);

    expect(press('mousedown', 1).defaultPrevented).toBe(true);
    press('auxclick', 1);
    expect(fixture.componentInstance.clicks).toBe(1);
  });
});
