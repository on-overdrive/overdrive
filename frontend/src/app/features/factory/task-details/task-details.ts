import { Component, computed, inject, input } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { pullRequestLook } from '@shared/review-states';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import { type FactoryTask } from '../factory-task';
import { approvedStages, nextStages } from '../stage-paths';
import { stageIcon } from '../stage-icon';
import { TaskHold } from '../task-hold/task-hold';
import { TaskHistory } from '../task-history/task-history';
import { TestList } from '../test-list/test-list';

/** A task of the factory: where it works, who it is for, and where it can go. */
@Component({
  selector: 'app-task-details',
  imports: [TranslatePipe, Icon, SegmentedControl, TaskHistory, TaskHold, TestList],
  templateUrl: './task-details.html',
  styleUrl: './task-details.css',
})
export class TaskDetails {
  protected readonly store = inject(FactoryStore);
  protected readonly menus = inject(FactoryMenus);
  private readonly agents = inject(AgentsStore);
  private readonly panels = inject(PanelsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly selection = inject(SelectionStore);

  readonly entry = input.required<FactoryTask>();

  protected readonly owners: SegmentOption<Owner>[] = [
    { value: Owner.OwnerAgent, label: 'Agent', icon: 'agent' },
    { value: Owner.OwnerHuman, label: 'You', icon: 'user' },
  ];
  /** Whether the user has the work of the agent to look at. */
  protected readonly toReview = computed(
    () => this.entry().owner === Owner.OwnerHuman && this.entry().task.worktreePath !== '',
  );
  protected readonly project = computed(
    () => this.projects.find(this.entry().task.projectId)?.name ?? '',
  );
  protected readonly agent = computed(() =>
    this.agents.displayName(this.entry().task.providerIdentifier),
  );
  protected readonly pullRequest = computed(() => {
    const pullRequest = this.reviews.reviewOf(this.entry().task.id)?.pullRequest;
    return pullRequest ? { ...pullRequest, look: pullRequestLook(pullRequest) } : undefined;
  });
  /** The stages that may follow, with the condition to go there. */
  protected readonly nextStages = computed(() => {
    const { stage, tests } = this.entry();
    const onward = approvedStages(this.store.workflow(), stage.id).map((next) => next.stage.id);
    return nextStages(this.store.workflow(), stage.id).map((next) => ({
      ...next,
      // Moving on without them stays possible, but is seen.
      unchecked: onward.includes(next.stage.id) && tests ? tests.total - tests.checked : 0,
      failing: onward.includes(next.stage.id) ? (tests?.failed ?? 0) : 0,
    }));
  });
  protected readonly otherWorkflows = computed(() =>
    this.store
      .workflows()
      .filter((workflow) => workflow.id !== this.entry().workflowId)
      .map((workflow) => ({ workflow, icon: stageIcon(workflow.icon) })),
  );

  protected assign(owner: Owner): void {
    if (owner !== this.entry().owner) {
      void this.store.assign(this.entry(), owner);
    }
  }

  protected open(): void {
    this.selection.select(this.entry().task.id);
    this.panels.closeFactory();
  }

  protected openPullRequest(url: string): void {
    void openExternalUrl(url);
  }
}
