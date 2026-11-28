import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Service as SourceControlService, type Status } from '@backend/features/sourcecontrol';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { Icon } from '@shared/icon';
import { SourceControlActions } from './source-control-actions';

/** The branch, its upstream and divergence, and the push button. */
@Component({
  selector: 'app-branch-status',
  imports: [Icon],
  template: `
    <span class="branch"
      ><app-icon name="branch" [size]="14" /><span class="monospace">{{
        status().branch
      }}</span></span
    >
    <span class="upstream">
      @if (status().upstream) {
        {{ status().upstream }} · ↑{{ status().ahead }} ↓{{ status().behind }}
      } @else if (status().canPush) {
        not pushed yet
      } @else {
        no remote
      }
    </span>
    <button
      type="button"
      class="button small"
      [disabled]="pushing() || !status().canPush"
      [title]="pushHint()"
      (click)="push()"
    >
      <app-icon name="push" [size]="14" /> Push
    </button>
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .branch {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      color: var(--color-text-strong);
    }
    .upstream {
      flex: 1;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
})
export class BranchStatus {
  readonly worktreePath = input.required<string>();
  private readonly actions = inject(SourceControlActions);
  private readonly changes = inject(WorktreeChangesStore);
  protected readonly status = signal<Status>({
    branch: '',
    upstream: '',
    ahead: 0,
    behind: 0,
    upstreamGone: false,
    canPush: false,
  });
  protected readonly pushing = signal(false);
  protected readonly pushHint = computed(() => {
    const status = this.status();
    if (status.canPush) {
      return status.upstream ? `Push to ${status.upstream}` : 'Push to origin';
    }
    return status.branch ? 'No origin remote to push to' : 'A detached HEAD cannot be pushed';
  });

  constructor() {
    effect(() => {
      this.changes.staged();
      void this.load(this.worktreePath());
    });
  }

  protected async push(): Promise<void> {
    this.pushing.set(true);
    await this.actions.push();
    await this.load(this.worktreePath());
    this.pushing.set(false);
  }

  private async load(worktreePath: string): Promise<void> {
    if (inDesktopHost() && worktreePath) {
      this.status.set(await SourceControlService.Status(worktreePath));
    }
  }
}
