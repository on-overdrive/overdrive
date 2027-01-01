import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { Attachment } from '../pasted-attachments';

/** The images pasted for the next message, each to show whole or remove. */
@Component({
  selector: 'app-chat-attachments',
  imports: [Icon, TranslatePipe],
  templateUrl: './chat-attachments.html',
  styleUrl: './chat-attachments.css',
})
export class ChatAttachments {
  readonly attachments = input.required<readonly Attachment[]>();
  /** An image to show whole. */
  readonly previewed = output<string>();
  readonly removed = output<Attachment>();
}
