/** The sample rate Whisper listens at. */
export const WHISPER_SAMPLE_RATE = 16_000;

/**
 * Brings samples recorded at one rate to another, averaging the samples
 * each output sample covers when it lowers the rate.
 */
export function resample(samples: Float32Array, fromRate: number, toRate: number): Float32Array {
  if (fromRate === toRate) {
    return samples;
  }
  const ratio = fromRate / toRate;
  const output = new Float32Array(Math.floor(samples.length / ratio));
  for (let index = 0; index < output.length; index++) {
    const start = index * ratio;
    const end = Math.min(samples.length, (index + 1) * ratio);
    if (ratio <= 1) {
      // Raising the rate: between two samples, a straight line.
      const left = Math.floor(start);
      const right = Math.min(left + 1, samples.length - 1);
      const weight = start - left;
      output[index] = samples[left] * (1 - weight) + samples[right] * weight;
      continue;
    }
    let sum = 0;
    let count = 0;
    for (let position = Math.floor(start); position < end; position++) {
      sum += samples[position];
      count++;
    }
    output[index] = count > 0 ? sum / count : 0;
  }
  return output;
}

/** A mono 16-bit PCM WAV file of samples between -1 and 1. */
export function encodeWave(samples: Float32Array, sampleRate: number): Uint8Array {
  const bytes = new Uint8Array(44 + samples.length * 2);
  const view = new DataView(bytes.buffer);
  const text = (offset: number, value: string): void =>
    [...value].forEach((character, index) =>
      view.setUint8(offset + index, character.charCodeAt(0)),
    );
  text(0, 'RIFF');
  view.setUint32(4, 36 + samples.length * 2, true);
  text(8, 'WAVE');
  text(12, 'fmt ');
  view.setUint32(16, 16, true);
  view.setUint16(20, 1, true); // PCM
  view.setUint16(22, 1, true); // mono
  view.setUint32(24, sampleRate, true);
  view.setUint32(28, sampleRate * 2, true);
  view.setUint16(32, 2, true);
  view.setUint16(34, 16, true);
  text(36, 'data');
  view.setUint32(40, samples.length * 2, true);
  samples.forEach((sample, index) => {
    const clamped = Math.max(-1, Math.min(1, sample));
    view.setInt16(44 + index * 2, clamped < 0 ? clamped * 0x8000 : clamped * 0x7fff, true);
  });
  return bytes;
}

/** Bytes in base64, a chunk at a time so a long recording fits the stack. */
export function bytesToBase64(bytes: Uint8Array): string {
  let binary = '';
  for (let start = 0; start < bytes.length; start += 0x8000) {
    binary += String.fromCharCode(...bytes.subarray(start, start + 0x8000));
  }
  return btoa(binary);
}
