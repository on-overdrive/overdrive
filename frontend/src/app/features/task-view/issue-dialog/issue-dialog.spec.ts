import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { IssueDialog } from './issue-dialog';

const ISSUE = {
  key: 'WEB-42',
  summary: 'Fix the login redirect',
  description: '## Steps\n\n1. Open **Safari**\n2. Read [the docs](https://example.test)\n',
  comments: [{ author: 'Grace', body: 'See `login.ts`', created: '2026-11-20T10:00:00.000+0000' }],
} as unknown as TrackerIssue;

describe('IssueDialog', () => {
  it('shows the Markdown of the description and the comments', async () => {
    TestBed.configureTestingModule({
      providers: [
        {
          provide: IssueTrackersStore,
          useValue: { issue: () => Promise.resolve(ISSUE), trackerOf: () => undefined },
        },
      ],
    });
    const fixture = TestBed.createComponent(IssueDialog);
    fixture.componentRef.setInput('key', 'WEB-42');
    await fixture.whenStable();
    await fixture.whenStable();
    const page = fixture.nativeElement as HTMLElement;
    expect(page.querySelector('.heading')?.textContent?.trim()).toBe('Steps');
    expect(page.querySelectorAll('.list li')).toHaveLength(2);
    expect(page.querySelector('.list strong')?.textContent).toBe('Safari');
    expect(page.querySelector('.list a')?.textContent).toBe('the docs');
    expect(page.querySelector('.comment code')?.textContent).toBe('login.ts');
    expect(page.textContent).not.toContain('**');
  });
});
