import { describe, expect, it } from 'vitest';
import { OutputSequencer } from './output-sequencer';

const encoder = new TextEncoder();
const decoder = new TextDecoder();

function collect(): { written: string[]; sequencer: OutputSequencer } {
  const written: string[] = [];
  const sequencer = new OutputSequencer((bytes) => written.push(decoder.decode(bytes)));
  return { written, sequencer };
}

describe('OutputSequencer', () => {
  it('holds output until the snapshot and skips what the snapshot contains', () => {
    const { written, sequencer } = collect();

    sequencer.receive(0, encoder.encode('hello '));
    sequencer.receive(6, encoder.encode('world'));
    sequencer.applySnapshot(encoder.encode('hello wo'), 8);

    expect(written).toEqual(['hello wo', 'rld']);
  });

  it('writes output after the snapshot once', () => {
    const { written, sequencer } = collect();

    sequencer.applySnapshot(encoder.encode('abc'), 3);
    sequencer.receive(3, encoder.encode('def'));
    sequencer.receive(3, encoder.encode('def'));

    expect(written).toEqual(['abc', 'def']);
  });
});

describe('OutputSequencer ordering', () => {
  it('writes a chunk that arrived early once the missing one arrives', () => {
    const { written, sequencer } = collect();

    sequencer.applySnapshot(encoder.encode(''), 0);
    sequencer.receive(3, encoder.encode('[?1h'));
    expect(written).toEqual(['']);

    sequencer.receive(0, encoder.encode('ab\u001b'));
    expect(written).toEqual(['', 'ab\u001b', '[?1h']);
  });
});
