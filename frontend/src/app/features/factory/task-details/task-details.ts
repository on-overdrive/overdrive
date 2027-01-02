import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  computed,
  effect,
  ElementRef,
  inject,
  input,
  type TemplateRef,
  untracked,
  viewChild,
} from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { Excerpt } from '@shared/excerpt/excerpt';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { AgentWords } from '../agent-words';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import { FactoryViewStore } from '../factory-view-store';
import { TaskMessage } from '../task-message/task-message';
import { TaskMoves } from '../task-moves';
import { TaskNext } from '../task-next/task-next';
import { TaskPlace } from '../task-place/task-place';
import { TaskQuestions, type RequestContext } from '../task-questions/task-questions';
import { TaskSummary } from '../task-summary';
import { TaskTitle } from '../task-title/task-title';
import { TestList } from '../test-list/test-list';

/** A task of the factory: where it is, what its agent said, and what to do or answer. */
@Component({
  selector: 'app-task-details',
  imports: [
    Excerpt,
    Icon,
    IconButton,
    NgTemplateOutlet,
    TaskMessage,
    TaskNext,
    TaskPlace,
    TaskQuestions,
    TaskTitle,
    TestList,
    TranslatePipe,
  ],
  providers: [AgentWords, TaskMoves, TaskSummary],
  templateUrl: './task-details.html',
  styleUrl: './task-details.css',
})
export class TaskDetails {
  protected readonly store = inject(FactoryStore);
  protected readonly summary = inject(TaskSummary);
  private readonly words = inject(AgentWords);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly history = inject(TaskMoves);
  private readonly menus = inject(FactoryMenus);
  private readonly views = inject(FactoryViewStore);

  readonly entry = input.required<FactoryTask>();
  readonly requestTemplate = input<TemplateRef<RequestContext>>();
  /** What draws the text of an agent, which the chat knows. */
  readonly textTemplate = input<TemplateRef<{ $implicit: string }>>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly title = viewChild.required(TaskTitle);
  protected readonly taskId = computed(() => this.entry().task.id);

  constructor() {
    this.summary.entry = this.entry;
    // The entry is another object each time something happens to the task.
    effect(() => {
      const { id } = this.entry().task;
      untracked(() => {
        void this.history.read(id);
        void this.words.follow(id);
      });
    });
    // Another task shows from its start.
    effect(() => {
      this.taskId();
      this.host.nativeElement.parentElement?.scrollTo?.({ top: 0 });
    });
  }

  protected openMenu(event: MouseEvent): void {
    const action = this.summary.next()?.action;
    const items = this.menus.forDetails(this.entry(), {
      action,
      stageId: action === 'move' ? this.summary.nextStage()?.id : undefined,
      opensTask: this.words.readable() === false,
      rename: () => this.title().edit(),
    });
    this.contextMenu.openBelow(event, items);
  }

  /** Shows the conversation in place of the graph, or where its agent keeps it. */
  protected openConversation(): void {
    if (this.words.readable() === false) {
      this.menus.open(this.entry());
    } else {
      this.views.view.set('chat');
    }
  }
}
