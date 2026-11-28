/**
 * The page of Jenkins where a user creates API tokens. Without a user name,
 * `me` stands for the account logged in to the browser. Empty without a site.
 */
export function jenkinsTokenPage(siteUrl: string, user: string): string {
  if (!siteUrl) {
    return '';
  }
  const path = user ? `user/${encodeURIComponent(user)}` : 'me';
  return `${siteUrl}/${path}/security/`;
}
