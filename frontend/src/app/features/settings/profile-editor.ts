import { Component, input, output, signal } from '@angular/core';
import { ContextProfileSource, type ContextProfile } from '@backend/domain';

/** Edits a user context profile. */
@Component({
  selector: 'app-profile-editor',
  template: `
    <form (submit)="$event.preventDefault(); submit()">
      <label class="field">
        <span class="field-label">Name</span>
        <input class="text-input" [value]="name()" (input)="name.set($any($event.target).value)" />
      </label>
      <label class="field">
        <span class="field-label">Description</span>
        <input
          class="text-input"
          [value]="description()"
          (input)="description.set($any($event.target).value)"
        />
      </label>
      <label class="field">
        <span class="field-label">Instructions</span>
        <textarea
          class="text-area"
          rows="6"
          [value]="instructions()"
          (input)="instructions.set($any($event.target).value)"
        ></textarea>
      </label>
      <label class="field">
        <span class="field-label">Files to read first, one per line</span>
        <textarea
          class="text-area monospace"
          rows="3"
          [value]="files()"
          (input)="files.set($any($event.target).value)"
        ></textarea>
      </label>
      <div class="actions">
        <button type="button" class="button" (click)="cancelled.emit()">Cancel</button>
        <button type="submit" class="button primary" [disabled]="!name().trim()">Save</button>
      </div>
    </form>
  `,
  styles: `
    form {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
    }
    .actions {
      display: flex;
      justify-content: flex-end;
      gap: var(--space-4);
    }
  `,
})
export class ProfileEditor {
  readonly profile = input<ContextProfile | undefined>(undefined);
  readonly saved = output<ContextProfile>();
  readonly cancelled = output<void>();

  protected readonly name = signal('');
  protected readonly description = signal('');
  protected readonly instructions = signal('');
  protected readonly files = signal('');

  ngOnInit(): void {
    const profile = this.profile();
    this.name.set(profile?.name ?? '');
    this.description.set(profile?.description ?? '');
    this.instructions.set(profile?.instructions ?? '');
    this.files.set((profile?.files ?? []).join('\n'));
  }

  protected submit(): void {
    this.saved.emit({
      identifier: this.profile()?.identifier ?? '',
      name: this.name().trim(),
      description: this.description().trim(),
      instructions: this.instructions(),
      files: this.files()
        .split('\n')
        .map((file) => file.trim())
        .filter(Boolean),
      source: ContextProfileSource.ContextProfileSourceUser,
    });
  }
}
