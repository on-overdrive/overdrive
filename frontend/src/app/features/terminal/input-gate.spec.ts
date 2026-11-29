import { Terminal } from '@xterm/xterm';
import { describe, expect, it } from 'vitest';
import { InputGate } from './input-gate';
import { OutputSequencer } from './output-sequencer';

const ASK_CURSOR_POSITION = '\u001b[6n';

/** Draws a snapshot then live output, and returns what reached the process. */
async function sentWhileDrawing(alreadyShown: boolean): Promise<string[]> {
  const sent: string[] = [];
  const terminal = new Terminal();
  const gate = new InputGate((data) => sent.push(data));
  terminal.onData(gate.receive);
  const sequencer = new OutputSequencer((bytes, written) => terminal.write(bytes, written));
  const snapshot = new TextEncoder().encode(ASK_CURSOR_POSITION);

  // Live output held until the snapshot is drawn.
  sequencer.receive(snapshot.length, new TextEncoder().encode(`ab${ASK_CURSOR_POSITION}`));
  sequencer.applySnapshot(snapshot, snapshot.length, alreadyShown ? gate.mute() : undefined);
  await new Promise<void>((resolve) => terminal.write('', resolve));
  terminal.dispose();
  return sent;
}

describe('InputGate', () => {
  it('answers what a terminal shown for the first time asks', async () => {
    expect(await sentWhileDrawing(false)).toEqual(['\u001b[1;1R', '\u001b[1;3R']);
  });

  it('answers only the live output when the snapshot was shown before', async () => {
    expect(await sentWhileDrawing(true)).toEqual(['\u001b[1;3R']);
  });
});
