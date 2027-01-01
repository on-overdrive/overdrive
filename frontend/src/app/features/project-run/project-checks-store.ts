import { Injectable, signal } from '@angular/core';
import { Service as ChecksService } from '@backend/features/checks';

/**
 * The command that checks the work done in each project, as last read or
 * saved: the run settings of a project and the factory show and change the
 * same one. Only the user changes it, here.
 */
@Injectable({ providedIn: 'root' })
export class ProjectChecksStore {
  private readonly commands = signal<Readonly<Record<string, string>>>({});

  /** The command of a project, empty without one; undefined until it is read. */
  commandOf(projectId: string): string | undefined {
    return this.commands()[projectId];
  }

  async load(projectId: string): Promise<string> {
    const command = await ChecksService.Command(projectId);
    this.keep(projectId, command);
    return command;
  }

  /** Saves the command of a project; an empty one removes it. */
  async save(projectId: string, command: string): Promise<void> {
    const trimmed = command.trim();
    await ChecksService.Save(projectId, trimmed);
    this.keep(projectId, trimmed);
  }

  private keep(projectId: string, command: string): void {
    this.commands.update((commands) => ({ ...commands, [projectId]: command }));
  }
}
