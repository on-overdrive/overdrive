import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ServiceTabs, type ServiceTab } from './service-tabs';
import { showTab } from '../settings-reveal';

const SERVICES: ServiceTab<'jira' | 'linear'>[] = [
  { identifier: 'jira', icon: 'kanban', title: 'Jira' },
  { identifier: 'linear', icon: 'kanban', title: 'Linear' },
];

describe('ServiceTabs', () => {
  const connected = signal<ReadonlySet<string>>(new Set());

  beforeEach(() => {
    connected.set(new Set());
    TestBed.configureTestingModule({
      providers: [{ provide: ConnectionsStore, useValue: { connected } }],
    });
  });

  function create() {
    const fixture = TestBed.createComponent(ServiceTabs<'jira' | 'linear'>);
    fixture.componentRef.setInput('services', SERVICES);
    fixture.detectChanges();
    return fixture;
  }

  it('opens on the first service connected, and stays there', () => {
    connected.set(new Set(['linear']));
    const fixture = create();
    expect(fixture.componentInstance.chosen()).toBe('linear');
    connected.set(new Set(['jira', 'linear']));
    fixture.detectChanges();
    expect(fixture.componentInstance.chosen()).toBe('linear');
    expect((fixture.nativeElement as HTMLElement).querySelectorAll('.dot')).toHaveLength(2);
  });

  it('opens on the first service when none is connected', () => {
    expect(create().componentInstance.chosen()).toBe('jira');
  });

  it('shows the tab of a setting the search found', () => {
    const fixture = create();
    const page = fixture.nativeElement as HTMLElement;
    expect(showTab(page, 'Linear')).toBe(false);
    fixture.detectChanges();
    expect(fixture.componentInstance.chosen()).toBe('linear');
    expect(showTab(page, 'Linear')).toBe(true);
  });
});
