import { withLineFeeds } from './line-endings';

describe('withLineFeeds', () => {
  it('turns Windows line endings into line feeds', () => {
    expect(withLineFeeds('a\r\nb\r\n')).toBe('a\nb\n');
  });

  it('leaves line feeds and lone carriage returns as they are', () => {
    expect(withLineFeeds('a\nb\rc')).toBe('a\nb\rc');
  });
});
