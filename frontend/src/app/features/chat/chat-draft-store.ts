import { Injectable } from '@angular/core';

/** A message being written: its text and the images pasted for it. */
export interface ChatDraft {
  text: string;
  attachments: { preview: string; path: string }[];
}

/**
 * The messages written but not sent, per agent, so that going to another
 * tab or project and back finds them as they were. Kept until the window
 * closes.
 */
@Injectable({ providedIn: 'root' })
export class ChatDraftStore {
  private readonly drafts = new Map<string, ChatDraft>();

  /** Hands the draft of an agent over, which the store then forgets. */
  take(key: string): ChatDraft | undefined {
    const draft = this.drafts.get(key);
    this.drafts.delete(key);
    return draft;
  }

  /** Gives the path of an image saved after its composer was closed. */
  settle(preview: string, path: string): void {
    for (const draft of this.drafts.values()) {
      draft.attachments = draft.attachments.map((attachment) =>
        attachment.preview === preview ? { ...attachment, path } : attachment,
      );
    }
  }

  keep(key: string, draft: ChatDraft): void {
    if (draft.text.trim() === '' && draft.attachments.length === 0) {
      this.drafts.delete(key);
    } else {
      this.drafts.set(key, draft);
    }
  }
}
