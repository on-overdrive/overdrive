import { Component, computed, inject, signal } from '@angular/core';
import type { IssueTracker } from '@core/integrations/issue-trackers-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { APPEARANCE_OPTIONS } from '@features/settings/appearance-settings/appearance-settings';
import { ThemePicker } from '@features/settings/theme-picker/theme-picker';
import { ThemeStore } from '@core/theme/theme-store';
import { DefaultAgentCard } from '@features/settings/default-agent-card/default-agent-card';
import type { GitServer } from '@features/settings/git-server-settings/git-server-settings';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl } from '@shared/segmented-control/segmented-control';
import { OnboardingIssueTracker } from '../onboarding-issue-tracker/onboarding-issue-tracker';
import { OnboardingProjects } from '../onboarding-projects/onboarding-projects';
import { OnboardingSourceControl } from '../onboarding-source-control/onboarding-source-control';
import { OnboardingStore } from '../onboarding-store';

type Step = 'welcome' | 'projects' | 'agent' | 'sourceControl' | 'issues';

interface StepDefinition {
  identifier: Step;
  label: string;
  /** An optional step says so, and can be passed. */
  optional: boolean;
}

const STEPS: StepDefinition[] = [
  { identifier: 'welcome', label: 'Theme', optional: false },
  { identifier: 'projects', label: 'Projects', optional: false },
  { identifier: 'agent', label: 'Agent', optional: true },
  { identifier: 'sourceControl', label: 'Source control', optional: true },
  { identifier: 'issues', label: 'Issues', optional: true },
];

/**
 * The welcome of a first launch, one step at a time. The language follows
 * the computer; the settings change it.
 */
@Component({
  selector: 'app-onboarding-dialog',
  imports: [
    TranslatePipe,
    DialogFrame,
    Icon,
    AgentIcon,
    SegmentedControl,
    ThemePicker,
    OnboardingProjects,
    DefaultAgentCard,
    OnboardingSourceControl,
    OnboardingIssueTracker,
  ],
  templateUrl: './onboarding-dialog.html',
  styleUrl: './onboarding-dialog.css',
})
export class OnboardingDialog {
  protected readonly store = inject(OnboardingStore);
  protected readonly themes = inject(ThemeStore);
  protected readonly agents = inject(AgentsStore);
  private readonly projects = inject(ProjectsStore);

  protected readonly steps = STEPS;
  protected readonly appearances = APPEARANCE_OPTIONS;
  protected readonly index = signal(0);
  /** The services picked, kept while the user goes from a step to another. */
  protected readonly gitServer = signal<GitServer | undefined>(undefined);
  protected readonly issueTracker = signal<IssueTracker | undefined>(undefined);
  protected readonly step = computed(() => STEPS[this.index()]);
  protected readonly last = computed(() => this.index() === STEPS.length - 1);
  protected readonly projectCount = computed(() => this.projects.projects().length);

  protected go(index: number): void {
    this.index.set(Math.min(Math.max(index, 0), STEPS.length - 1));
  }

  protected next(): void {
    if (this.last()) {
      void this.store.finish();
    } else {
      this.go(this.index() + 1);
    }
  }

  protected skip(): void {
    void this.store.finish();
  }
}
