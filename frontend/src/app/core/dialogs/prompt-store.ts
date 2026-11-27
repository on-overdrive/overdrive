import { Injectable, signal } from '@angular/core';

/** A one line question, such as the name of a new branch. */
export interface Prompt {
  title: string;
  label: string;
  placeholder?: string;
  initialValue?: string;
  confirmLabel: string;
  resolve: (value: string | undefined) => void;
}

/** Asks the user for a short text through the prompt dialog. */
@Injectable({ providedIn: 'root' })
export class PromptStore {
  readonly pending = signal<Prompt | undefined>(undefined);

  /** Resolves with the trimmed text, or undefined when the user cancels. */
  ask(options: Omit<Prompt, 'resolve'>): Promise<string | undefined> {
    return new Promise((resolve) => this.pending.set({ ...options, resolve }));
  }

  answer(value: string | undefined): void {
    const trimmed = value?.trim();
    this.pending()?.resolve(trimmed ? trimmed : undefined);
    this.pending.set(undefined);
  }
}
