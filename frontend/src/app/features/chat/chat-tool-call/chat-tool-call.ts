import { Component, computed, input, signal } from '@angular/core';
import type { ToolCall } from '@backend/features/conversations';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A tool the agent used: one line, opened to show its change or its output. */
@Component({
  selector: 'app-chat-tool-call',
  imports: [Icon, TranslatePipe],
  templateUrl: './chat-tool-call.html',
  styleUrl: './chat-tool-call.css',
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
