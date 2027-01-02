import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  computed,
  DestroyRef,
  effect,
  ElementRef,
  inject,
  input,
  type TemplateRef,
  untracked,
  viewChild,
} from '@angular/core';
import type { DiffChangedEvent } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { Excerpt } from '@shared/excerpt/excerpt';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { AGENT_CONVERSATIONS } from '../agent-conversations';
import { AgentWords } from '../agent-words';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import { TaskChanges } from '../task-changes';
import { TaskFoot } from '../task-foot/task-foot';
import { TaskMessage } from '../task-message/task-message';
import { TaskMoves } from '../task-moves';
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
    TaskFoot,
    TaskMessage,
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
  private readonly changes = inject(TaskChanges);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly history = inject(TaskMoves);
  private readonly menus = inject(FactoryMenus);
  protected readonly conversations = inject(AGENT_CONVERSATIONS);

  readonly entry = input.required<FactoryTask>();
  readonly requestTemplate = input<TemplateRef<RequestContext>>();
  /** What draws the text of an agent, which the chat knows. */
  readonly textTemplate = input<TemplateRef<{ $implicit: string }>>();

  private readonly content = viewChild.required<ElementRef<HTMLElement>>('content');
  private readonly title = viewChild.required(TaskTitle);
  protected readonly taskId = computed(() => this.entry().task.id);

  constructor() {
    this.summary.entry = this.entry;
    // The entry is another object each time something happens to the task.
    effect(() => {
      const { id } = this.entry().task;
      untracked(() => {
        this.readChanges();
        void this.history.read(id);
        void this.words.follow(id);
      });
    });
    // The user changes the worktree too, here or in another application.
    const readChanges = () => this.readChanges();
    window.addEventListener('focus', readChanges);
    const stop = onRuntimeEvent<DiffChangedEvent>('diff:changed', ({ taskId }) => {
      if (taskId === this.taskId()) {
        this.readChanges();
      }
    });
    inject(DestroyRef).onDestroy(() => {
      window.removeEventListener('focus', readChanges);
      stop();
    });
    // Another task shows from its start.
    effect(() => {
      this.taskId();
      this.content().nativeElement.scrollTo?.({ top: 0 });
    });
  }

  private readChanges(): void {
    void this.changes.read(this.entry().task);
  }

  protected openMenu(event: MouseEvent): void {
    const action = this.summary.next()?.action;
    const items = this.menus.forDetails(this.entry(), {
      action,
      stageId: action === 'move' ? this.summary.stepContext().stage?.id : undefined,
      rename: () => this.title().edit(),
    });
    this.contextMenu.openBelow(event, items);
  }
}
