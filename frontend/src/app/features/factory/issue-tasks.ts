import { InjectionToken } from '@angular/core';
import type { Project } from '@backend/domain';
import type { TrackerIssueSummary } from '@core/integrations/issue-trackers-store';
import type { FactoryPlace, NewTaskAgent } from '@core/workspace/selection-store';

/** What starts a task on an issue, which another feature knows. */
export interface IssueTasks {
  /** Without a project, the agent chooses it. Reports whether the task is created: the user may change their mind. */
  start(
    project: Project | undefined,
    issue: TrackerIssueSummary,
    agent?: NewTaskAgent,
    factoryPlace?: FactoryPlace,
  ): Promise<boolean>;
}

export const ISSUE_TASKS = new InjectionToken<IssueTasks>('ISSUE_TASKS');
