import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { KeptWorkflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { FactoryStore } from '../factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { WorkflowHistory } from './workflow-history';

const kept = (name: string, fields: Partial<KeptWorkflow> = {}): KeptWorkflow => ({
  workflow: { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: name, name },
  favorite: false,
  open: false,
  updatedAt: new Date().toISOString(),
  ...fields,
});

describe('WorkflowHistory', () => {
  const factory = {
    whenSaved: () => Promise.resolve(),
    showWorkflow: vi.fn(),
    reopen: vi.fn(),
  };
  const ask = vi.fn();
  /** The arguments of the calls that change something. */
  const written: unknown[][] = [];
  let history: KeptWorkflow[];
  let fixture: ComponentFixture<WorkflowHistory>;
  let host: HTMLElement;

  beforeEach(() => {
    vi.clearAllMocks();
    written.length = 0;
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const values = JSON.parse(String(options?.body)).args.args as unknown[];
      if (values.length > 0) {
        written.push(values);
        return Response.json(null);
      }
      return Response.json(history);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: factory },
        { provide: ConfirmationStore, useValue: { ask } },
      ],
    });
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  async function show(entries: KeptWorkflow[]): Promise<void> {
    history = entries;
    fixture = TestBed.createComponent(WorkflowHistory);
    host = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(host.querySelector('section')).not.toBeNull();
    });
  }
  const names = (section: number) =>
    [...host.querySelectorAll('section')[section].querySelectorAll('.name')].map((name) =>
      name.textContent!.replace(/^\W+/, '').trim(),
    );
  const press = (label: string) =>
    host.querySelector<HTMLElement>(`button[aria-label="${label}"]`)!.click();

  it('shows the favorites apart, and the recent ones a few at a time', async () => {
    const recent = Array.from({ length: 8 }, (_, index) => kept(`Recent ${index}`));
    await show([...recent, kept('Loved', { favorite: true })]);
    expect(names(0)).toEqual(['Loved']);
    expect(names(1)).toHaveLength(6);
    host.querySelector<HTMLElement>('.button.small')!.click();
    fixture.detectChanges();
    expect(names(1)).toHaveLength(8);
  });

  it('shows the workflow of the factory, and opens a closed one again', async () => {
    await show([kept('Shown', { open: true }), kept('Closed')]);
    const cards = host.querySelectorAll<HTMLElement>('app-workflow-card button');
    cards[0].click();
    expect(factory.showWorkflow).toHaveBeenCalledExactlyOnceWith('Shown');
    cards[1].click();
    expect(factory.reopen).toHaveBeenCalledExactlyOnceWith('Closed');
  });

  it('marks a favorite, and says nothing of a change that never was', async () => {
    await show([kept('Plain', { open: true, updatedAt: '0001-01-01T00:00:00Z' })]);
    expect(host.querySelector('.description')!.textContent).toBe('In the factory');
    press('Add to the favorites');
    await vi.waitFor(() => expect(written).toEqual([['Plain', true]]));
  });

  it('deletes a closed workflow only, once confirmed', async () => {
    await show([kept('Shown', { open: true }), kept('Closed')]);
    expect(host.querySelectorAll('button[aria-label="Delete"]')).toHaveLength(1);
    ask.mockResolvedValueOnce(false);
    press('Delete');
    await fixture.whenStable();
    expect(written).toEqual([]);
    ask.mockResolvedValueOnce(true);
    press('Delete');
    await vi.waitFor(() => expect(written).toEqual([['Closed']]));
  });
});
