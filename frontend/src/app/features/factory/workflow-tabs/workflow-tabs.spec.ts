import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { FactoryStore } from '../factory-store';
import { WorkflowTabs } from './workflow-tabs';

describe('WorkflowTabs', () => {
  const workflow = { id: 'simple', name: 'Simple', icon: '' } as Workflow;
  const rename = vi.fn();
  const close = vi.fn();
  const ask = vi.fn();
  const choosing = signal(false);
  let fixture: ComponentFixture<WorkflowTabs>;
  const field = () => (fixture.nativeElement as HTMLElement).querySelector('input');

  beforeEach(async () => {
    for (const each of [rename, close, ask]) {
      each.mockReset();
    }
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
            close,
          },
        },
        { provide: ConfirmationStore, useValue: { ask } },
      ],
    });
    fixture = TestBed.createComponent(WorkflowTabs);
    document.body.append(fixture.nativeElement);
    await fixture.whenStable();
    fixture.nativeElement
      .querySelector('.name')
      .dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
    await fixture.whenStable();
  });

  async function press(key: string): Promise<void> {
    field()!.dispatchEvent(new KeyboardEvent('keydown', { key }));
    await fixture.whenStable();
  }

  it('marks no workflow while the user chooses a new one', async () => {
    await press('Escape');
    const marked = () => fixture.nativeElement.querySelectorAll('[aria-pressed="true"]').length;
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

  describe('the cross', () => {
    const cross = () =>
      (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>('.close')!;
    beforeEach(() => press('Escape'));

    it('closes the workflow it names, once confirmed', async () => {
      expect(cross().ariaLabel ?? cross().getAttribute('aria-label')).toBe(
        'Close the workflow Simple',
      );
      // A button in another one takes neither the focus nor the keyboard.
      expect(cross().parentElement!.closest('button')).toBeNull();
      expect(cross().tabIndex).toBe(0);
      ask.mockResolvedValueOnce(false);
      cross().click();
      await fixture.whenStable();
      expect(ask).toHaveBeenCalledOnce();
      expect(close).not.toHaveBeenCalled();
      ask.mockResolvedValueOnce(true);
      cross().click();
      await vi.waitFor(() => expect(close).toHaveBeenCalledExactlyOnceWith('simple'));
    });

    it('does not rename after a double click', async () => {
      cross().dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
      await fixture.whenStable();
      expect(field()).toBeNull();
    });

    it('has the middle click of the tab do the same', async () => {
      ask.mockResolvedValueOnce(true);
      const name = (fixture.nativeElement as HTMLElement).querySelector('.name')!;
      name.dispatchEvent(new MouseEvent('auxclick', { button: 1, bubbles: true }));
      await vi.waitFor(() => expect(close).toHaveBeenCalledExactlyOnceWith('simple'));
    });

    it('keeps its room while it does not show, for the tab to stay as wide', () => {
      const style = getComputedStyle(cross());
      expect(style.display).not.toBe('none');
      expect([style.visibility, style.width]).toEqual(['visible', '18px']);
    });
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
