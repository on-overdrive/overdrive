import { Component, computed, input, model } from '@angular/core';
import type { ContextProfile } from '@backend/domain';

/** Chooses the context profile of a task; empty means none. */
@Component({
  selector: 'app-context-profile-picker',
  template: `
    <label class="field">
      <span class="field-label">Context profile</span>
      <select
        class="select-input"
        [value]="value()"
        (change)="value.set($any($event.target).value)"
      >
        <option value="">None</option>
        @for (profile of profiles(); track profile.identifier) {
          <option [value]="profile.identifier">{{ profile.name }}</option>
        }
      </select>
      @if (description()) {
        <span class="field-hint">{{ description() }}</span>
      }
    </label>
  `,
})
export class ContextProfilePicker {
  readonly profiles = input.required<ContextProfile[]>();
  readonly value = model.required<string>();
  protected readonly description = computed(
    () => this.profiles().find((profile) => profile.identifier === this.value())?.description ?? '',
  );
}
