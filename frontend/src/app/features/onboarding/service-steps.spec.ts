import { signal, type Type } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { JiraStore } from '@core/integrations/jira-store';
import { LinearStore } from '@core/integrations/linear-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { OnboardingIssueTracker } from './onboarding-issue-tracker/onboarding-issue-tracker';
import { OnboardingSourceControl } from './onboarding-source-control/onboarding-source-control';

const NO_SERVERS = {
  github: { enterpriseUrl: '', hasToken: false, cliInstalled: false },
  gitlab: { siteUrl: '', hasToken: false, cliInstalled: false },
  gitea: { siteUrl: '', hasToken: false },
};

function pick(fixture: ComponentFixture<unknown>, title: string): void {
  const host = fixture.nativeElement as HTMLElement;
  const tile = [...host.querySelectorAll('app-service-picker button')].find((button) =>
    button.textContent?.includes(title),
  );
  (tile as HTMLButtonElement).click();
  fixture.detectChanges();
}

/** The titles of the connection forms on screen. */
function forms(fixture: ComponentFixture<unknown>): (string | undefined)[] {
  const host = fixture.nativeElement as HTMLElement;
  return [...host.querySelectorAll('app-connection-card .title')].map((title) =>
    title.textContent?.trim(),
  );
}

describe('The steps connecting a service', () => {
  const connected = signal<ReadonlySet<string>>(new Set());

  beforeEach(() => {
    connected.set(new Set());
    TestBed.configureTestingModule({
      providers: [
        { provide: ConnectionsStore, useValue: { connected, testAll: () => Promise.resolve() } },
        { provide: ReviewsStore, useValue: { configuration: signal(NO_SERVERS) } },
        { provide: PullRequestBoardStore, useValue: { connected: signal(true) } },
        {
          provide: JiraStore,
          useValue: { configuration: signal({ siteUrl: '', email: '', hasToken: false }) },
        },
        { provide: LinearStore, useValue: { configuration: signal({ hasKey: false }) } },
      ],
    });
  });

  it.each<[string, Type<unknown>, string[]]>([
    ['source control', OnboardingSourceControl, ['GitHub', 'GitLab', 'Gitea']],
    ['issues', OnboardingIssueTracker, ['Jira', 'Linear']],
  ])('%s: shows only the form of the service picked', (_name, step, titles) => {
    const fixture = TestBed.createComponent(step);
    fixture.detectChanges();
    expect(forms(fixture)).toEqual([]);
    for (const title of titles) {
      pick(fixture, title);
      expect(forms(fixture)).toEqual([title]);
    }
  });

  it('tells the permissions a Gitea token needs, and only there', () => {
    const fixture = TestBed.createComponent(OnboardingSourceControl);
    fixture.detectChanges();
    const permissions = () =>
      [...(fixture.nativeElement as HTMLElement).querySelectorAll('.permissions li')].map((item) =>
        item.textContent?.trim().replace(/\s+/g, ' '),
      );
    pick(fixture, 'GitHub');
    expect(permissions()).toEqual([]);
    pick(fixture, 'Gitea');
    expect(permissions()).toEqual(['user Read', 'issue Read', 'repository Read and write']);
  });

  it('marks the services connected already', () => {
    connected.set(new Set(['linear']));
    const fixture = TestBed.createComponent(OnboardingIssueTracker);
    fixture.detectChanges();
    const marks = [
      ...(fixture.nativeElement as HTMLElement).querySelectorAll('app-service-picker button'),
    ].map((button) => button.querySelector('.connected') !== null);
    expect(marks).toEqual([false, true]);
  });
});
