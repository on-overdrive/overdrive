import { Component, inject, output } from '@angular/core';
import type { CustomSound } from '@backend/features/notifications';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { NotificationSounds } from '@core/notifications/notification-sounds';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The sounds the user imported, each with a way to hear it and to delete it. */
@Component({
  selector: 'app-custom-sound-list',
  imports: [TranslatePipe, IconButton],
  templateUrl: './custom-sound-list.html',
  styleUrls: ['../settings-card.css', './custom-sound-list.css'],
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
      message: 'The notifications playing it go back to the system sound',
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
