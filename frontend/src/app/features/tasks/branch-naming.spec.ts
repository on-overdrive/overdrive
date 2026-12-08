import { describe, expect, it } from 'vitest';
import {
  branchNameFor,
  branchPrefixOf,
  issueKeyIn,
  issueKeyOf,
  issueReferenceOf,
  replaceIssueLink,
  slugify,
} from './branch-naming';

describe('branch naming', () => {
  it('slugifies like the worktree manager', () => {
    expect(slugify('  Réparer la redirection — Safari! ')).toBe('reparer-la-redirection-safari');
  });

  it('replaces a pasted Jira link by its key', () => {
    expect(replaceIssueLink('https://acme.atlassian.net/browse/WEB-42 ')).toEqual({
      title: 'WEB-42 ',
      link: 'https://acme.atlassian.net/browse/WEB-42',
    });
    expect(
      replaceIssueLink('Fix https://acme.atlassian.net/jira/software?selectedIssue=WEB-7&x=1')
        .title,
    ).toBe('Fix WEB-7 ');
    expect(replaceIssueLink('Fix the login').link).toBeUndefined();
  });

  it('reads the key of a Linear link', () => {
    expect(issueKeyIn('https://linear.app/acme/issue/ENG-123/fix-the-login')).toEqual({
      key: 'ENG-123',
      link: 'https://linear.app/acme/issue/ENG-123/fix-the-login',
    });
    expect(replaceIssueLink('https://linear.app/acme/issue/ENG-123/fix-the-login').title).toBe(
      'ENG-123 ',
    );
  });

  it('reads the key or the link an issue field holds', () => {
    expect(issueKeyIn(' web-42 ')).toEqual({ key: 'WEB-42' });
    expect(issueKeyIn('https://acme.atlassian.net/browse/WEB-42?focused=1')).toEqual({
      key: 'WEB-42',
      link: 'https://acme.atlassian.net/browse/WEB-42?focused=1',
    });
    expect(issueKeyIn('WEB-')).toBeUndefined();
    expect(issueKeyIn('Fix WEB-42')).toBeUndefined();
  });

  it('finds the issue a title starts with', () => {
    expect(issueReferenceOf('WEB-42 Fix the login')).toEqual({
      key: 'WEB-42',
      summary: 'Fix the login',
    });
    expect(issueReferenceOf('[WEB-42]: Fix')?.key).toBe('WEB-42');
    expect(issueReferenceOf('Support UTF-8 names')).toBeUndefined();
  });

  it('names the branch after the issue and the title', () => {
    expect(branchNameFor('WEB-42 Fix the login', 'feature/')).toBe('feature/WEB-42-fix-the-login');
    expect(branchNameFor('WEB-42', '')).toBe('WEB-42');
    expect(branchNameFor('Fix the login', '')).toBe('fix-the-login');
    expect(branchNameFor('   ', 'feature/')).toBe('');
  });

  it('keeps the prefix of a branch name', () => {
    expect(branchPrefixOf('feature/team/login')).toBe('feature/team/');
    expect(branchPrefixOf('login')).toBe('');
  });

  it('finds the issue of a task in its title or its branch', () => {
    expect(issueKeyOf('WEB-42 Fix the login', 'anything')).toBe('WEB-42');
    expect(issueKeyOf('Fix the login', 'feature/WEB-42-fix-the-login')).toBe('WEB-42');
    expect(issueKeyOf('Fix the login', 'WEB-42')).toBe('WEB-42');
    expect(issueKeyOf('Support UTF-8', 'support-utf-8')).toBeUndefined();
  });
});
