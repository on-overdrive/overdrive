import { Component, computed, inject, signal } from '@angular/core';
import { Service as NotificationsService, type Sounds } from '@backend/features/notifications';
import { BUNDLED_SOUNDS, NotificationSounds } from '@core/notifications/notification-sounds';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const MOMENTS: { key: keyof Sounds; label: string }[] = [
  { key: 'question', label: 'A question' },
  { key: 'finished', label: 'A finished turn' },
  { key: 'failure', label: 'A failure' },
];

/** The sound of each kind of notification, with a way to hear it. */
@Component({
  selector: 'app-notification-sound-settings',
  imports: [TranslatePipe, IconButton, SelectMenu],
  template: `
    <h3 class="card-title">{{ 'Sounds' | t }}</h3>
    <div class="card">
      @for (moment of moments; track moment.key) {
        <div class="row">
          <span class="row-label">{{ moment.label | t }}</span>
          <span class="control">
            <app-icon-button
              icon="play"
              label="Play the sound"
              [disabled]="!bundled(sounds()[moment.key])"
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
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: block;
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
  protected readonly moments = MOMENTS;
  protected readonly sounds = signal<Sounds>({
    question: 'system',
    finished: 'system',
    failure: 'system',
  });
  protected readonly options = computed<SelectMenuOption<string>[]>(() =>
    [
      { value: 'system', label: 'System sound' },
      ...BUNDLED_SOUNDS,
      { value: 'none', label: 'No sound' },
    ].map((option) => ({ value: option.value, label: this.i18n.t(option.label) })),
  );

  constructor() {
    if (inDesktopHost()) {
      void NotificationsService.Sounds().then((sounds) => this.sounds.set(sounds));
    }
  }

  protected bundled(sound: string): boolean {
    return BUNDLED_SOUNDS.some((candidate) => candidate.value === sound);
  }

  protected async choose(moment: keyof Sounds, sound: string): Promise<void> {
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
}
