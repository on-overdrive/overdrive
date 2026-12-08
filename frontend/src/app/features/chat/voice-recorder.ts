import { WHISPER_SAMPLE_RATE, bytesToBase64, encodeWave, resample } from './wave-audio';

/** Samples gathered at a time from the microphone. */
const BUFFER_SIZE = 4096;

/**
 * Records the microphone until stopped, and gives the recording as a 16 kHz
 * mono WAV file in base64, as Whisper reads it.
 */
export class VoiceRecorder {
  private stream: MediaStream | undefined;
  private context: AudioContext | undefined;
  private processor: ScriptProcessorNode | undefined;
  private chunks: Float32Array[] = [];

  /** Asks for the microphone, then records. The level goes from 0 to 1. */
  async start(onLevel: (level: number) => void): Promise<void> {
    this.stream = await navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true },
    });
    this.context = new AudioContext();
    const source = this.context.createMediaStreamSource(this.stream);
    this.processor = this.context.createScriptProcessor(BUFFER_SIZE, 1, 1);
    this.chunks = [];
    this.processor.onaudioprocess = (event) => {
      const samples = new Float32Array(event.inputBuffer.getChannelData(0));
      this.chunks.push(samples);
      let sum = 0;
      for (const sample of samples) {
        sum += sample * sample;
      }
      onLevel(Math.min(1, Math.sqrt(sum / samples.length) * 6));
    };
    source.connect(this.processor);
    // The processor runs only when connected to an output; it writes silence.
    this.processor.connect(this.context.destination);
  }

  /** Stops recording and returns the recording, empty when nothing was heard. */
  async stop(): Promise<string> {
    const sampleRate = this.context?.sampleRate ?? WHISPER_SAMPLE_RATE;
    await this.release();
    const length = this.chunks.reduce((total, chunk) => total + chunk.length, 0);
    if (length < sampleRate / 4) {
      return '';
    }
    const samples = new Float32Array(length);
    let offset = 0;
    for (const chunk of this.chunks) {
      samples.set(chunk, offset);
      offset += chunk.length;
    }
    this.chunks = [];
    return bytesToBase64(
      encodeWave(resample(samples, sampleRate, WHISPER_SAMPLE_RATE), WHISPER_SAMPLE_RATE),
    );
  }

  /** Stops recording and drops what was recorded. */
  async cancel(): Promise<void> {
    this.chunks = [];
    await this.release();
  }

  private async release(): Promise<void> {
    if (this.processor) {
      this.processor.onaudioprocess = null;
      this.processor.disconnect();
    }
    this.stream?.getTracks().forEach((track) => track.stop());
    await this.context?.close().catch(() => undefined);
    this.processor = undefined;
    this.stream = undefined;
    this.context = undefined;
  }
}
