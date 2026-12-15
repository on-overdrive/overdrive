import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { RunAddressCard } from './run-address-card';

describe('RunAddressCard', () => {
  let requests: string[] = [];

  beforeEach(() => {
    requests = [];
    setTransport({
      call: async (_object: number, _method: number, _window: string, args: unknown) => {
        requests.push(JSON.stringify(args));
      },
    });
  });

  afterEach(() => setTransport(null));

  it('opens and copies each address of the run', () => {
    const fixture = TestBed.createComponent(RunAddressCard);
    fixture.componentRef.setInput('addresses', ['http://localhost:4200/', 'http://localhost:8080']);
    fixture.detectChanges();
    const card = fixture.nativeElement as HTMLElement;
    const links = card.querySelectorAll<HTMLButtonElement>('.link');
    expect(links).toHaveLength(2);
    expect(links[0]?.textContent).toContain('http://localhost:4200/');
    links[1]?.click();
    expect(requests.at(-1)).toContain('http://localhost:8080');
    card.querySelector<HTMLButtonElement>('app-icon-button button')?.click();
    expect(requests.at(-1)).toContain('http://localhost:4200/');
    expect(requests).toHaveLength(2);
  });
});
