import { Component, computed, input, output } from '@angular/core';
import { Action, Decision, type Exit } from '@backend/features/sandboxexits';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const TITLES: Record<Action, string> = {
  [Action.ActionRun]: 'Run this command outside the sandbox?',
  [Action.ActionSetup]: 'Run this setup script in a new worktree of {subject}?',
  [Action.ActionHook]: 'Run this after each new worktree of {subject}?',
  [Action.ActionGlobalHook]: 'Run this after each new worktree of every project?',
  [Action.ActionSchedule]: 'Keep the schedule {subject}?',
  [Action.ActionScheduleRun]: 'Run the schedule {subject} now?',
  [Action.ActionProject]: 'Add this folder as a project?',
  [Action.ActionAgent]: 'Start {subject} without a sandbox on this prompt?',
  [Action.ActionBotReaction]: 'Let {subject} act by itself on this prompt?',
  [Action.ActionStageMove]: 'Move the task {subject} to another stage?',
};

/** What follows from the actions that run nothing by themselves. */
const NOTES: Partial<Record<Action, string>> = {
  [Action.ActionProject]: 'Agents can then be started in this folder.',
  [Action.ActionStageMove]:
    'It moves as if you did it yourself, and its agent may start on that stage.',
};

/**
 * What an agent asks the user for, such as a command to run outside its
 * sandbox, with why, and the answers: deny, once, and when it can be allowed
 * from now on, until the agent stops or for the project.
 */
@Component({
  selector: 'app-sandbox-exit-card',
  imports: [Icon, TranslatePipe],
  templateUrl: './sandbox-exit-card.html',
  styleUrl: './sandbox-exit-card.css',
  host: { role: 'group', '[attr.aria-label]': 'exit().command' },
})
export class SandboxExitCard {
  readonly exit = input.required<Exit>();
  readonly decided = output<Decision>();
  protected readonly decision = Decision;
  protected readonly title = computed(() => TITLES[this.exit().action ?? Action.ActionRun]);
  /** What the user risks. */
  protected readonly note = computed(() => {
    if (this.exit().grantable) {
      return 'It runs with all your rights. For the session or the project, only this exact command is allowed, but the agent can still change a script it starts.';
    }
    return NOTES[this.exit().action] ?? 'What it starts runs with all your rights.';
  });
}
