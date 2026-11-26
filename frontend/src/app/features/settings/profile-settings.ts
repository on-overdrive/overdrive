import { Component, inject, signal } from '@angular/core';
import { ContextProfileSource, type ContextProfile } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { IconButton } from '@shared/icon-button';
import { ProfileEditor } from './profile-editor';

const SOURCE_LABELS: Record<string, string> = {
  [ContextProfileSource.ContextProfileSourceBuiltIn]: 'built-in',
  [ContextProfileSource.ContextProfileSourceUser]: 'yours',
  [ContextProfileSource.ContextProfileSourcePlugin]: 'plugin',
};

/** Lists the context profiles and edits the user's own. */
@Component({
  selector: 'app-profile-settings',
  imports: [IconButton, ProfileEditor],
  template: `
    <h3>Context profiles</h3>
    <p class="muted">
      A profile gives an agent instructions and files to read when its task starts.
    </p>
    @if (editing(); as profile) {
      <app-profile-editor
        [profile]="profile.identifier ? profile : undefined"
        (saved)="save($event)"
        (cancelled)="editing.set(undefined)"
      />
    } @else {
      <ul>
        @for (profile of store.profiles(); track profile.identifier) {
          <li>
            <span class="text">
              <span class="name"
                >{{ profile.name }} <span class="source">{{ sourceLabel(profile) }}</span></span
              >
              <span class="muted">{{ profile.description }}</span>
            </span>
            @if (profile.source === 'user') {
              <app-icon-button icon="edit" label="Edit" (pressed)="editing.set(profile)" />
              <app-icon-button
                icon="trash"
                label="Delete"
                tone="danger"
                (pressed)="remove(profile)"
              />
            }
          </li>
        }
      </ul>
      <button type="button" class="button" (click)="startNew()">New profile</button>
    }
  `,
  styleUrl: './settings-section.css',
  styles: `
    ul {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      margin: 0;
      padding: 0;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-3);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
    }
    .name {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .source {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 400;
    }
    button.button {
      align-self: flex-start;
    }
  `,
})
export class ProfileSettings {
  protected readonly store = inject(ContextProfilesStore);
  private readonly toasts = inject(ToastStore);
  protected readonly editing = signal<ContextProfile | undefined>(undefined);

  protected sourceLabel(profile: ContextProfile): string {
    return SOURCE_LABELS[profile.source] ?? profile.source;
  }

  protected startNew(): void {
    this.editing.set({
      identifier: '',
      name: '',
      description: '',
      instructions: '',
      files: [],
      source: ContextProfileSource.ContextProfileSourceUser,
    });
  }

  protected async save(profile: ContextProfile): Promise<void> {
    try {
      await this.store.save(profile);
      this.editing.set(undefined);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async remove(profile: ContextProfile): Promise<void> {
    try {
      await this.store.remove(profile.identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
