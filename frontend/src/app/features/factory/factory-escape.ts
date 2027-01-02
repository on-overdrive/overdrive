import { Directive, ElementRef, inject } from '@angular/core';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { PanelsStore } from '@core/workspace/panels-store';
import { FactoryStore } from './factory-store';

const TEXT_FIELDS = 'textarea, input:not([type=checkbox], [type=radio], [type=file])';
/** What the user writes that nothing keeps once it leaves the screen. */
const UNSAVED_TEXT = '[data-unsaved]';

/**
 * Escape leaves the factory one step at a time: the choice of a workflow, the
 * panel of a task, then the factory. It listens on the window, after all that
 * listens on the document, whenever it opened: what is open over the factory
 * takes the key first.
 */
@Directive({ host: { '(window:keydown.escape)': 'leave($event)' } })
export class FactoryEscape {
  private readonly store = inject(FactoryStore);
  private readonly panels = inject(PanelsStore);
  private readonly dialogs = inject(UnpromptedDialogs);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;

  protected leave(event: Event): void {
    if (this.isForSomethingElse(event as KeyboardEvent)) {
      return;
    }
    // Unused, the key would take the window out of full screen on macOS.
    event.preventDefault();
    const selected = this.store.selected();
    if (this.store.choosing() && this.store.workflows().length > 0) {
      this.store.choosing.set(false);
    } else if (selected) {
      this.store.showStage(selected.stage.id);
    } else {
      this.panels.closeFactory();
    }
  }

  /** A key held down counts once: it does not close one thing after another. */
  private isForSomethingElse(event: KeyboardEvent): boolean {
    return (
      event.defaultPrevented ||
      event.repeat ||
      event.isComposing ||
      this.dialogs.someOpen() ||
      holdsText(event.target) ||
      this.host.querySelector(UNSAVED_TEXT) !== null
    );
  }
}

function holdsText(target: EventTarget | null): boolean {
  return (
    target instanceof Element &&
    target.matches(TEXT_FIELDS) &&
    (target as HTMLInputElement | HTMLTextAreaElement).value.trim() !== ''
  );
}
