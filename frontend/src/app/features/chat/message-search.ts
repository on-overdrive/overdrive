/** What one match may span: words never match across two of these. */
const BLOCK_SELECTOR = 'p, li, th, td, pre, button, .name, .summary, .bubble, .notice';
/** What the chat draws around the words of a message, left out of the search. */
const DECORATION_SELECTOR =
  'app-icon, kbd, .marker, .thinking, .sent-at, .queued-label, .sending-label';

/** Where a text node starts in the text of its block. */
interface TextPiece {
  node: Text;
  start: number;
}

interface TextBlock {
  element: Element | null;
  text: string;
  pieces: TextPiece[];
}

/**
 * Finds a text in the messages shown under an element, whatever its case. A
 * match may cross bold words, links and inline code, but not two paragraphs.
 */
export function findInMessages(root: HTMLElement, query: string): Range[] {
  if (query.trim() === '') {
    return [];
  }
  const expression = searchExpression(query);
  return textBlocks(root).flatMap((block) =>
    [...block.text.matchAll(expression)].map((match) =>
      rangeOf(block, match.index, match.index + match[0].length),
    ),
  );
}

/** The query taken literally, where any blank matches any other, such as a line break. */
function searchExpression(query: string): RegExp {
  const literal = query.replace(/[\\^$.*+?()[\]{}|/]/g, '\\$&').replace(/\s+/g, '\\s+');
  return new RegExp(literal, 'giu');
}

function textBlocks(root: HTMLElement): TextBlock[] {
  const blocks: TextBlock[] = [];
  for (const message of root.querySelectorAll('app-chat-message')) {
    const walker = document.createTreeWalker(message, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      const node = walker.currentNode as Text;
      const parent = node.parentElement;
      if (!parent || parent.closest(DECORATION_SELECTOR)) {
        continue;
      }
      const element = parent.closest(BLOCK_SELECTOR) ?? message;
      let block = blocks.at(-1);
      if (block?.element !== element) {
        block = { element, text: '', pieces: [] };
        blocks.push(block);
      }
      block.pieces.push({ node, start: block.text.length });
      block.text += node.data;
    }
  }
  return blocks;
}

function rangeOf(block: TextBlock, start: number, end: number): Range {
  const range = document.createRange();
  const first = block.pieces.filter((piece) => piece.start <= start).at(-1)!;
  const last = block.pieces.filter((piece) => piece.start < end).at(-1)!;
  range.setStart(first.node, start - first.start);
  range.setEnd(last.node, end - last.start);
  return range;
}

/** Scrolls a match to the middle of the list, and of the blocks that scroll inside it. */
export function revealMatch(match: Range, list: HTMLElement): void {
  let element = match.startContainer.parentElement;
  while (element && list.contains(element)) {
    if (element.scrollHeight > element.clientHeight || element.scrollWidth > element.clientWidth) {
      scrollInto(match, element);
    }
    element = element.parentElement;
  }
}

function scrollInto(match: Range, element: HTMLElement): void {
  const { overflowX, overflowY } = getComputedStyle(element);
  const shown = element.getBoundingClientRect();
  const found = match.getBoundingClientRect();
  if (scrolls(overflowY) && (found.top < shown.top || found.bottom > shown.bottom)) {
    element.scrollTop += (found.top + found.bottom - shown.top - shown.bottom) / 2;
  }
  if (scrolls(overflowX) && (found.left < shown.left || found.right > shown.right)) {
    element.scrollLeft += (found.left + found.right - shown.left - shown.right) / 2;
  }
}

function scrolls(overflow: string): boolean {
  return overflow === 'auto' || overflow === 'scroll';
}
