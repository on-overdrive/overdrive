import { Component, ElementRef, inject, input, signal } from '@angular/core';
import type { BackgroundShell } from '@backend/domain';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatBackgroundShell } from './chat-background-shell';

/**
 * The commands the agent runs in the background, such as a development
 * server: a pill counting them that opens their list above it, where each one
 * shows what it prints, and stops.
 */
@Component({
  selector: 'app-chat-background-shells',
  imports: [ChatBackgroundShell, Icon, TranslatePipe],
  host: { '(document:pointerdown)': 'closeOutside($event)', '(keydown.escape)': 'open.set(false)' },
  template: `
    @if (open()) {
      <ul class="panel" [attr.aria-label]="'Background shells' | t">
        @for (shell of shells(); track shell.id) {
          <li><app-chat-background-shell [terminalId]="terminalId()" [shell]="shell" /></li>
        }
      </ul>
    }
    <button
      type="button"
      class="pill"
      [class.active]="open()"
      [attr.aria-expanded]="open()"
      (click)="open.set(!open())"
    >
      <app-icon name="terminal" [size]="13" />
      {{
        (shells().length === 1 ? '1 shell in the background' : '{count} shells in the background')
          | t: { count: shells().length }
      }}
    </button>
  `,
  styles: `
    :host {
      position: relative;
      display: inline-flex;
    }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      height: 30px;
      padding: 0 var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: 999px;
      background: var(--color-surface);
      color: var(--color-info);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .pill:hover,
    .pill.active {
      border-color: var(--color-border-strong);
    }
    .panel {
      position: absolute;
      bottom: calc(100% + var(--space-3));
      left: 0;
      z-index: 2;
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      width: min(520px, 80vw);
      max-height: min(480px, 55vh);
      margin: 0;
      padding: var(--space-3);
      overflow-y: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      box-shadow: var(--shadow-raised);
      list-style: none;
    }
  `,
})
export class ChatBackgroundShells {
  readonly terminalId = input.required<string>();
  readonly shells = input.required<BackgroundShell[]>();
  protected readonly open = signal(false);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  protected closeOutside(event: PointerEvent): void {
    if (!this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }
}
