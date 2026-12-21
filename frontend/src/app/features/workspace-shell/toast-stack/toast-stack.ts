import { Component, inject } from '@angular/core';
import { ToastStore, type Toast } from '@core/notifications/toast-store';
import { Icon, type IconName } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const TONE_ICONS: Record<Toast['tone'], IconName> = {
  information: 'bell',
  success: 'check',
  warning: 'warning',
  error: 'close',
};

/** The short messages at the bottom of the window. */
@Component({
  selector: 'app-toast-stack',
  imports: [TranslatePipe, Icon],
  templateUrl: './toast-stack.html',
  styleUrl: './toast-stack.css',
})
export class ToastStack {
  protected readonly toasts = inject(ToastStore);
  protected readonly toneIcons = TONE_ICONS;
}
