import { Component, inject } from '@angular/core';
import { MarkdownText } from '@features/chat/markdown-text/markdown-text';
import { WorkflowAssistantStore } from '@features/factory/workflow-assistant-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';

/** What the agent says of the workflow it was asked to change, with a way back. */
@Component({
  selector: 'app-factory-answer',
  imports: [IconButton, MarkdownText, TranslatePipe],
  templateUrl: './factory-answer.html',
  styleUrl: './factory-answer.css',
})
export class FactoryAnswer {
  protected readonly assistant = inject(WorkflowAssistantStore);
}
