import { Component, effect, input, signal } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { Service as TerminalsService } from '@backend/features/terminals';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ImagePreview } from '@shared/image-preview/image-preview';

/** The images read lately, by reference, so the chat reads each one once. */
const loadedImages = new Map<string, Promise<string>>();
const KEPT_IMAGES = 60;

function loadImage(key: string, read: () => Promise<string>): Promise<string> {
  let image = loadedImages.get(key);
  if (!image) {
    image = read();
    image.catch(() => loadedImages.delete(key));
    loadedImages.set(key, image);
    if (loadedImages.size > KEPT_IMAGES) {
      loadedImages.delete(loadedImages.keys().next().value!);
    }
  }
  return image;
}

/**
 * An image the user sent, as a thumbnail that opens whole: one the agent
 * keeps in its conversation, or one pasted in the application, by its name.
 */
@Component({
  selector: 'app-chat-image',
  imports: [TranslatePipe, ImagePreview],
  templateUrl: './chat-image.html',
  styleUrl: './chat-image.css',
})
export class ChatImage {
  readonly taskId = input('');
  readonly terminalId = input('');
  readonly reference = input.required<string>();
  /** The reference is the name of an image pasted in the application. */
  readonly pasted = input(false);

  protected readonly source = signal('');
  protected readonly missing = signal(false);
  protected readonly open = signal(false);

  constructor() {
    effect(() => {
      const [taskId, terminalId, reference] = [this.taskId(), this.terminalId(), this.reference()];
      if (!inDesktopHost()) {
        return;
      }
      const image = this.pasted()
        ? loadImage(`pasted:${reference}`, () => TerminalsService.ReadPastedImage(reference))
        : loadImage(`${terminalId}:${reference}`, () =>
            ConversationsService.Image(taskId, terminalId, reference),
          );
      image.then(
        (source) => this.source.set(source),
        () => this.missing.set(true),
      );
    });
  }
}
