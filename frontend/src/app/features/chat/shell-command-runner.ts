import { Injectable, signal } from '@angular/core';

/**
 * Runs the commands an agent proposes in its answers, in its shell mode. The
 * chat that provides it says how, and when the agent can take one.
 */
@Injectable()
export class ShellCommandRunner {
  readonly available = signal(false);
  private runCommand: (message: string) => void = () => undefined;

  use(runCommand: (message: string) => void): void {
    this.runCommand = runCommand;
  }

  run(message: string): void {
    if (this.available()) {
      this.runCommand(message);
    }
  }
}

/**
 * The message that runs the command of a block of code, when it is one line
 * starting with "!"; empty for any other code, such as several commands.
 */
export function shellModeMessage(language: string, code: string): string {
  const command = code.trim();
  const shell = ['', 'sh', 'bash', 'zsh', 'shell', 'console'].includes(language.toLowerCase());
  return shell && /^![ \t]*[^\s!=][^\n]*$/.test(command) ? command : '';
}
