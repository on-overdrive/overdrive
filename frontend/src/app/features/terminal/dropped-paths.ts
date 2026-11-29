/** Characters a Unix shell reads as something else than themselves. */
const SPECIAL_CHARACTERS = /[\s"'`\\$&;|<>()[\]{}*?!#~]/g;

/**
 * Dropped files as typed by a system terminal: escaped paths, separated and
 * followed by a space, which agents recognise to attach images.
 */
export function droppedPathsText(paths: string[], windows: boolean): string {
  return paths
    .map((path) => {
      if (windows) {
        return /[\s&()^;,]/.test(path) ? `"${path}"` : path;
      }
      return path.replace(SPECIAL_CHARACTERS, '\\$&');
    })
    .map((path) => `${path} `)
    .join('');
}
