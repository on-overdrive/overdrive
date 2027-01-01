import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { SubagentsStore } from '@core/workspace/subagents-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { BackgroundShellsBadge } from '@shared/background-shells-badge/background-shells-badge';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { AgentStatusMarks } from '../agent-status-marks/agent-status-marks';
import { PromptCacheIndicator } from '../prompt-cache-indicator';
import { TaskCardItemsStore } from '../task-card-items-store';

/** The right of a card of the sidebar: what runs in the workspace, and how its agents do. */
@Component({
  selector: 'app-task-card-badges',
  imports: [AgentStatusMarks, BackgroundShellsBadge, Icon, PromptCacheIndicator, TranslatePipe],
  templateUrl: './task-card-badges.html',
  styleUrl: './task-card-badges.css',
})
export class TaskCardBadges {
  readonly task = input.required<Task>();
  /** Whether the workspace has an agent whose status to show. */
  readonly withStatus = input(true);
  protected readonly items = inject(TaskCardItemsStore);
  private readonly projectRuns = inject(ProjectRunStore);
  private readonly subagentCounts = inject(SubagentsStore);
  private readonly backgroundShells = inject(BackgroundShellsStore);
  /** Whether the run command of the project runs in this workspace. */
  protected readonly projectRunning = computed(() => this.projectRuns.running(this.task().id));
  protected readonly subagents = computed(() => this.subagentCounts.countOf(this.task().id));
  protected readonly shells = computed(() => this.backgroundShells.ofTask(this.task().id));
}
