import { Injectable, computed, inject, signal } from '@angular/core';
import type { IssueTracker } from './issue-trackers-store';
import { JiraStore } from './jira-store';
import { LinearStore } from './linear-store';
import { ReviewsStore, type GitServer, type ReviewService } from './reviews-store';

/** A service the settings connect with a token, or with the login of its command line. */
export type ConnectedService = ReviewService | IssueTracker;

const GIT_SERVERS: readonly GitServer[] = ['github', 'gitlab', 'gitea'];

type Verdict = 'connected' | 'failed';

/**
 * Which services are connected, for the marks of the settings and the setup.
 * A saved token counts until a test fails; the login of a command line tool
 * counts once a test passes, as the tool may be installed but logged out.
 */
@Injectable({ providedIn: 'root' })
export class ConnectionsStore {
  private readonly reviews = inject(ReviewsStore);
  private readonly jira = inject(JiraStore);
  private readonly linear = inject(LinearStore);

  private readonly verdicts = signal<Partial<Record<ConnectedService, Verdict>>>({});
  /** Counts the tests of each service: only the latest one tells its state. */
  private readonly tests = new Map<ConnectedService, number>();

  /** The services with a saved token. */
  private readonly withToken = computed<ConnectedService[]>(() => {
    const { accounts, jenkins, sonar } = this.reviews.configuration();
    const hasAccount = (server: GitServer) =>
      (accounts ?? []).some((account) => account.provider === server && account.hasToken);
    const saved: Record<ConnectedService, boolean> = {
      github: hasAccount('github'),
      gitlab: hasAccount('gitlab'),
      gitea: hasAccount('gitea'),
      jenkins: jenkins.siteUrl !== '' && jenkins.hasToken,
      sonar: sonar.hasToken,
      jira: this.jira.connected(),
      linear: this.linear.connected(),
    };
    return (Object.keys(saved) as ConnectedService[]).filter((service) => saved[service]);
  });

  /** The services worth a test: those with a token, or a command line to borrow a login from. */
  readonly testable = computed<ConnectedService[]>(
    () => {
      const { github, gitlab } = this.reviews.configuration().commandLineTools;
      return [
        ...new Set<ConnectedService>([
          ...this.withToken(),
          ...(github ? (['github'] as const) : []),
          ...(gitlab ? (['gitlab'] as const) : []),
        ]),
      ];
    },
    { equal: (left, right) => left.join() === right.join() },
  );

  readonly connected = computed<ReadonlySet<ConnectedService>>(() => {
    const verdicts = this.verdicts();
    const withToken = this.withToken();
    return new Set(
      this.testable().filter((service) =>
        withToken.includes(service)
          ? verdicts[service] !== 'failed'
          : verdicts[service] === 'connected',
      ),
    );
  });

  /** Tests every service that can be, each on its own: one failing hides no other. */
  async testAll(): Promise<void> {
    await Promise.allSettled(this.testable().map((service) => this.test(service)));
  }

  /** Tests a service and returns the name of the account it is connected with. */
  test(service: ConnectedService): Promise<string> {
    return this.conclude(service, () => this.accountOf(service));
  }

  /**
   * Tests one account of a server and returns its login. The server stays
   * connected while another of its accounts may work.
   */
  async testAccount(server: GitServer, accountId: string): Promise<string> {
    const others = this.reviews.accountsOf(server).some((account) => account.id !== accountId);
    return others
      ? this.reviews.testAccount(accountId)
      : this.conclude(server, () => this.reviews.testAccount(accountId));
  }

  private async conclude(service: ConnectedService, read: () => Promise<string>): Promise<string> {
    const test = (this.tests.get(service) ?? 0) + 1;
    this.tests.set(service, test);
    const settle = (verdict: Verdict): void => {
      if (this.tests.get(service) === test) {
        this.verdicts.update((verdicts) => ({ ...verdicts, [service]: verdict }));
      }
    };
    try {
      const account = await read();
      settle('connected');
      return account;
    } catch (error) {
      settle('failed');
      throw error;
    }
  }

  private async accountOf(service: ConnectedService): Promise<string> {
    if (service === 'jira') {
      return (await this.jira.testConnection()).displayName;
    }
    if (service === 'linear') {
      const { displayName, organization } = await this.linear.testConnection();
      return organization ? `${displayName} (${organization})` : displayName;
    }
    const server = GIT_SERVERS.find((candidate) => candidate === service);
    return server ? this.reviews.testServer(server) : this.reviews.testConnection(service);
  }
}
