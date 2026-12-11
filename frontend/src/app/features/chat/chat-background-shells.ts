import { Component, ElementRef, inject, input, signal } from '@angular/core';
import type { BackgroundShell } from '@backend/domain';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The commands the agent runs in the background, such as a development
 * server: a pill counting them that opens their list above it.
 */
@Component({
  selector: 'app-chat-background-shells',
  imports: [Icon, TranslatePipe],
  host: { '(document:pointerdown)': 'closeOutside($event)', '(keydown.escape)': 'open.set(false)' },
  template: `
    @if (open()) {
      <ul class="panel" [attr.aria-label]="'Background shells' | t">
        @for (shell of shells(); track shell.id) {
          <li>
            <span class="live"></span>
            <span class="command">{{ shell.command }}</span>
            <span class="identifier monospace">{{ shell.id }}</span>
          </li>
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
      width: max-content;
      max-width: min(520px, 80vw);
      margin: 0;
      padding: var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      box-shadow: var(--shadow-raised);
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-2) var(--space-3);
      font-size: var(--text-sm);
    }
    .live {
      flex: none;
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-info);
      animation: pulse 1.6s ease-in-out infinite;
    }
    .command {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .identifier {
      margin-left: auto;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    @keyframes pulse {
      50% {
        opacity: 0.35;
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .live {
        animation: none;
      }
    }
  `,
})
export class ChatBackgroundShells {
  readonly shells = input.required<BackgroundShell[]>();
  protected readonly open = signal(false);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  protected closeOutside(event: PointerEvent): void {
    if (!this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }
}
