import { Component, computed, inject, input, signal } from '@angular/core';
import { Service as NotificationsService, type Sounds } from '@backend/features/notifications';
import { BUNDLED_SOUNDS, NotificationSounds } from '@core/notifications/notification-sounds';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import type { SelectMenuOption } from '@shared/select-menu/select-menu';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { CustomSoundList } from '../custom-sound-list/custom-sound-list';
import { NotificationSoundPicker } from '../notification-sound-picker/notification-sound-picker';

interface Kind {
  /** The name the backend gives it. */
  key: string;
  label: string;
  hint: string;
  /** Its sound, or one for each of its outcomes. */
  sound?: keyof Sounds;
  outcomes?: { sound: keyof Sounds; label: string }[];
}

/** The kinds of notification in the order shown, the agents' first. */
const KIND_GROUPS: { title: string; kinds: Kind[] }[] = [
  {
    title: 'Agents',
    kinds: [
      {
        key: 'question',
        label: 'Questions',
        hint: 'An agent waits for your answer',
        sound: 'question',
      },
      {
        key: 'finished',
        label: 'Finished turns',
        hint: 'An agent finished its turn',
        sound: 'finished',
      },
      {
        key: 'failure',
        label: 'Agent failures',
        hint: 'An agent stopped with an error',
        sound: 'failure',
      },
      {
        key: 'ssh',
        label: 'SSH requests',
        hint: 'An agent asks to use an SSH connection',
        sound: 'ssh',
      },
    ],
  },
  {
    title: 'Builds and pull requests',
    kinds: [
      {
        key: 'build',
        label: 'Builds',
        hint: 'A build of a branch ended',
        outcomes: [
          { sound: 'buildPassed', label: 'A passing build' },
          { sound: 'buildFailed', label: 'A failing build' },
        ],
      },
      {
        key: 'pullRequest',
        label: 'Pull requests',
        hint: 'A pull request of the board changed',
        sound: 'pullRequest',
      },
      {
        key: 'merged',
        label: 'Automatic merges',
        hint: 'A pull request was merged for you',
        sound: 'merged',
      },
      {
        key: 'script',
        label: 'Failed scripts',
        hint: 'A script exited with an error',
        sound: 'script',
      },
    ],
  },
  {
    title: 'Usage',
    kinds: [
      {
        key: 'usage',
        label: 'Heavy token usage',
        hint: 'Claude Code may reach its 5-hour or weekly limit before the reset, with the conversations responsible.',
        sound: 'usage',
      },
    ],
  },
];

/** The option of the menus that imports a sound file instead of choosing one. */
const IMPORT_OPTION = '+import';

/**
 * The switch and the sound of each kind of notification. A kind turned off is
 * neither shown, nor played, nor kept under the bell.
 */
@Component({
  selector: 'app-notification-kind-settings',
  imports: [TranslatePipe, NotificationSoundPicker, CustomSoundList],
  templateUrl: './notification-kind-settings.html',
  styleUrls: ['../settings-card.css', './notification-kind-settings.css'],
})
export class NotificationKindSettings {
  /** Whether notifications are on at all; the switches wait for it otherwise. */
  readonly active = input(true);
  private readonly player = inject(NotificationSounds);
  private readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  protected readonly groups = KIND_GROUPS;
  protected readonly enabled = signal<Record<string, boolean | undefined>>({});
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
    usage: 'system',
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
    if (inDesktopHost()) {
      void NotificationsService.Kinds().then((kinds) => this.enabled.set(kinds ?? {}));
    }
  }

  protected isOn(kind: string): boolean {
    return this.active() && (this.enabled()[kind] ?? true);
  }

  protected async change(kind: string, enabled: boolean): Promise<void> {
    const previous = this.enabled();
    this.enabled.set({ ...previous, [kind]: enabled });
    if (!inDesktopHost()) {
      return;
    }
    try {
      await NotificationsService.SetKindEnabled(kind, enabled);
    } catch (error) {
      this.enabled.set(previous);
      this.toasts.showFailure(error);
    }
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
