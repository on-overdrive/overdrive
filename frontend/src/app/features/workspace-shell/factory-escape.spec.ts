import { Component, inject, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { NotificationHistoryStore } from '@core/notifications/notification-history-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ContextMenu } from './context-menu/context-menu';
import { NotificationPanel } from './notification-panel/notification-panel';
import { NotificationTarget } from './notification-target';
import { Combobox } from '@shared/combobox/combobox';
import { DeleteButton } from '@shared/delete-button/delete-button';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { ImagePreview } from '@shared/image-preview/image-preview';
import { SelectMenu } from '@shared/select-menu/select-menu';
import { Factory } from '@features/factory/factory';
import { FactoryStore } from '@features/factory/factory-store';
import type { FactoryTask } from '@features/factory/factory-task';
import { QuestionsStore } from '@features/factory/questions-store';
import { ReadyIssuesStore } from '@features/factory/ready-issues-store';
import { TestCaseForm } from '@features/factory/test-case-form/test-case-form';

const OPTIONS = [{ value: 'one', label: 'One' }];
const login = { task: { id: 'login' }, stage: { id: 'build' } } as FactoryTask;

/** What shows in the factory or over it. */
const open = signal('');

@Component({
  selector: 'app-inside',
  imports: [Combobox, DeleteButton, SelectMenu, TestCaseForm],
  template: `
    <textarea></textarea>
    <input type="checkbox" checked />
    <button type="button" class="plain"></button>
    <app-select-menu [options]="options" value="one" />
    <app-combobox [options]="options" value="" label="Model" />
    <app-delete-button label="Delete the stage" />
    @if (open() === 'form') {
      <app-test-case-form (cancelled)="open.set('')" />
    }
  `,
})
class Inside {
  protected readonly options = OPTIONS;
  protected readonly open = open;
}

/** The workspace: its menu is there before the factory, its dialogs open after. */
@Component({
  imports: [ContextMenu, DialogFrame, Factory, ImagePreview, NotificationPanel],
  template: `
    <app-context-menu />
    @if (panels.factoryOpen()) {
      <app-factory />
    }
    @switch (open()) {
      @case ('dialog') {
        <app-dialog-frame title="Dialog" (closed)="open.set('')" />
      }
      @case ('notifications') {
        <app-notification-panel (closed)="open.set('')" />
      }
      @case ('image') {
        <app-image-preview source="data:," (closed)="open.set('')" />
      }
    }
  `,
})
class Workspace {
  protected readonly panels = inject(PanelsStore);
  protected readonly open = open;
}

describe('Escape in the factory', () => {
  const selected = signal<FactoryTask | undefined>(undefined);
  const choosing = signal(false);
  const workflows = signal([{ id: 'simple' }]);
  const store = {
    selected,
    choosing,
    workflows,
    everyTaskId: signal([]),
    entryOf: () => undefined,
    showStage: vi.fn(() => selected.set(undefined)),
  };
  let fixture: ComponentFixture<Workspace>;
  let panels: PanelsStore;
  const find = <Found extends HTMLElement>(selector: string) =>
    (fixture.nativeElement as HTMLElement).querySelector<Found>(selector)!;

  beforeEach(async () => {
    localStorage.clear();
    open.set('');
    selected.set(undefined);
    choosing.set(false);
    workflows.set([{ id: 'simple' }]);
    store.showStage.mockClear();
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: store },
        { provide: QuestionsStore, useValue: { watch: vi.fn(), check: vi.fn() } },
        { provide: ReadyIssuesStore, useValue: { offered: signal(false) } },
        {
          provide: NotificationHistoryStore,
          useValue: { unread: signal(0), hasEntries: signal(false), entries: signal([]) },
        },
        { provide: NotificationTarget, useValue: {} },
      ],
    });
    TestBed.overrideComponent(Factory, {
      set: { template: '<app-inside />', imports: [Inside] },
    });
    panels = TestBed.inject(PanelsStore);
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
    fixture = TestBed.createComponent(Workspace);
    document.body.append(fixture.nativeElement);
    await fixture.whenStable();
  });
  afterEach(() => fixture.destroy());

  async function press(target: Element = document.body, fields: KeyboardEventInit = {}) {
    const event = new KeyboardEvent('keydown', {
      key: 'Escape',
      bubbles: true,
      cancelable: true,
      ...fields,
    });
    target.dispatchEvent(event);
    await fixture.whenStable();
    return event;
  }

  it('goes back to the worktrees, and marks the key as used', async () => {
    expect((await press()).defaultPrevented).toBe(true);
    expect(panels.factoryOpen()).toBe(false);
  });

  it('closes the panel of a task, then the factory', async () => {
    selected.set(login);
    await press();
    expect(store.showStage).toHaveBeenCalledExactlyOnceWith('build');
    expect(panels.factoryOpen()).toBe(true);
    await press();
    expect(panels.factoryOpen()).toBe(false);
  });

  it('closes the choice of a new workflow first, unless there is no workflow to go back to', async () => {
    choosing.set(true);
    await press();
    expect([choosing(), panels.factoryOpen()]).toEqual([false, true]);
    workflows.set([]);
    choosing.set(true);
    await press();
    expect(panels.factoryOpen()).toBe(false);
  });

  it.each(['dialog', 'notifications', 'form'])('closes what is open alone: %s', async (what) => {
    open.set(what);
    await fixture.whenStable();
    await press(what === 'form' ? document.activeElement! : document.body);
    expect([open(), panels.factoryOpen()]).toEqual(['', true]);
    await press();
    expect(panels.factoryOpen()).toBe(false);
  });

  it('leaves the key to an image, which the browser closes after it', async () => {
    open.set('image');
    await fixture.whenStable();
    for (const target of [find('dialog'), document.body]) {
      expect((await press(target)).defaultPrevented).toBe(false);
      expect(panels.factoryOpen()).toBe(true);
    }
  });

  it('closes a menu alone', async () => {
    const menu = TestBed.inject(ContextMenuStore);
    menu.openAt(new MouseEvent('contextmenu'), [{ label: 'Rename', run: vi.fn() }]);
    await fixture.whenStable();
    await press();
    expect(menu.menu()).toBeUndefined();
    expect(panels.factoryOpen()).toBe(true);
  });

  // A click alone gives no focus here, as on a button in WebKit: the key would go to the page.
  it.each([
    ['a select', 'app-select-menu button', '[role=listbox]'],
    ['a delete confirmation', 'app-delete-button button', '.armed'],
  ])('closes %s alone', async (_what, opener, opened) => {
    find(opener).click();
    await fixture.whenStable();
    expect(find(opened)).not.toBeNull();
    await press(document.activeElement!);
    expect(find(opened)).toBeNull();
    expect(panels.factoryOpen()).toBe(true);
  });

  it('closes the list of a combobox alone', async () => {
    find('app-combobox input').focus();
    await fixture.whenStable();
    expect(find('[role=listbox]')).not.toBeNull();
    await press(document.activeElement!);
    expect(find('[role=listbox]')).toBeNull();
    expect(panels.factoryOpen()).toBe(true);
  });

  it('stays while a field holds text, and leaves from an empty one', async () => {
    const field = find<HTMLTextAreaElement>('textarea');
    field.value = 'Use the other table';
    await press(field);
    expect(panels.factoryOpen()).toBe(true);
    expect(field.value).toBe('Use the other table');
    field.value = '';
    await press(field);
    expect(panels.factoryOpen()).toBe(false);
  });

  it('leaves from a box to tick, which holds no text', async () => {
    await press(find('input[type=checkbox]'));
    expect(panels.factoryOpen()).toBe(false);
  });

  it('keeps a form written in, even once the focus left it', async () => {
    open.set('form');
    selected.set(login);
    await fixture.whenStable();
    await press(find('.plain'));
    expect([open(), panels.factoryOpen()]).toEqual(['form', true]);
    expect(store.showStage).not.toHaveBeenCalled();
  });

  it.each([{ repeat: true }, { isComposing: true }, { shiftKey: true }])(
    'ignores a key that is not a press of Escape alone: %o',
    async (fields) => {
      await press(document.body, fields);
      expect(panels.factoryOpen()).toBe(true);
    },
  );

  it('ignores a key already used, such as that of a terminal', async () => {
    const use = (event: Event) => event.preventDefault();
    find('.plain').addEventListener('keydown', use);
    await press(find('.plain'));
    expect(panels.factoryOpen()).toBe(true);
  });

  it('does nothing behind a review opened from it', async () => {
    panels.openReview();
    await fixture.whenStable();
    expect((await press()).defaultPrevented).toBe(false);
    expect(panels.reviewOpen()).toBe(true);
    panels.closeReview();
    expect(panels.factoryOpen()).toBe(true);
  });
});
