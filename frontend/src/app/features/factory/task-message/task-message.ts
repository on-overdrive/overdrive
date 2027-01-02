import {
  afterRenderEffect,
  Component,
  computed,
  ElementRef,
  inject,
  input,
  output,
  viewChild,
} from '@angular/core';
import type { Task } from '@backend/domain';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { TaskMessages } from '../task-messages';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** Where the user answers the agent of a task: Enter sends, Shift+Enter breaks the line. */
@Component({
  selector: 'app-task-message',
  imports: [Icon, TranslatePipe, ShortcutPopupTrigger],
  templateUrl: './task-message.html',
  styleUrl: './task-message.css',
})
export class TaskMessage {
  protected readonly messages = inject(TaskMessages);

  readonly task = input.required<Task>();
  readonly placeholder = input.required<string>();
  /** Asks for the whole conversation, to respond there. */
  readonly conversationWanted = output<void>();

  private readonly field = viewChild.required<ElementRef<HTMLTextAreaElement>>('field');
  protected readonly draft = computed(() => this.messages.draftOf(this.task().id));
  protected readonly sending = computed(() => this.messages.isSending(this.task().id));
  protected readonly ready = computed(() => this.draft().trim() !== '' && !this.sending());

  constructor() {
    // As tall as its text, up to what its styles allow.
    afterRenderEffect(() => {
      const field = this.field().nativeElement;
      if (field.value !== this.draft()) {
        field.value = this.draft();
      }
      field.style.height = 'auto';
      field.style.height = `${field.scrollHeight}px`;
    });
  }

  protected press(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      this.send();
    }
  }

  protected send(): void {
    void this.messages.send(this.task());
  }
}
