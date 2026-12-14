import { Injectable, computed, inject, signal } from '@angular/core';
import type { IssueTracker } from './issue-trackers-store';
import { JiraStore } from './jira-store';
import { LinearStore } from './linear-store';
import { ReviewsStore, type ReviewService } from './reviews-store';

/** A service the settings connect with a token, or with the login of its command line. */
export type ConnectedService = ReviewService | IssueTracker;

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
    const { github, gitlab, gitea, jenkins, sonar } = this.reviews.configuration();
    const saved: Record<ConnectedService, boolean> = {
      github: github.hasToken,
      gitlab: gitlab.hasToken,
      gitea: gitea.siteUrl !== '' && gitea.hasToken,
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
      const { github, gitlab } = this.reviews.configuration();
      return [
        ...new Set<ConnectedService>([
          ...this.withToken(),
          ...(github.cliInstalled ? (['github'] as const) : []),
          ...(gitlab.cliInstalled ? (['gitlab'] as const) : []),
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
  async test(service: ConnectedService): Promise<string> {
    const test = (this.tests.get(service) ?? 0) + 1;
    this.tests.set(service, test);
    const conclude = (verdict: Verdict): void => {
      if (this.tests.get(service) === test) {
        this.verdicts.update((verdicts) => ({ ...verdicts, [service]: verdict }));
      }
    };
    try {
      const account = await this.accountOf(service);
      conclude('connected');
      return account;
    } catch (error) {
      conclude('failed');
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
    return this.reviews.testConnection(service);
  }
}
