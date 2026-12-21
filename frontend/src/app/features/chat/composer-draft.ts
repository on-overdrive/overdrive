import { afterNextRender, type Injector, type WritableSignal } from '@angular/core';
import type { ChatDraftStore } from './chat-draft-store';
import type { PastedAttachments } from './pasted-attachments';

/** The field whose message the draft keeps. */
export interface DraftHost {
  drafts: ChatDraftStore;
  text: WritableSignal<string>;
  attachments: PastedAttachments;
  /** Fits the field to the text it took back. */
  refit: () => void;
  injector: Injector;
}

/** The message being written, which stays with its agent when another one shows. */
export class ComposerDraft {
  /** The agent the message being written is for. */
  private key = '';

  constructor(private readonly host: DraftHost) {}

  /** Keeps the message of the agent shown so far, and takes back that of another. */
  switchTo(key: string): boolean {
    if (key === this.key) {
      return false;
    }
    this.keep();
    this.key = key;
    const draft = this.host.drafts.take(key);
    this.host.text.set(draft?.text ?? '');
    this.host.attachments.list.set(draft?.attachments ?? []);
    afterNextRender(() => this.host.refit(), { injector: this.host.injector });
    return true;
  }

  keep(): void {
    if (this.key) {
      this.host.drafts.keep(this.key, {
        text: this.host.text(),
        attachments: this.host.attachments.list(),
      });
    }
  }
}
