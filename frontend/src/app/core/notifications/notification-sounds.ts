import { Injectable, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import type { NotificationSoundEvent } from '@backend/domain';
import { Service as NotificationsService, type CustomSound } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The sounds shipped in `public/sounds`, as the backend names them. */
export const BUNDLED_SOUNDS = [
  { value: 'deep-chime', label: 'Deep chime' },
  { value: 'chime', label: 'Chime' },
  { value: 'bright', label: 'Bright' },
  { value: 'beep', label: 'Beep' },
  { value: 'success', label: 'Success' },
  { value: 'warning', label: 'Warning' },
];

/** Starts the value of a sound the user imported, such as "custom:ding.mp3". */
export const CUSTOM_SOUND_PREFIX = 'custom:';

/** The audio files a sound can be imported from. */
const IMPORTABLE_PATTERN = '*.mp3;*.wav;*.ogg;*.m4a;*.aac;*.flac';

/**
 * Plays the sound the backend asks for along with a notification, and keeps
 * the sounds the user imported.
 */
@Injectable({ providedIn: 'root' })
export class NotificationSounds {
  /** The imported sounds, by name. */
  readonly customSounds = signal<CustomSound[]>([]);
  /** Imported sounds already read, as data URLs, by value. */
  private readonly loaded = new Map<string, Promise<string>>();

  constructor() {
    onRuntimeEvent<NotificationSoundEvent>('notification:sound', (event) => this.play(event.sound));
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.customSounds.set((await NotificationsService.CustomSounds()) ?? []);
    }
  }

  /** Whether a sound is a file the window plays: the system sound and silence are not. */
  playable(sound: string): boolean {
    return (
      BUNDLED_SOUNDS.some((bundled) => bundled.value === sound) ||
      this.customSounds().some((custom) => custom.value === sound)
    );
  }

  /** Plays a bundled or imported sound. A sound that cannot play disturbs nothing else. */
  play(sound: string): void {
    if (BUNDLED_SOUNDS.some((bundled) => bundled.value === sound)) {
      void new Audio(`sounds/${sound}.mp3`).play().catch(() => undefined);
    } else if (sound.startsWith(CUSTOM_SOUND_PREFIX) && inDesktopHost()) {
      void this.dataOf(sound)
        .then((data) => new Audio(data).play())
        .catch(() => this.loaded.delete(sound));
    }
  }

  /** Asks for an audio file and imports it; nothing when the user cancels. */
  async importFile(): Promise<CustomSound | undefined> {
    const path = await Dialogs.OpenFile({
      Title: 'Choose a sound',
      CanChooseFiles: true,
      CanChooseDirectories: false,
      ButtonText: 'Import',
      Filters: [{ DisplayName: 'Audio files', Pattern: IMPORTABLE_PATTERN }],
    });
    if (!path || Array.isArray(path)) {
      return undefined;
    }
    const sound = await NotificationsService.ImportSound(path);
    await this.refresh();
    return sound;
  }

  async remove(sound: string): Promise<void> {
    await NotificationsService.RemoveCustomSound(sound);
    this.loaded.delete(sound);
    await this.refresh();
  }

  private dataOf(sound: string): Promise<string> {
    let data = this.loaded.get(sound);
    if (!data) {
      data = NotificationsService.CustomSoundData(sound);
      this.loaded.set(sound, data);
    }
    return data;
  }
}
