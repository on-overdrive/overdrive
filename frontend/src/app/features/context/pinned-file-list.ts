import { Component, model, signal } from '@angular/core';
import { IconButton } from '@shared/icon-button';

/** The files the agent should read first, relative to the worktree. */
@Component({
  selector: 'app-pinned-file-list',
  imports: [IconButton],
  template: `
    <span class="field-label">Files to read first</span>
    <ul>
      @for (file of files(); track file) {
        <li>
          <span class="monospace">{{ file }}</span>
          <app-icon-button icon="close" label="Unpin" [size]="12" (pressed)="remove(file)" />
        </li>
      }
    </ul>
    <form (submit)="$event.preventDefault(); add()">
      <input
        class="text-input monospace"
        placeholder="docs/architecture.md"
        [value]="draft()"
        (input)="draft.set($any($event.target).value)"
      />
      <button type="submit" class="button small" [disabled]="!draft().trim()">Pin</button>
    </form>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    ul {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      margin: 0;
      padding: 0;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 0 var(--space-2) 0 var(--space-4);
      border-radius: var(--radius-sm);
      background: var(--color-background);
    }
    form {
      display: flex;
      gap: var(--space-3);
    }
  `,
})
export class PinnedFileList {
  readonly files = model.required<string[]>();
  protected readonly draft = signal('');

  protected add(): void {
    const file = this.draft().trim();
    if (file && !this.files().includes(file)) {
      this.files.set([...this.files(), file]);
    }
    this.draft.set('');
  }

  protected remove(file: string): void {
    this.files.set(this.files().filter((existing) => existing !== file));
  }
}
