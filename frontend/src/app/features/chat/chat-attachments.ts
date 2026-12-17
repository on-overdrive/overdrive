import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { Attachment } from './pasted-attachments';

/** The images pasted for the next message, each to show whole or remove. */
@Component({
  selector: 'app-chat-attachments',
  imports: [Icon, TranslatePipe],
  template: `
    @for (attachment of attachments(); track attachment.preview) {
      <div class="attachment" [class.saving]="!attachment.path">
        <button
          type="button"
          class="thumbnail"
          [attr.aria-label]="'Show the image' | t"
          (click)="previewed.emit(attachment.preview)"
        >
          <img [src]="attachment.preview" alt="" />
        </button>
        <button
          type="button"
          class="remove"
          [attr.title]="'Remove the image' | t"
          [attr.aria-label]="'Remove the image' | t"
          (click)="removed.emit(attachment)"
        >
          <app-icon name="close" [size]="10" />
        </button>
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
      padding: 0 var(--space-3) var(--space-2);
      cursor: default;
    }
    .attachment {
      position: relative;
    }
    .attachment.saving {
      opacity: 0.55;
    }
    .thumbnail {
      display: block;
      width: 64px;
      height: 64px;
      padding: 0;
      overflow: hidden;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-background);
      cursor: zoom-in;
    }
    .thumbnail img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    .remove {
      position: absolute;
      top: -6px;
      right: -6px;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 18px;
      height: 18px;
      padding: 0;
      border: 1px solid var(--color-border);
      border-radius: 50%;
      background: var(--color-surface);
      color: var(--color-text-muted);
      opacity: 0;
      cursor: pointer;
      transition: opacity 120ms ease;
    }
    .attachment:hover .remove,
    .remove:focus-visible {
      opacity: 1;
    }
    .remove:hover {
      color: var(--color-text-strong);
    }
  `,
})
export class ChatAttachments {
  readonly attachments = input.required<readonly Attachment[]>();
  /** An image to show whole. */
  readonly previewed = output<string>();
  readonly removed = output<Attachment>();
}
