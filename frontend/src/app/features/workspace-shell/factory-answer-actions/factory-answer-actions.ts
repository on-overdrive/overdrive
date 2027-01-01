import { Component, inject } from '@angular/core';
import { WorkflowAssistantStore } from '@features/factory/workflow-assistant-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Applies or discards the change the agent proposes, or undoes the one it made. */
@Component({
  selector: 'app-factory-answer-actions',
  imports: [TranslatePipe],
  templateUrl: './factory-answer-actions.html',
  styles: ':host { display: contents; }',
})
export class FactoryAnswerActions {
  protected readonly assistant = inject(WorkflowAssistantStore);
}
