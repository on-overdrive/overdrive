const REMOTE_PREFIXES = ['refs/remotes/origin/', 'remotes/origin/', 'origin/', 'refs/heads/'];
const COMMIT_HASH = /^[0-9a-f]{7,40}$/;

/**
 * The branch a pull request merges into: the branch the task started from,
 * without its remote, else the base branch of the project.
 */
export function baseBranchOf(startPoint: string, projectBaseBranch: string): string {
  let name = startPoint.trim();
  const prefix = REMOTE_PREFIXES.find((candidate) => name.startsWith(candidate));
  if (prefix) {
    name = name.slice(prefix.length);
  }
  return name === '' || name === 'HEAD' || COMMIT_HASH.test(name) ? projectBaseBranch : name;
}
