import { afterRenderEffect, Component, ElementRef, inject } from '@angular/core';
import type { Message } from '@backend/features/conversations';
import { ChatMessage } from '@features/chat/chat-message/chat-message';
import { ChatWorkingLine } from '@features/chat/chat-working-line/chat-working-line';
import { WorkflowAssistantStore } from '@features/factory/workflow-assistant-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FactoryAnswerActions } from '../factory-answer-actions/factory-answer-actions';

/** What the user and the agent said of the workflow on screen, the latest last. */
@Component({
  selector: 'app-workflow-conversation',
  imports: [ChatMessage, ChatWorkingLine, FactoryAnswerActions, TranslatePipe],
  templateUrl: './workflow-conversation.html',
  styleUrl: './workflow-conversation.css',
})
export class WorkflowConversation {
  protected readonly assistant = inject(WorkflowAssistantStore);

  constructor() {
    const list = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
    afterRenderEffect(() => {
      this.assistant.conversation();
      this.assistant.question();
      list.scrollTop = list.scrollHeight;
    });
  }

  protected message(role: 'user' | 'assistant', text: string): Message {
    return { id: '', role, time: '', parts: [{ kind: 'text', text }] };
  }
}
