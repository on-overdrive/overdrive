import { Component, ElementRef, inject, input, signal } from '@angular/core';
import type { BackgroundShell } from '@backend/domain';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatBackgroundShell } from '../chat-background-shell/chat-background-shell';

/**
 * The commands the agent runs in the background, such as a development
 * server: a pill counting them that opens their list above it, where each one
 * shows what it prints, and stops.
 */
@Component({
  selector: 'app-chat-background-shells',
  imports: [ChatBackgroundShell, Icon, TranslatePipe],
  host: {
    '(document:pointerdown)': 'closeOutside($event)',
    '(document:keydown.escape)': 'closeOnEscape($event)',
  },
  templateUrl: './chat-background-shells.html',
  styleUrl: './chat-background-shells.css',
})
export class ChatBackgroundShells {
  readonly terminalId = input.required<string>();
  readonly shells = input.required<BackgroundShell[]>();
  protected readonly open = signal(false);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  /** Escape closes the list alone, wherever the focus is: a click may not give it to the pill. */
  protected closeOnEscape(event: Event): void {
    if (this.open() && !event.defaultPrevented) {
      event.preventDefault();
      this.open.set(false);
    }
  }

  protected closeOutside(event: PointerEvent): void {
    if (!this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }
}
