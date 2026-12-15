/** The editor joins lines with line feeds, so text read from disk must too, or it never equals the editor text. */
export function withLineFeeds(text: string): string {
  return text.replace(/\r\n/g, '\n');
}
