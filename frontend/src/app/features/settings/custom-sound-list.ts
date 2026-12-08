import { Component, inject, output } from '@angular/core';
import type { CustomSound } from '@backend/features/notifications';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { NotificationSounds } from '@core/notifications/notification-sounds';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The sounds the user imported, each with a way to hear it and to delete it. */
@Component({
  selector: 'app-custom-sound-list',
  imports: [TranslatePipe, IconButton],
  template: `
    @if (player.customSounds().length > 0) {
      <div class="row stacked">
        <span class="row-text">
          <span class="row-label">{{ 'Imported sounds' | t }}</span>
          <span class="row-hint">{{ 'Choose them in the menus above.' | t }}</span>
        </span>
        <ul>
          @for (sound of player.customSounds(); track sound.value) {
            <li>
              <span class="name">{{ sound.label }}</span>
              <app-icon-button
                icon="play"
                label="Play the sound"
                [size]="14"
                (pressed)="player.play(sound.value)"
              />
              <app-icon-button
                icon="trash"
                label="Delete the sound"
                tone="danger"
                [size]="14"
                (pressed)="remove(sound)"
              />
            </li>
          }
        </ul>
      </div>
    }
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: contents;
    }
    ul {
      display: flex;
      flex-direction: column;
      margin: 0;
      padding: 0;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
    .name {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      color: var(--color-text);
      font-size: var(--text-sm);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class CustomSoundList {
  /** Emitted once a sound is deleted, as the moments playing it changed. */
  readonly removed = output();
  protected readonly player = inject(NotificationSounds);
  private readonly confirmation = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected async remove(sound: CustomSound): Promise<void> {
    const confirmed = await this.confirmation.ask({
      title: this.i18n.t('Delete {name}?', { name: sound.label }),
      message: 'The notifications playing it go back to the system sound.',
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.player.remove(sound.value);
      this.removed.emit();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
