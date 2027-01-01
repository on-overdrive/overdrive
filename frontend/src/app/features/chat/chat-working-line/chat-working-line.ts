import { Component, input } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The line under the messages that tells the agent is at work, or compacts its conversation. */
@Component({
  selector: 'app-chat-working-line',
  imports: [TranslatePipe],
  templateUrl: './chat-working-line.html',
  styleUrl: './chat-working-line.css',
})
export class ChatWorkingLine {
  /** The agent sums its conversation up, rather than working on a message. */
  readonly compacting = input(false);
  /** The name the agent goes by, such as the name of a bot; empty for the agent. */
  readonly speakerName = input('');
  /** What the agent does now, shown where its tools are hidden; empty for nothing. */
  readonly activity = input('');
}
