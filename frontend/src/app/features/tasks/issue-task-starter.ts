import { inject, Injectable } from '@angular/core';
import type { Project } from '@backend/domain';
import {
  IssueTrackersStore,
  type TrackerIssue,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import type { FactoryPlace, NewTaskAgent } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { IssueAssignment } from './issue-assignment';
import { issueDescription } from './issue-description';
import { defaultBranch, offeredProfile, offeredProvider } from './new-task-defaults';
import { ProjectChooser } from './project-chooser';

/** Starts a task on an issue at once, with what the new task dialog would offer. */
@Injectable({ providedIn: 'root' })
export class IssueTaskStarter {
  private readonly trackers = inject(IssueTrackersStore);
  private readonly agents = inject(AgentsStore);
  private readonly profiles = inject(ContextProfilesStore);
  private readonly tasks = inject(TasksStore);
  private readonly chooser = inject(ProjectChooser);
  private readonly assignment = inject(IssueAssignment);

  /** Without a project, the agent chooses it. Reports whether the task is created: the user may leave the issue to someone else. */
  async start(
    chosen: Project | undefined,
    { key, summary }: TrackerIssueSummary,
    offered?: NewTaskAgent,
    factoryStage?: FactoryPlace,
  ): Promise<boolean> {
    const issue = await this.read(key);
    if (!(await this.assignment.mayStart(issue))) {
      return false;
    }
    const title = `${key} ${summary}`;
    const project = chosen ?? (await this.chooser.choose(`${title}\n\n${issue?.brief ?? ''}`));
    const branch = await defaultBranch(project, title);
    const providerIdentifier = offeredProvider(this.agents, offered?.providerIdentifier);
    const provider = this.agents
      .usable()
      .find((candidate) => candidate.identifier === providerIdentifier);
    // The model and the mode of an agent mean nothing to another.
    const agent = offered?.providerIdentifier === providerIdentifier ? offered : undefined;
    await this.tasks.create({
      projectId: project.id,
      title,
      providerIdentifier,
      contextProfileIdentifier: offeredProfile(this.profiles),
      startPoint: branch.startPoint,
      branchName: branch.branchName,
      notes: '',
      issueDescription: issueDescription({ key, link: '', issue, trackerConnected: true }),
      pinnedFiles: [],
      withoutAgent: false,
      prompt: provider?.supportsPrompt ? title : '',
      model: agent?.model,
      effort: agent?.effort,
      mode: agent?.mode,
      factoryStage,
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
