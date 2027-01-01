import type { IconName } from '@shared/icon/icon';

/** A permission to give a token, named as the page creating the token does. */
export interface TokenPermission {
  name: string;
  access: 'Read' | 'Read and write';
}

/** What a service is, and what its connection asks for besides a token. */
export interface ConnectionFields {
  icon: IconName;
  title: string;
  /** A few words on what the connection brings. */
  summary: string;
  /** The label of the site field, for services that ask for one. */
  siteLabel?: string;
  sitePlaceholder?: string;
  /** Whether the site may be left empty, as github.com needs none. */
  siteOptional: boolean;
  /** The label of the user field, for services that ask for one. */
  userLabel?: string;
  userPlaceholder?: string;
  userOptional?: boolean;
  /** The page of the service where a token is created, empty without a site. */
  tokenPage: (siteUrl: string, user: string) => string;
  /** What the token needs, for a page that cannot be opened with it chosen already. */
  tokenPermissions?: TokenPermission[];
  /** What else to choose on that page. */
  tokenAdvice?: string;
}

/** The saved connection of a service, without its token. */
export interface ConnectionState {
  siteUrl: string;
  user: string;
  hasToken: boolean;
  /** Whether something is saved, to test and to forget. */
  saved: boolean;
  /** A login used when no token is saved, such as the GitHub CLI's. */
  borrowedFrom?: string;
}

/** Saves, tests and forgets the connection of a service. */
export interface Connector {
  save(request: { siteUrl: string; user: string; token: string }): Promise<void>;
  /** Returns the name of the account the connection uses. */
  test(): Promise<string>;
  disconnect(): Promise<void>;
}

/** Where the test of a connection stands. */
export type ConnectionStatus = 'idle' | 'checking' | 'connected' | 'failed';
