import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { FactoryStore } from '../factory-store';
import { WorkflowTabs } from './workflow-tabs';

describe('WorkflowTabs', () => {
  const workflow = { id: 'simple', name: 'Simple', icon: '' } as Workflow;
  const rename = vi.fn();
  const choosing = signal(false);
  let fixture: ComponentFixture<WorkflowTabs>;
  const field = () => (fixture.nativeElement as HTMLElement).querySelector('input');

  beforeEach(async () => {
    rename.mockReset();
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: {
            workflows: signal([workflow]),
            workflow: signal(workflow),
            tasks: signal([]),
            choosing,
            showWorkflow: vi.fn(),
            rename,
          },
        },
      ],
    });
    fixture = TestBed.createComponent(WorkflowTabs);
    document.body.append(fixture.nativeElement);
    await fixture.whenStable();
    fixture.nativeElement.querySelector('.tab').dispatchEvent(new MouseEvent('dblclick'));
    await fixture.whenStable();
  });

  async function press(key: string): Promise<void> {
    field()!.dispatchEvent(new KeyboardEvent('keydown', { key }));
    await fixture.whenStable();
  }

  it('marks no workflow while the user chooses a new one', async () => {
    await press('Escape');
    const marked = () => fixture.nativeElement.querySelectorAll('.tab[aria-pressed="true"]').length;
    expect(marked()).toBe(1);
    choosing.set(true);
    await fixture.whenStable();
    expect(marked()).toBe(0);
    choosing.set(false);
  });

  it('renames a workflow in its tab after a double click', async () => {
    expect(field()!.value).toBe('Simple');
    field()!.value = ' Releases ';
    await press('Enter');
    expect(rename).toHaveBeenCalledExactlyOnceWith(workflow, 'Releases');
    expect(field()).toBeNull();
  });

  it.each([
    ['Escape', 'Releases'],
    ['Enter', '  '],
    ['Enter', 'Simple'],
  ])('keeps the name after %s with "%s"', async (key, written) => {
    field()!.value = written;
    await press(key);
    expect(rename).not.toHaveBeenCalled();
    expect(field()).toBeNull();
  });
});
