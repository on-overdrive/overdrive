import type { Build, PullRequest } from '@backend/features/reviews';
import type { IconName } from './icon';

/** How a state looks: an icon, a colour and a word. */
export interface StateLook {
  icon: IconName;
  /** A colour variable of the theme. */
  color: string;
  label: string;
}

const PULL_REQUEST_LOOKS: Record<string, StateLook> = {
  open: { icon: 'pullRequest', color: 'var(--color-success)', label: 'Open' },
  draft: { icon: 'pullRequest', color: 'var(--color-text-subtle)', label: 'Draft' },
  merged: { icon: 'merged', color: 'var(--color-accent)', label: 'Merged' },
  closed: { icon: 'pullRequest', color: 'var(--color-danger)', label: 'Closed' },
};

const BUILD_LOOKS: Record<string, StateLook> = {
  failing: { icon: 'failed', color: 'var(--color-danger)', label: 'Failing' },
  running: { icon: 'pending', color: 'var(--color-info)', label: 'Running' },
  pending: { icon: 'pending', color: 'var(--color-text-muted)', label: 'Pending' },
  unstable: { icon: 'warning', color: 'var(--color-warning)', label: 'Unstable' },
  aborted: { icon: 'aborted', color: 'var(--color-text-subtle)', label: 'Aborted' },
  passing: { icon: 'passed', color: 'var(--color-success)', label: 'Passing' },
  none: { icon: 'build', color: 'var(--color-text-subtle)', label: 'Not built' },
};

/** How a forge hosting repositories looks: its name and its icon. */
export interface ForgeLook {
  name: string;
  icon: IconName;
}

const FORGE_LOOKS: Record<string, ForgeLook> = {
  github: { name: 'GitHub', icon: 'github' },
  gitea: { name: 'Gitea', icon: 'fork' },
};

/** The look of a forge, or undefined for one Overdrive does not know. */
export function forgeLook(provider: string): ForgeLook | undefined {
  return FORGE_LOOKS[provider];
}

/** Build states from the worst, as the backend orders them. */
const BUILD_SEVERITY = ['failing', 'running', 'pending', 'unstable', 'aborted', 'passing', 'none'];

export function pullRequestLook(pullRequest: PullRequest): StateLook {
  return PULL_REQUEST_LOOKS[pullRequest.state] ?? PULL_REQUEST_LOOKS['open'];
}

export function buildLook(status: string): StateLook {
  return BUILD_LOOKS[status] ?? BUILD_LOOKS['none'];
}

/** The worst state among builds, or undefined when there is none worth showing. */
export function worstBuildStatus(builds: readonly Build[]): string | undefined {
  const statuses = builds.map((build) => build.status).filter((status) => status !== 'none');
  return BUILD_SEVERITY.find((status) => statuses.includes(status));
}
