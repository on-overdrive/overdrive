import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FactoryExperiment } from './factory-experiment';
import { PanelsStore } from './panels-store';

describe('FactoryExperiment', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('follows the settings, and closes the factory once turned off', async () => {
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async () => Response.json(true));
    const experiment = TestBed.inject(FactoryExperiment);
    const panels = TestBed.inject(PanelsStore);
    expect(experiment.enabled()).toBe(false);
    await vi.waitFor(() => expect(experiment.enabled()).toBe(true));

    panels.toggleFactory();
    await experiment.setEnabled(false);
    expect([experiment.enabled(), panels.factoryOpen()]).toEqual([false, false]);
    await experiment.setEnabled(true);
    expect(panels.factoryOpen()).toBe(false);
  });
});
