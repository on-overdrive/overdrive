import { Injectable, computed, signal } from '@angular/core';
import {
  Service as LinearService,
  type Account,
  type Configuration,
  type Issue,
  type IssueSummary,
} from '@backend/features/linear';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The Linear connection, shared by the settings and the issue trackers. */
@Injectable({ providedIn: 'root' })
export class LinearStore {
  readonly configuration = signal<Configuration>({
    hasKey: false,
    organization: '',
    organizationKey: '',
    teamKeys: [],
  });
  readonly connected = computed(() => this.configuration().hasKey);

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.configuration.set(await LinearService.Configuration());
    }
  }

  async save(apiKey: string): Promise<void> {
    await LinearService.Save({ apiKey });
    await this.refresh();
  }

  async disconnect(): Promise<void> {
    await LinearService.Disconnect();
    await this.refresh();
  }

  async testConnection(): Promise<Account> {
    const account = await LinearService.TestConnection();
    // The test reads the teams again, which decide the keys Linear holds.
    await this.refresh();
    return account;
  }

  issue(key: string): Promise<Issue> {
    return LinearService.Issue(key);
  }

  /** The issues of the user that wait to be started, the most urgent first. */
  async ready(): Promise<IssueSummary[]> {
    return (await LinearService.ReadyIssues()) ?? [];
  }

  /** The user's open issues for an empty query, else the issues matching it. */
  async search(query: string): Promise<IssueSummary[]> {
    return (await LinearService.SearchIssues(query)) ?? [];
  }

  /** Whether a key, such as ENG-123, belongs to a team of the workspace. */
  handles(key: string): boolean {
    const prefix = key.split('-')[0]?.toUpperCase() ?? '';
    return (this.configuration().teamKeys ?? []).includes(prefix);
  }

  /** The address of an issue in the workspace. */
  issueUrl(key: string): string {
    const workspace = this.configuration().organizationKey;
    return workspace
      ? `https://linear.app/${workspace}/issue/${key}`
      : `https://linear.app/issue/${key}`;
  }
}
