import { Component, input, output, signal } from '@angular/core';

/** The task title, renamed in place after a double click. */
@Component({
  selector: 'app-task-title-editor',
  template: `
    @if (editing()) {
      <input
        class="text-input"
        autofocus
        [value]="title()"
        (keydown.enter)="commit($any($event.target).value)"
        (keydown.escape)="editing.set(false)"
        (blur)="commit($any($event.target).value)"
      />
    } @else {
      <h1 (dblclick)="editing.set(true)" title="Double click to rename">{{ title() }}</h1>
    }
  `,
  styles: `
    h1 {
      margin: 0;
      overflow: hidden;
      color: var(--color-text-strong);
      font-size: var(--text-lg);
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    input {
      font-size: var(--text-md);
    }
  `,
})
export class TaskTitleEditor {
  readonly title = input.required<string>();
  readonly renamed = output<string>();
  protected readonly editing = signal(false);

  protected commit(value: string): void {
    if (!this.editing()) {
      return;
    }
    this.editing.set(false);
    const trimmed = value.trim();
    if (trimmed && trimmed !== this.title()) {
      this.renamed.emit(trimmed);
    }
  }
}
