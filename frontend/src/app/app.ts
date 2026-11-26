import { Component, inject, signal } from '@angular/core';
import { Service as TerminalService } from '@backend/features/terminals';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ThemeStore } from '@core/theme/theme-store';
import { TerminalView } from '@features/terminal/terminal-view';

@Component({
  selector: 'app-root',
  imports: [TerminalView],
  template: `
    @if (terminalId(); as id) {
      <app-terminal-view [terminalId]="id" [focused]="true" />
    }
  `,
  styles: ':host { display: block; height: 100vh; }',
})
export class App {
  protected readonly terminalId = signal<string | undefined>(undefined);

  constructor() {
    inject(ThemeStore);
    if (inDesktopHost()) {
      void TerminalService.OpenShell({
        terminalId: '',
        taskId: '',
        workingDirectory: '',
        columns: 0,
        rows: 0,
      }).then((description) => this.terminalId.set(description.id));
    }
  }
}
