import { Browser } from '@wailsio/runtime';

/**
 * The schemes a link may open. An agent, a file or a plugin can write any
 * link, and the system hands other schemes to whatever application claims
 * them, which can run code.
 */
const OPENABLE_SCHEMES = new Set(['http:', 'https:', 'mailto:']);

/** Whether a link leads to a web page or an email, the only ones opened. */
export function isOpenableUrl(url: string): boolean {
  try {
    return OPENABLE_SCHEMES.has(new URL(url).protocol);
  } catch {
    return false;
  }
}

/** Opens a web page or an email in the default application; ignores any other link. */
export async function openExternalUrl(url: string): Promise<void> {
  if (isOpenableUrl(url)) {
    await Browser.OpenURL(url);
  }
}
