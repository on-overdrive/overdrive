import { Injectable, computed, signal } from '@angular/core';
import {
  Service as JiraService,
  type Account,
  type Configuration,
  type Issue,
  type IssueSummary,
  type SaveRequest,
} from '@backend/features/jira';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The Jira connection, shared by the settings and the new task dialog. */
@Injectable({ providedIn: 'root' })
export class JiraStore {
  readonly configuration = signal<Configuration>({ siteUrl: '', email: '', hasToken: false });
  readonly connected = computed(
    () => this.configuration().siteUrl !== '' && this.configuration().hasToken,
  );

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.configuration.set(await JiraService.Configuration());
    }
  }

  async save(request: SaveRequest): Promise<void> {
    await JiraService.Save(request);
    await this.refresh();
  }

  async disconnect(): Promise<void> {
    await JiraService.Disconnect();
    await this.refresh();
  }

  testConnection(): Promise<Account> {
    return JiraService.TestConnection();
  }

  issue(key: string): Promise<Issue> {
    return JiraService.Issue(key);
  }

  /** The issues of the user that wait to be started, the most urgent first. */
  async ready(): Promise<IssueSummary[]> {
    return (await JiraService.ReadyIssues()) ?? [];
  }

  /** The user's open issues for an empty query, else the issues matching it. */
  async search(query: string): Promise<IssueSummary[]> {
    return (await JiraService.SearchIssues(query)) ?? [];
  }

  /** The address of an issue on the connected site. */
  issueUrl(key: string): string {
    return `${this.configuration().siteUrl}/browse/${key}`;
  }
}
