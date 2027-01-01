import { signal } from '@angular/core';
import { Service as TerminalsService } from '@backend/features/terminals';
import { encodeBase64 } from '@core/runtime/base64';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** An image pasted for the next message: its preview, then its saved file. */
export interface Attachment {
  preview: string;
  /** Empty while the image is being saved. */
  path: string;
}

/**
 * The images pasted for the next message. Each shows at once and is saved to
 * a file the agent attaches when the message is sent.
 */
export class PastedAttachments {
  readonly list = signal<Attachment[]>([]);

  /**
   * @param saved tells the path of an image once it is saved, even after
   *   the message it was pasted for went to another agent.
   * @param failed reports an image that could not be saved.
   */
  constructor(
    private readonly saved: (preview: string, path: string) => void,
    private readonly failed: (error: unknown) => void,
  ) {}

  /** Whether every image is saved, ready to send. */
  allSaved(): boolean {
    return this.list().every((attachment) => attachment.path !== '');
  }

  /**
   * Takes the images of the clipboard, such as a screenshot, unless it also
   * holds text, which the field takes. Returns whether it took any.
   */
  paste(data: DataTransfer | null): boolean {
    const files = [...(data?.items ?? [])]
      .filter((item) => item.kind === 'file' && item.type.startsWith('image/'))
      .map((item) => item.getAsFile())
      .filter((file): file is File => file !== null);
    if (files.length === 0 || data?.getData('text/plain') || !inDesktopHost()) {
      return false;
    }
    files.forEach((file) => void this.attach(file));
    return true;
  }

  remove(removed: Attachment): void {
    URL.revokeObjectURL(removed.preview);
    this.list.update((attachments) => attachments.filter((attachment) => attachment !== removed));
  }

  /** Forgets the images, once sent. */
  clear(): void {
    this.list().forEach((attachment) => URL.revokeObjectURL(attachment.preview));
    this.list.set([]);
  }

  private async attach(file: File): Promise<void> {
    const attachment: Attachment = { preview: URL.createObjectURL(file), path: '' };
    this.list.update((attachments) => [...attachments, attachment]);
    try {
      const path = await TerminalsService.SavePastedImage({
        data: await encodeBase64(file),
        mediaType: file.type,
      });
      this.list.update((attachments) =>
        attachments.map((current) => (current === attachment ? { ...current, path } : current)),
      );
      this.saved(attachment.preview, path);
    } catch (error) {
      this.remove(attachment);
      this.failed(error);
    }
  }
}
