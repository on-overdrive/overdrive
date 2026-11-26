import { Component, computed, input } from '@angular/core';
import { WorktreeCreationStep, type WorktreeCreationProgressEvent } from '@backend/domain';

const STEPS = [
  WorktreeCreationStep.WorktreeCreationStepCreatingWorktree,
  WorktreeCreationStep.WorktreeCreationStepWritingContext,
  WorktreeCreationStep.WorktreeCreationStepRunningSetup,
  WorktreeCreationStep.WorktreeCreationStepStartingAgent,
];

/** A banner following the preparation of a new task, or telling it failed. */
@Component({
  selector: 'app-creation-progress',
  template: `
    @if (failed()) {
      <span class="failure">{{ progress().message }}</span>
    } @else {
      <span class="bar"><span class="fill" [style.width.%]="percent()"></span></span>
      <span>{{ progress().message }}…</span>
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-3) var(--space-6);
      border-bottom: 1px solid var(--color-border);
      background: var(--color-accent-soft);
      color: var(--color-text);
      font-size: var(--text-sm);
    }
    .bar {
      width: 120px;
      height: 4px;
      overflow: hidden;
      border-radius: 2px;
      background: var(--color-border);
    }
    .fill {
      display: block;
      height: 100%;
      background: var(--color-accent);
      transition: width 300ms ease;
    }
    .failure {
      color: var(--color-danger);
    }
  `,
})
export class CreationProgress {
  readonly progress = input.required<WorktreeCreationProgressEvent>();
  protected readonly failed = computed(
    () => this.progress().step === WorktreeCreationStep.WorktreeCreationStepFailed,
  );
  protected readonly percent = computed(
    () => ((STEPS.indexOf(this.progress().step) + 1) / (STEPS.length + 1)) * 100,
  );
}
