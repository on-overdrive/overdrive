import {
  Component,
  computed,
  effect,
  ElementRef,
  inject,
  input,
  untracked,
  viewChild,
} from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import { type FactoryTask } from '../factory-task';
import { approvedStages } from '../stage-paths';
import { TaskActions } from '../task-actions/task-actions';
import { TaskFacts } from '../task-facts/task-facts';
import { TaskHistory } from '../task-history/task-history';
import { TaskMoves } from '../task-moves';
import { mainActionOf, reportFor, situationOf } from '../task-situation';
import { TaskState } from '../task-state/task-state';
import { TaskTitle } from '../task-title/task-title';
import { TestList } from '../test-list/test-list';
import { TestReturns } from '../test-returns';

/** A task of the factory: its state at the top, what to do at the foot, the rest between. */
@Component({
  selector: 'app-task-details',
  imports: [
    Icon,
    IconButton,
    TaskActions,
    TaskFacts,
    TaskHistory,
    TaskState,
    TaskTitle,
    TestList,
    TranslatePipe,
  ],
  providers: [TaskMoves],
  templateUrl: './task-details.html',
  styleUrl: './task-details.css',
})
export class TaskDetails {
  protected readonly store = inject(FactoryStore);
  protected readonly history = inject(TaskMoves);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly menus = inject(FactoryMenus);
  private readonly returns = inject(TestReturns);
  private readonly reviews = inject(ReviewsStore);

  readonly entry = input.required<FactoryTask>();

  private readonly content = viewChild.required<ElementRef<HTMLElement>>('content');
  private readonly title = viewChild.required(TaskTitle);
  private readonly taskId = computed(() => this.entry().task.id);

  protected readonly pullRequest = computed(
    () => this.reviews.reviewOf(this.taskId())?.pullRequest ?? undefined,
  );
  /** The pull request, while it is still to merge. */
  protected readonly mergeable = computed(() => {
    const pullRequest = this.pullRequest();
    return ['open', 'draft'].includes(pullRequest?.state ?? '') ? pullRequest : undefined;
  });
  protected readonly situation = computed(() => situationOf(this.entry(), this.history.moves()));
  protected readonly report = computed(() => reportFor(this.entry(), this.history.moves()));
  protected readonly returnsTo = computed(() => this.returns.stageOf(this.taskId()));
  protected readonly onward = computed(() =>
    approvedStages(this.store.workflow(), this.entry().stage.id),
  );
  protected readonly main = computed(() =>
    mainActionOf(this.entry(), {
      situation: this.situation(),
      mergeable: !!this.mergeable(),
      returnsTo: this.returnsTo(),
      onward: this.onward(),
    }),
  );

  constructor() {
    // The entry is another object each time something happens to the task.
    effect(() => {
      const { id } = this.entry().task;
      untracked(() => void this.history.read(id));
    });
    // Another task shows from its start.
    effect(() => {
      this.taskId();
      this.content().nativeElement.scrollTop = 0;
    });
  }

  protected openMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(event, [
      { label: 'Rename', icon: 'edit', run: () => this.title().edit() },
      ...this.menus.rareFor(this.entry()),
    ]);
  }
}
