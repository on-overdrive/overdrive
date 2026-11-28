import { Component, inject, input, signal } from '@angular/core';
import { SourceControlActions } from './source-control-actions';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The commit message and the commit button; Mod+Enter commits. */
@Component({
  selector: 'app-commit-form',
  imports: [TranslatePipe],
  template: `
    <textarea
      class="text-area"
      [placeholder]="'Commit message' | t"
      rows="3"
      [value]="message()"
      (input)="message.set($any($event.target).value)"
      (keydown.meta.enter)="commit()"
      (keydown.control.enter)="commit()"
    ></textarea>
    <button
      type="button"
      class="button primary"
      [disabled]="!canCommit() || committing()"
      (click)="commit()"
    >
      {{
        (stagedCount() === 1 ? 'Commit 1 file' : 'Commit {count} files')
          | t: { count: stagedCount() }
      }}
    </button>
  `,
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
