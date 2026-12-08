import { Component, computed, input, signal } from '@angular/core';
import type { ToolCall } from '@backend/features/conversations';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A tool the agent used: one line, opened to show its change or its output. */
@Component({
  selector: 'app-chat-tool-call',
  imports: [Icon, TranslatePipe],
  template: `
    <button
      type="button"
      class="line"
      [class.failed]="tool().failed"
      [attr.aria-expanded]="open()"
      (click)="open.set(!open())"
    >
      <app-icon [name]="open() ? 'chevronDown' : 'chevronRight'" [size]="11" />
      @if (!tool().done) {
        <span class="state running" [attr.title]="'Running' | t"></span>
      } @else if (tool().failed) {
        <app-icon class="state" name="failed" [size]="12" />
      } @else {
        <app-icon class="state" name="check" [size]="12" />
      }
      <span class="name">{{ tool().name }}</span>
      <span class="summary monospace">{{ tool().summary }}</span>
    </button>
    @if (open()) {
      <div class="details">
        @if (diffLines().length > 0) {
          <pre
            class="diff"
          >@for (line of diffLines(); track $index) {<span [class]="line.kind">{{ line.text }}</span>
}</pre>
        } @else if (tool().input) {
          <pre>{{ tool().input }}</pre>
        }
        @if (tool().output) {
          <pre class="output">{{ tool().output }}</pre>
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: block;
    }
    .line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      width: 100%;
      min-width: 0;
      padding: var(--space-2) var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      text-align: left;
      cursor: pointer;
    }
    .line:hover {
      background: var(--color-hover);
    }
    .state {
      flex: none;
      color: var(--color-success);
    }
    .failed .state {
      color: var(--color-danger);
    }
    .running {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-info);
      animation: pulse 1.2s ease-in-out infinite;
    }
    @keyframes pulse {
      50% {
        opacity: 0.3;
      }
    }
    .name {
      flex: none;
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .summary {
      min-width: 0;
      overflow: hidden;
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .details {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      margin: var(--space-2) 0 var(--space-3) var(--space-7);
    }
    pre {
      max-height: 320px;
      margin: 0;
      padding: var(--space-3) var(--space-4);
      overflow: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-window);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      line-height: 1.5;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    .output {
      color: var(--color-text-muted);
    }
    .added {
      color: var(--color-success);
    }
    .removed {
      color: var(--color-danger);
    }
    .context {
      color: var(--color-text-subtle);
    }
  `,
})
export class ChatToolCall {
  readonly tool = input.required<ToolCall>();
  protected readonly open = signal(false);
  protected readonly diffLines = computed(() =>
    (this.tool().diff || '')
      .split('\n')
      .filter((line) => line !== '')
      .map((line) => ({
        text: line,
        kind: line.startsWith('+') ? 'added' : line.startsWith('-') ? 'removed' : 'context',
      })),
  );
}
