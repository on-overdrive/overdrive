/**
 * The path of an attached file as an agent reads it in a pasted message:
 * quoted on Windows, its special characters escaped elsewhere, as a path
 * dropped in a terminal.
 */
export function attachedPath(path: string, windows: boolean): string {
  if (windows) {
    return /[\s&()^;,]/.test(path) ? `"${path}"` : path;
  }
  return path.replace(/[\s'"\\()&;|<>$`!*?[\]{}#~]/g, '\\$&');
}
