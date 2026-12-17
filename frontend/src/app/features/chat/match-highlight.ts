/** The names the global styles give their colors to. */
const MATCH_HIGHLIGHT = 'chat-search-match';
const CURRENT_HIGHLIGHT = 'chat-search-current';

/**
 * Colors the matches of one chat without touching its messages. The page has
 * one highlight of each name, which the chats on screen share.
 */
export class MatchHighlight {
  private drawn: { name: string; range: Range }[] = [];

  show(matches: readonly Range[], current: Range | undefined): void {
    this.clear();
    for (const range of matches) {
      this.draw(range === current ? CURRENT_HIGHLIGHT : MATCH_HIGHLIGHT, range);
    }
  }

  clear(): void {
    for (const { name, range } of this.drawn) {
      CSS.highlights.get(name)?.delete(range);
    }
    this.drawn = [];
  }

  private draw(name: string, range: Range): void {
    // An older web view has no highlights: the search still scrolls to its matches.
    if (typeof Highlight === 'undefined') {
      return;
    }
    const highlight = CSS.highlights.get(name) ?? new Highlight();
    highlight.add(range);
    CSS.highlights.set(name, highlight);
    this.drawn.push({ name, range });
  }
}
