import { Injectable } from '@angular/core';
import type { NotificationSoundEvent } from '@backend/domain';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The sounds shipped in `public/sounds`, as the backend names them. */
export const BUNDLED_SOUNDS = [
  { value: 'deep-chime', label: 'Deep chime' },
  { value: 'chime', label: 'Chime' },
  { value: 'bright', label: 'Bright' },
  { value: 'beep', label: 'Beep' },
];

/** Plays the sound the backend asks for along with a notification. */
@Injectable({ providedIn: 'root' })
export class NotificationSounds {
  constructor() {
    onRuntimeEvent<NotificationSoundEvent>('notification:sound', (event) => this.play(event.sound));
  }

  /** Plays a bundled sound; the system sound and silence are not files. */
  play(sound: string): void {
    if (BUNDLED_SOUNDS.some((bundled) => bundled.value === sound)) {
      // A sound that cannot play must not disturb anything else.
      void new Audio(`sounds/${sound}.mp3`).play().catch(() => undefined);
    }
  }
}
