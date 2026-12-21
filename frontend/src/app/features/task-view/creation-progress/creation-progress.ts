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
  styleUrl: './creation-progress.css',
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
