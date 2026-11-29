import { Injectable } from '@angular/core';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import type {
  TerminalExitedEvent,
  TerminalFilesDroppedEvent,
  TerminalOutputEvent,
} from '@backend/domain';

/** Receives the events of one terminal. */
export interface TerminalSink {
  output(event: TerminalOutputEvent): void;
  exited(event: TerminalExitedEvent): void;
  filesDropped(event: TerminalFilesDroppedEvent): void;
}

/**
 * Subscribes once to the terminal events of the backend and dispatches them
 * to the terminal they belong to, instead of every terminal view filtering
 * every event.
 */
@Injectable({ providedIn: 'root' })
export class TerminalOutputRouter {
  private readonly sinks = new Map<string, Set<TerminalSink>>();

  constructor() {
    onRuntimeEvent<TerminalOutputEvent>('terminal:output', (event) => {
      this.sinks.get(event.terminalId)?.forEach((sink) => sink.output(event));
    });
    onRuntimeEvent<TerminalExitedEvent>('terminal:exited', (event) => {
      this.sinks.get(event.terminalId)?.forEach((sink) => sink.exited(event));
    });
    onRuntimeEvent<TerminalFilesDroppedEvent>('terminal:files-dropped', (event) => {
      this.sinks.get(event.terminalId)?.forEach((sink) => sink.filesDropped(event));
    });
  }

  /** Registers a sink and returns the function that removes it. */
  register(terminalId: string, sink: TerminalSink): () => void {
    const sinks = this.sinks.get(terminalId) ?? new Set<TerminalSink>();
    sinks.add(sink);
    this.sinks.set(terminalId, sinks);
    return () => {
      sinks.delete(sink);
      if (sinks.size === 0) {
        this.sinks.delete(terminalId);
      }
    };
  }
}
