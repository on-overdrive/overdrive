/**
 * Orders the output of a terminal around its snapshot. Events that arrive
 * before the snapshot are held; once the snapshot is known, the bytes it
 * already contains are skipped, so nothing is lost or written twice.
 */
export class OutputSequencer {
  private writtenUntil: number | undefined;
  private held: { offset: number; bytes: Uint8Array }[] = [];

  constructor(private readonly write: (bytes: Uint8Array) => void) {}

  /** Writes the snapshot, then the held output that follows it. */
  applySnapshot(bytes: Uint8Array, endOffset: number): void {
    this.write(bytes);
    this.writtenUntil = endOffset;
    const held = this.held;
    this.held = [];
    for (const chunk of held) {
      this.receive(chunk.offset, chunk.bytes);
    }
  }

  /** Writes a chunk found at the given offset of the whole output. */
  receive(offset: number, bytes: Uint8Array): void {
    if (this.writtenUntil === undefined) {
      this.held.push({ offset, bytes });
      return;
    }
    const end = offset + bytes.length;
    if (end <= this.writtenUntil) {
      return;
    }
    const alreadyWritten = Math.max(0, this.writtenUntil - offset);
    this.write(alreadyWritten > 0 ? bytes.subarray(alreadyWritten) : bytes);
    this.writtenUntil = end;
  }
}
