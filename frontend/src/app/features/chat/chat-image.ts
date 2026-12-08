import { Component, effect, input, signal } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ImagePreview } from './image-preview';

/** The images read lately, by reference, so the chat reads each one once. */
const loadedImages = new Map<string, Promise<string>>();
const KEPT_IMAGES = 60;

function loadImage(taskId: string, terminalId: string, reference: string): Promise<string> {
  const key = `${terminalId}:${reference}`;
  let image = loadedImages.get(key);
  if (!image) {
    image = ConversationsService.Image(taskId, terminalId, reference);
    image.catch(() => loadedImages.delete(key));
    loadedImages.set(key, image);
    if (loadedImages.size > KEPT_IMAGES) {
      loadedImages.delete(loadedImages.keys().next().value!);
    }
  }
  return image;
}

/** An image the user sent, as a thumbnail that opens whole. */
@Component({
  selector: 'app-chat-image',
  imports: [TranslatePipe, ImagePreview],
  template: `
    @if (source(); as source) {
      <button type="button" class="thumbnail" (click)="open.set(true)">
        <img [src]="source" [alt]="'Image' | t" />
      </button>
      @if (open()) {
        <app-image-preview [source]="source" (closed)="open.set(false)" />
      }
    } @else {
      <span class="thumbnail placeholder" [class.missing]="missing()">
        {{ (missing() ? 'Image unavailable' : '') | t }}
      </span>
    }
  `,
  styles: `
    .thumbnail {
      display: block;
      width: 96px;
      height: 72px;
      padding: 0;
      overflow: hidden;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      cursor: zoom-in;
    }
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    .placeholder {
      display: flex;
      align-items: center;
      justify-content: center;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-align: center;
      cursor: default;
    }
    .placeholder:not(.missing) {
      animation: pulse 1.2s ease-in-out infinite;
    }
    @keyframes pulse {
      50% {
        opacity: 0.5;
      }
    }
  `,
})
export class ChatImage {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly reference = input.required<string>();

  protected readonly source = signal('');
  protected readonly missing = signal(false);
  protected readonly open = signal(false);

  constructor() {
    effect(() => {
      const [taskId, terminalId, reference] = [this.taskId(), this.terminalId(), this.reference()];
      if (!inDesktopHost()) {
        return;
      }
      loadImage(taskId, terminalId, reference).then(
        (source) => this.source.set(source),
        () => this.missing.set(true),
      );
    });
  }
}
