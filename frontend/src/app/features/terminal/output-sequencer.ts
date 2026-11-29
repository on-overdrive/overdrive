/** How long output waits for a missing earlier chunk before moving on. */
const GAP_TIMEOUT_MILLISECONDS = 250;

/**
 * Orders the output of a terminal around its snapshot. Events that arrive
 * before the snapshot are held; once the snapshot is known, the bytes it
 * already contains are skipped, so nothing is written twice. A chunk that
 * arrives ahead of a missing one waits for it, briefly, so escape sequences
 * are never cut in two.
 */
export class OutputSequencer {
  private writtenUntil: number | undefined;
  private held: { offset: number; bytes: Uint8Array }[] = [];
  private gapTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly write: (bytes: Uint8Array, written?: () => void) => void) {}

  /**
   * Writes the snapshot, then the held output that follows it. `drawn` is
   * called once the snapshot itself is processed.
   */
  applySnapshot(bytes: Uint8Array, endOffset: number, drawn?: () => void): void {
    this.write(bytes, drawn);
    this.writtenUntil = endOffset;
    this.drain();
  }

  /** Receives a chunk found at the given offset of the whole output. */
  receive(offset: number, bytes: Uint8Array): void {
    this.held.push({ offset, bytes });
    if (this.writtenUntil !== undefined) {
      this.drain();
    }
  }

  dispose(): void {
    clearTimeout(this.gapTimer);
  }

  /** Writes every held chunk that continues the written output. */
  private drain(): void {
    this.held.sort((first, second) => first.offset - second.offset);
    while (this.held.length > 0 && this.writtenUntil !== undefined) {
      const next = this.held[0];
      const end = next.offset + next.bytes.length;
      if (end <= this.writtenUntil) {
        this.held.shift();
        continue;
      }
      if (next.offset > this.writtenUntil) {
        this.waitForGap();
        return;
      }
      this.held.shift();
      const alreadyWritten = this.writtenUntil - next.offset;
      this.write(alreadyWritten > 0 ? next.bytes.subarray(alreadyWritten) : next.bytes);
      this.writtenUntil = end;
    }
    clearTimeout(this.gapTimer);
    this.gapTimer = undefined;
  }

  /** A chunk that never comes is given up on, so the output never stalls. */
  private waitForGap(): void {
    if (this.gapTimer !== undefined) {
      return;
    }
    this.gapTimer = setTimeout(() => {
      this.gapTimer = undefined;
      const next = this.held[0];
      if (next && this.writtenUntil !== undefined && next.offset > this.writtenUntil) {
        this.writtenUntil = next.offset;
      }
      this.drain();
    }, GAP_TIMEOUT_MILLISECONDS);
  }
}
