import { Component, inject, input, signal } from '@angular/core';
import { SourceControlActions } from '../source-control-actions';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** The commit message and the commit button; Mod+Enter commits. */
@Component({
  selector: 'app-commit-form',
  imports: [TranslatePipe, ShortcutPopupTrigger],
  templateUrl: './commit-form.html',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
    }
    textarea {
      min-height: 64px;
    }
  `,
})
export class CommitForm {
  readonly stagedCount = input.required<number>();
  private readonly actions = inject(SourceControlActions);
  protected readonly message = signal('');
  protected readonly committing = signal(false);

  protected canCommit(): boolean {
    return this.message().trim() !== '' && this.stagedCount() > 0;
  }

  protected async commit(): Promise<void> {
    if (!this.canCommit()) {
      return;
    }
    this.committing.set(true);
    if (await this.actions.commit(this.message())) {
      this.message.set('');
    }
    this.committing.set(false);
  }
}
