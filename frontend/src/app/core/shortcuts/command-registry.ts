import { Injectable, signal } from '@angular/core';
import type { IconName } from '@shared/icon/icon';
import { matchesShortcut } from './shortcut-format';

const OVERRIDES_STORAGE_KEY = 'overdrive.keybindings';

/** An action the user can run from the palette or a shortcut. */
export interface Command {
  identifier: string;
  title: string;
  group: string;
  icon?: IconName;
  shortcut?: string;
  /** Hidden from the palette and shortcuts while it returns false. */
  available?: () => boolean;
  run: () => void;
}

/**
 * Holds every command and runs the one whose shortcut is pressed. Features
 * register their commands; shortcuts can be overridden on this computer.
 */
@Injectable({ providedIn: 'root' })
export class CommandRegistry {
  readonly commands = signal<Command[]>([]);
  private readonly overrides: Record<string, string> = readOverrides();
  private readonly defaults = new Map<string, string | undefined>();

  constructor() {
    document.addEventListener('keydown', (event) => this.handleKey(event), { capture: true });
  }

  /** Registers commands and returns the function that removes them. */
  register(...commands: Command[]): () => void {
    commands.forEach((command) => this.defaults.set(command.identifier, command.shortcut));
    const withOverrides = commands.map((command) => ({
      ...command,
      shortcut: this.overrides[command.identifier] ?? command.shortcut,
    }));
    this.commands.update((current) => [
      ...current.filter(
        (existing) => !withOverrides.some((command) => command.identifier === existing.identifier),
      ),
      ...withOverrides,
    ]);
    const identifiers = new Set(withOverrides.map((command) => command.identifier));
    return () =>
      this.commands.update((current) =>
        current.filter((command) => !identifiers.has(command.identifier)),
      );
  }

  /** Commands available now, for the palette. */
  available(): Command[] {
    return this.commands().filter((command) => command.available?.() ?? true);
  }

  /** A command that is available now, and whose shortcut works then. */
  findAvailable(identifier: string): Command | undefined {
    return this.available().find((command) => command.identifier === identifier);
  }

  run(identifier: string): void {
    this.findAvailable(identifier)?.run();
  }

  /** The shortcut a command comes with, before any change on this computer. */
  defaultShortcut(identifier: string): string | undefined {
    return this.defaults.get(identifier);
  }

  /**
   * Changes the shortcut of a command on this computer: an empty text turns
   * it off, undefined brings its default back.
   */
  changeShortcut(identifier: string, shortcut: string | undefined): void {
    if (shortcut === undefined) {
      delete this.overrides[identifier];
    } else {
      this.overrides[identifier] = shortcut;
    }
    localStorage.setItem(OVERRIDES_STORAGE_KEY, JSON.stringify(this.overrides));
    this.applyShortcut(identifier);
  }

  /** Changes the shortcut a command comes with; one the user set stays. */
  changeDefaultShortcut(identifier: string, shortcut: string): void {
    this.defaults.set(identifier, shortcut);
    this.applyShortcut(identifier);
  }

  private applyShortcut(identifier: string): void {
    const shortcut = this.overrides[identifier] ?? this.defaults.get(identifier);
    this.commands.update((current) =>
      current.map((command) =>
        command.identifier === identifier ? { ...command, shortcut } : command,
      ),
    );
  }

  private handleKey(event: KeyboardEvent): void {
    const command = this.available().find(
      (candidate) => candidate.shortcut && matchesShortcut(event, candidate.shortcut),
    );
    if (!command) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    command.run();
  }
}

function readOverrides(): Record<string, string> {
  try {
    return JSON.parse(localStorage.getItem(OVERRIDES_STORAGE_KEY) ?? '{}') as Record<
      string,
      string
    >;
  } catch {
    return {};
  }
}
