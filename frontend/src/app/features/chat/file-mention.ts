/**
 * The @ mention of a file for an agent: relative to the worktree when the
 * file is inside it, absolute otherwise, quoted when it holds a space.
 */
export function fileMention(path: string, worktreePath: string): string {
  const root = worktreePath.replace(/[\\/]+$/, '');
  let mentioned = path;
  if (root && (path.startsWith(root + '/') || path.startsWith(root + '\\'))) {
    mentioned = path.slice(root.length + 1).replace(/\\/g, '/');
  }
  return /\s/.test(mentioned) ? `@"${mentioned}"` : `@${mentioned}`;
}
