import { Component, inject } from '@angular/core';
import { PromptStore } from '@core/dialogs/prompt-store';
import { Autofocus } from '@shared/autofocus';
import { DialogFrame } from '@shared/dialog-frame';

/** Asks the pending question of the prompt store. */
@Component({
  selector: 'app-prompt-dialog',
  imports: [DialogFrame, Autofocus],
  template: `
    @if (prompts.pending(); as pending) {
      <app-dialog-frame [title]="pending.title" [width]="440" (closed)="prompts.answer(undefined)">
        <form id="prompt" (submit)="$event.preventDefault(); prompts.answer(field.value)">
          <label class="field">
            <span class="field-label">{{ pending.label }}</span>
            <input
              #field
              class="text-input monospace"
              autofocus
              spellcheck="false"
              [placeholder]="pending.placeholder ?? ''"
              [value]="pending.initialValue ?? ''"
            />
          </label>
        </form>
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="prompts.answer(undefined)">Cancel</button>
          <button type="submit" form="prompt" class="button primary">
            {{ pending.confirmLabel }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
})
export class PromptDialog {
  protected readonly prompts = inject(PromptStore);
}
