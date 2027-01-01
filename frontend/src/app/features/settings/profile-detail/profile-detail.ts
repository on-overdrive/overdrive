import {
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { ContextProfileSource, type ContextProfile } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Pause after the last key stroke before a profile is saved. */
const SAVE_DELAY_MILLISECONDS = 600;

const SOURCE_LABELS: Record<string, string> = {
  [ContextProfileSource.ContextProfileSourceBuiltIn]: 'Built-in',
  [ContextProfileSource.ContextProfileSourceUser]: 'Yours',
  [ContextProfileSource.ContextProfileSourcePlugin]: 'Plugin',
};

/**
 * A context profile: what it tells the agent and which files it points to.
 * The user's own profiles are edited in place; the others can be duplicated.
 */
@Component({
  selector: 'app-profile-detail',
  imports: [TranslatePipe, Icon, IconButton],
  templateUrl: './profile-detail.html',
  styleUrl: './profile-detail.css',
})
export class ProfileDetail {
  readonly profile = input.required<ContextProfile>();
  readonly duplicated = output<ContextProfile>();
  readonly deleted = output<void>();

  protected readonly store = inject(ContextProfilesStore);
  private readonly toasts = inject(ToastStore);
  protected readonly name = signal('');
  protected readonly description = signal('');
  protected readonly instructions = signal('');
  protected readonly files = signal<string[]>([]);
  protected readonly saved = signal(false);
  private timer: ReturnType<typeof setTimeout> | undefined;

  protected readonly editable = computed(
    () => this.profile().source === ContextProfileSource.ContextProfileSourceUser,
  );
  protected readonly sourceLabel = computed(
    () => SOURCE_LABELS[this.profile().source] ?? this.profile().source,
  );
  protected readonly isDefault = computed(
    () => this.store.defaultIdentifier() === this.profile().identifier,
  );

  constructor() {
    // Another profile chosen in the list fills the fields again.
    const identifier = computed(() => this.profile().identifier);
    effect(() => {
      identifier();
      untracked(() => {
        const profile = this.profile();
        this.name.set(profile.name);
        this.description.set(profile.description);
        this.instructions.set(profile.instructions);
        this.files.set([...(profile.files ?? [])]);
        this.saved.set(false);
      });
    });
  }

  protected edit(field: 'name' | 'description' | 'instructions', value: string): void {
    this[field].set(value);
    this.scheduleSave();
  }

  protected addFile(field: HTMLInputElement): void {
    const path = field.value.trim();
    if (path && !this.files().includes(path)) {
      this.files.update((files) => [...files, path]);
      this.scheduleSave();
    }
    field.value = '';
  }

  protected removeFile(path: string): void {
    this.files.update((files) => files.filter((file) => file !== path));
    this.scheduleSave();
  }

  protected toggleDefault(enabled: boolean): void {
    this.store.setDefault(enabled ? this.profile().identifier : '');
  }

  protected duplicate(): void {
    this.duplicated.emit({
      ...this.profile(),
      identifier: '',
      name: `${this.profile().name} (copy)`,
      source: ContextProfileSource.ContextProfileSourceUser,
    });
  }

  protected async remove(): Promise<void> {
    try {
      await this.store.remove(this.profile().identifier);
      this.deleted.emit();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private scheduleSave(): void {
    this.saved.set(false);
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.save(), SAVE_DELAY_MILLISECONDS);
  }

  private async save(): Promise<void> {
    if (this.name().trim() === '') {
      return;
    }
    try {
      await this.store.save({
        ...this.profile(),
        name: this.name().trim(),
        description: this.description().trim(),
        instructions: this.instructions(),
        files: this.files(),
      });
      this.saved.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
