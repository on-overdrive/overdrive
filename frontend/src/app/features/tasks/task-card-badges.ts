import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { SubagentsStore } from '@core/workspace/subagents-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { BackgroundShellsBadge } from '@shared/background-shells-badge';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { AgentStatusMarks } from './agent-status-marks';
import { PromptCacheIndicator } from './prompt-cache-indicator';
import { TaskCardItemsStore } from './task-card-items-store';

/** The right of a card of the sidebar: what runs in the workspace, and how its agents do. */
@Component({
  selector: 'app-task-card-badges',
  imports: [AgentStatusMarks, BackgroundShellsBadge, Icon, PromptCacheIndicator, TranslatePipe],
  template: `
    @if (items.isShown('promptCache')) {
      <app-prompt-cache-indicator [taskId]="task().id" />
    }
    @if (items.isShown('projectRun') && projectRunning()) {
      <app-icon
        class="project-running"
        name="play"
        [size]="12"
        [title]="'The project is running' | t"
      />
    }
    @if (items.isShown('subagents') && subagents() > 0) {
      <span
        class="subagents"
        [title]="'{count} subagents at work' | t: { count: subagents() }"
        [attr.aria-label]="'{count} subagents at work' | t: { count: subagents() }"
      >
        <app-icon name="agent" [size]="10" />{{ subagents() }}
      </span>
    }
    @if (items.isShown('backgroundShells') && shells().length > 0) {
      <app-background-shells-badge [shells]="shells()" />
    }
    @if (items.isShown('status') && withStatus()) {
      <app-agent-status-marks [task]="task()" />
    }
  `,
  styles: `
    :host {
      display: flex;
      flex: none;
      align-items: center;
      align-self: center;
      gap: var(--space-4);
    }
    /* Without a warm cache, its indicator would still take a gap. */
    app-prompt-cache-indicator:empty {
      display: none;
    }
    .project-running {
      flex: none;
      color: var(--color-status-running);
      animation: pulse 1.6s ease-in-out infinite;
    }
    .subagents {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: 2px;
      min-width: 18px;
      height: 16px;
      padding: 0 var(--space-2);
      border-radius: 8px;
      background: color-mix(in srgb, var(--color-status-running) 18%, transparent);
      color: var(--color-status-running);
      font-size: var(--text-xs);
      font-variant-numeric: tabular-nums;
      font-weight: 600;
      line-height: 1;
    }
    @keyframes pulse {
      50% {
        opacity: 0.4;
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .project-running {
        animation: none;
      }
    }
  `,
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
