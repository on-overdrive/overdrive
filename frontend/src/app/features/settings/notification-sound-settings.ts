import { Component, computed, inject, signal } from '@angular/core';
import { Service as NotificationsService, type Sounds } from '@backend/features/notifications';
import { BUNDLED_SOUNDS, NotificationSounds } from '@core/notifications/notification-sounds';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { CustomSoundList } from './custom-sound-list';

interface Moment {
  key: keyof Sounds;
  label: string;
}

/** The notifications a sound can be chosen for, the agents' first. */
const MOMENT_GROUPS: { title: string; moments: Moment[] }[] = [
  {
    title: 'Agents',
    moments: [
      { key: 'question', label: 'A question' },
      { key: 'finished', label: 'A finished turn' },
      { key: 'failure', label: 'A failure' },
      { key: 'ssh', label: 'An SSH access request' },
    ],
  },
  {
    title: 'Builds and pull requests',
    moments: [
      { key: 'buildPassed', label: 'A passing build' },
      { key: 'buildFailed', label: 'A failing build' },
      { key: 'pullRequest', label: 'A change on a pull request' },
      { key: 'merged', label: 'An automatic merge' },
      { key: 'script', label: 'A failing script' },
    ],
  },
];

/** The option of the menus that imports a sound file instead of choosing one. */
const IMPORT_OPTION = '+import';

/** The sound of each kind of notification, with a way to hear it or bring one's own. */
@Component({
  selector: 'app-notification-sound-settings',
  imports: [TranslatePipe, IconButton, SelectMenu, CustomSoundList],
  template: `
    <h3 class="card-title">{{ 'Sounds' | t }}</h3>
    <div class="card">
      @for (group of groups; track group.title) {
        <p class="group-title">{{ group.title | t }}</p>
        @for (moment of group.moments; track moment.key) {
          <div class="row">
            <span class="row-label">{{ moment.label | t }}</span>
            <span class="control">
              <app-icon-button
                icon="play"
                label="Play the sound"
                [disabled]="!player.playable(sounds()[moment.key])"
                (pressed)="player.play(sounds()[moment.key])"
              />
              <app-select-menu
                [label]="moment.label | t"
                [options]="options()"
                [value]="sounds()[moment.key]"
                (valueChange)="choose(moment.key, $event)"
              />
            </span>
          </div>
        }
      }
      <app-custom-sound-list (removed)="reload()" />
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: block;
    }
    .group-title {
      margin: 0;
      padding: var(--space-5) var(--space-6) 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .row + .group-title {
      border-top: 1px solid var(--color-border);
    }
    .control {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
  `,
})
export class NotificationSoundSettings {
  protected readonly player = inject(NotificationSounds);
  private readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  protected readonly groups = MOMENT_GROUPS;
  protected readonly sounds = signal<Sounds>({
    question: 'system',
    finished: 'system',
    failure: 'system',
    script: 'system',
    ssh: 'system',
    buildPassed: 'system',
    buildFailed: 'system',
    pullRequest: 'system',
    merged: 'system',
  });
  protected readonly options = computed<SelectMenuOption<string>[]>(() => [
    ...[{ value: 'system', label: 'System sound' }, ...BUNDLED_SOUNDS].map((option) => ({
      value: option.value,
      label: this.i18n.t(option.label),
    })),
    // Imported sounds keep the name of their file.
    ...this.player.customSounds().map((sound) => ({ value: sound.value, label: sound.label })),
    { value: 'none', label: this.i18n.t('No sound') },
    { value: IMPORT_OPTION, label: this.i18n.t('Import a sound file…') },
  ]);

  constructor() {
    void this.reload();
  }

  protected async reload(): Promise<void> {
    if (inDesktopHost()) {
      this.sounds.set(await NotificationsService.Sounds());
    }
  }

  protected async choose(moment: keyof Sounds, sound: string): Promise<void> {
    if (sound === IMPORT_OPTION) {
      await this.importFor(moment);
      return;
    }
    const previous = this.sounds();
    this.sounds.set({ ...previous, [moment]: sound });
    this.player.play(sound);
    if (!inDesktopHost()) {
      return;
    }
    try {
      await NotificationsService.SetSound(moment, sound);
    } catch (error) {
      this.sounds.set(previous);
      this.toasts.showFailure(error);
    }
  }

  private async importFor(moment: keyof Sounds): Promise<void> {
    // The menu shows the import option as chosen until the sound is in.
    this.sounds.set({ ...this.sounds() });
    try {
      const sound = await this.player.importFile();
      if (sound) {
        await this.choose(moment, sound.value);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
