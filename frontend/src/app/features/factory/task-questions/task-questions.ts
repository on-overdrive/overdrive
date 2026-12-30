import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, inject, input, type TemplateRef } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import type { Answer, Request as AgentRequest } from '@backend/features/conversations';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TerminalPermission } from '@shared/terminal-permission/terminal-permission';
import type { FactoryTask } from '../factory-task';
import { QuestionsStore } from '../questions-store';

/** What draws a request of an agent, which the chat knows. */
export interface RequestContext {
  $implicit: AgentRequest;
  answer: (answer: Answer) => void;
  release: () => void;
}

/** What the agents of a task wait on the user for, to answer without leaving the factory. */
@Component({
  selector: 'app-task-questions',
  imports: [NgTemplateOutlet, TranslatePipe, TerminalPermission],
  templateUrl: './task-questions.html',
  styleUrl: './task-questions.css',
})
export class TaskQuestions {
  protected readonly questions = inject(QuestionsStore);
  private readonly panels = inject(PanelsStore);
  private readonly selection = inject(SelectionStore);
  readonly entry = input.required<FactoryTask>();
  readonly requestTemplate = input<TemplateRef<RequestContext>>();

  protected readonly asked = computed(() =>
    this.questions.of(this.entry().task.id).map((asked) => ({
      ...asked,
      contexts: (asked.requests ?? []).map((request): RequestContext => ({
        $implicit: request,
        answer: (answer) => void this.questions.answerRequest(request, answer),
        release: () => {
          void this.questions.releaseRequest(request);
          this.open();
        },
      })),
    })),
  );
  /** The agent waits on something only its terminal shows. */
  protected readonly inTerminal = computed(
    () =>
      this.asked().length === 0 &&
      this.entry().task.status === TaskStatus.TaskStatusWaitingForInput,
  );

  protected open(): void {
    this.selection.select(this.entry().task.id);
    this.panels.closeFactory();
  }
}
