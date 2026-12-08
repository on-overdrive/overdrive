import { describe, expect, it } from 'vitest';
import { bytesToBase64, encodeWave, resample } from './wave-audio';

describe('resample', () => {
  it('averages the samples when it lowers the rate', () => {
    const lowered = resample(new Float32Array([0, 1, 1, 1, 0.5, 0.5]), 48_000, 16_000);
    expect(lowered).toHaveLength(2);
    lowered.forEach((sample) => expect(sample).toBeCloseTo(2 / 3));
  });

  it('keeps samples already at the rate', () => {
    const samples = new Float32Array([0.1, 0.2]);
    expect(resample(samples, 16_000, 16_000)).toBe(samples);
  });
});

describe('encodeWave', () => {
  it('writes a mono 16-bit PCM WAV header and clamps the samples', () => {
    const bytes = encodeWave(new Float32Array([0, 1, -1, 2]), 16_000);
    const view = new DataView(bytes.buffer);
    expect(String.fromCharCode(...bytes.subarray(0, 4))).toBe('RIFF');
    expect(String.fromCharCode(...bytes.subarray(8, 12))).toBe('WAVE');
    expect(view.getUint32(24, true)).toBe(16_000);
    expect(view.getUint32(40, true)).toBe(8);
    expect([0, 1, 2, 3].map((index) => view.getInt16(44 + index * 2, true))).toEqual([
      0, 32767, -32768, 32767,
    ]);
  });
});

describe('bytesToBase64', () => {
  it('encodes bytes beyond one chunk', () => {
    const bytes = new Uint8Array(0x8000 + 3).fill(65);
    expect(atob(bytesToBase64(bytes))).toBe('A'.repeat(0x8000 + 3));
  });
});
