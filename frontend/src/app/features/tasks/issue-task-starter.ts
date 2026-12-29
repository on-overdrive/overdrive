import { inject, Injectable } from '@angular/core';
import type { Project } from '@backend/domain';
import { Service as WorktreesService } from '@backend/features/worktrees';
import {
  IssueTrackersStore,
  type TrackerIssue,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import type { NewTaskAgent } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { branchNameFor } from './branch-naming';
import { IssueAssignment } from './issue-assignment';
import { issueDescription } from './issue-description';
import {
  defaultStartPoint,
  offeredProfile,
  offeredProvider,
  startPointOf,
} from './new-task-defaults';
import { rememberedBranchPrefix } from './new-task-preferences';

/** Starts a task on an issue at once, with what the new task dialog would offer. */
@Injectable({ providedIn: 'root' })
export class IssueTaskStarter {
  private readonly trackers = inject(IssueTrackersStore);
  private readonly agents = inject(AgentsStore);
  private readonly profiles = inject(ContextProfilesStore);
  private readonly tasks = inject(TasksStore);
  private readonly assignment = inject(IssueAssignment);

  /** Reports whether the task is created: the user may leave the issue to someone else. */
  async start(
    project: Project,
    { key, summary }: TrackerIssueSummary,
    offered?: NewTaskAgent,
  ): Promise<boolean> {
    const [issue, branches] = await Promise.all([
      this.read(key),
      WorktreesService.Branches(project.path),
    ]);
    if (!(await this.assignment.mayStart(issue))) {
      return false;
    }
    const title = `${key} ${summary}`;
    const providerIdentifier = offeredProvider(this.agents, offered?.providerIdentifier);
    const provider = this.agents
      .usable()
      .find((candidate) => candidate.identifier === providerIdentifier);
    // The model and the mode of an agent mean nothing to another.
    const agent = offered?.providerIdentifier === providerIdentifier ? offered : undefined;
    const names = (branches ?? []).map((branch) => branch.name);
    await this.tasks.create({
      projectId: project.id,
      title,
      providerIdentifier,
      contextProfileIdentifier: offeredProfile(this.profiles),
      startPoint: startPointOf(project, defaultStartPoint(project, names)),
      branchName: branchNameFor(title, rememberedBranchPrefix(project.id)),
      notes: '',
      issueDescription: issueDescription({ key, link: '', issue, trackerConnected: true }),
      pinnedFiles: [],
      withoutAgent: false,
      prompt: provider?.supportsPrompt ? title : '',
      model: agent?.model,
      effort: agent?.effort,
      mode: agent?.mode,
    });
    return true;
  }

  /** An issue its tracker cannot read now is read by the backend, from the key in the title. */
  private async read(key: string): Promise<TrackerIssue | undefined> {
    try {
      return await this.trackers.issue(key);
    } catch {
      return undefined;
    }
  }
}
