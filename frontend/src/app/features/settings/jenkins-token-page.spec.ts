import { jenkinsTokenPage } from './jenkins-token-page';

describe('jenkinsTokenPage', () => {
  it('opens the security page of the user', () => {
    expect(jenkinsTokenPage('https://jenkins.acme.com', 'ada')).toBe(
      'https://jenkins.acme.com/user/ada/security/',
    );
  });

  it('encodes the user name and keeps the path of the server', () => {
    expect(jenkinsTokenPage('https://acme.com/jenkins', 'ada lovelace')).toBe(
      'https://acme.com/jenkins/user/ada%20lovelace/security/',
    );
  });

  it('falls back to the logged in account, and needs a site', () => {
    expect(jenkinsTokenPage('https://jenkins.acme.com', '')).toBe(
      'https://jenkins.acme.com/me/security/',
    );
    expect(jenkinsTokenPage('', 'ada')).toBe('');
  });
});
