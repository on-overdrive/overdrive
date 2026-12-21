import { Component, computed, inject, signal } from '@angular/core';
import { ContextProfileSource, type ContextProfile } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { Icon } from '@shared/icon/icon';
import { ProfileDetail } from '../profile-detail/profile-detail';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const GROUPS: { source: ContextProfileSource; label: string }[] = [
  { source: ContextProfileSource.ContextProfileSourceUser, label: 'Yours' },
  { source: ContextProfileSource.ContextProfileSourceBuiltIn, label: 'Built-in' },
  { source: ContextProfileSource.ContextProfileSourcePlugin, label: 'From plugins' },
];

/** The context profiles, in a list, and the one chosen in detail. */
@Component({
  selector: 'app-profile-settings',
  imports: [TranslatePipe, Icon, ProfileDetail],
  templateUrl: './profile-settings.html',
  styleUrl: './profile-settings.css',
})
export class ProfileSettings {
  protected readonly store = inject(ContextProfilesStore);
  private readonly toasts = inject(ToastStore);
  protected readonly selectedId = signal('');

  protected readonly groups = computed(() =>
    GROUPS.map((group) => ({
      ...group,
      profiles: this.store.profiles().filter((profile) => profile.source === group.source),
    })).filter((group) => group.profiles.length > 0),
  );
  protected readonly selected = computed(() => {
    const profiles = this.store.profiles();
    return (
      profiles.find((profile) => profile.identifier === this.selectedId()) ??
      this.groups()[0]?.profiles[0]
    );
  });

  protected create(): Promise<void> {
    return this.add({
      identifier: '',
      name: 'New profile',
      description: '',
      instructions: '',
      files: [],
      source: ContextProfileSource.ContextProfileSourceUser,
    });
  }

  protected async add(profile: ContextProfile): Promise<void> {
    try {
      const saved = await this.store.save(profile);
      this.selectedId.set(saved.identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
