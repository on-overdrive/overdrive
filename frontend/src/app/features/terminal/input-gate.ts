/**
 * Passes on what the terminal sends to its process, except while it is muted.
 * xterm.js answers the questions found in the output, such as the cursor
 * position: drawing old output again would type those answers once more.
 */
export class InputGate {
  private muted = false;

  constructor(private readonly send: (data: string) => void) {}

  readonly receive = (data: string): void => {
    if (!this.muted) {
      this.send(data);
    }
  };

  /** Mutes until the returned function is called. */
  mute(): () => void {
    this.muted = true;
    return () => (this.muted = false);
  }
}
