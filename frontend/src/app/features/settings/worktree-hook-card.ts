import { Component, inject, input, output, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { onWindows } from '@core/runtime/desktop-host';
import { CodeEditor } from '@shared/code-editor';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Pause after the last key stroke before the hook is saved. */
const SAVE_DELAY_MILLISECONDS = 600;

/** The script run after a worktree is created, for one project or all of them. */
@Component({
  selector: 'app-worktree-hook-card',
  imports: [TranslatePipe, CodeEditor],
  template: `
    <header>
      <ng-content select="[hook-icon]" />
      <span class="title">{{ title() }}</span>
      @if (saved()) {
        <span class="saved">{{ 'Saved' | t }}</span>
      }
    </header>
    <app-code-editor
      [label]="'Worktree hook of {scope}' | t: { scope: (title() | t) }"
      [language]="language"
      [value]="script()"
      (valueChange)="change($event)"
    />
    @if (repositoryScript(); as repositoryScript) {
      <p class="then">
        {{ 'Then' | t }} <span class="monospace">overdrive.yaml</span> {{ 'runs' | t }}
        <code>{{ repositoryScript }}</code>
      </p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      padding: var(--space-5) var(--space-6);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .title {
      flex: 1;
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .saved {
      color: var(--color-success);
      font-size: var(--text-sm);
    }
    app-code-editor {
      height: 96px;
    }
    .then {
      margin: 0;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    code {
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      white-space: pre-wrap;
    }
  `,
})
export class WorktreeHookCard {
  /** The project of the hook; empty for every project. */
  readonly projectId = input('');
  readonly title = input.required<string>();
  readonly script = input('');
  readonly repositoryScript = input('');
  readonly edited = output<string>();

  private readonly toasts = inject(ToastStore);
  protected readonly language = onWindows() ? 'powershell' : 'shell';
  protected readonly saved = signal(false);
  private timer: ReturnType<typeof setTimeout> | undefined;

  protected change(script: string): void {
    this.saved.set(false);
    this.edited.emit(script);
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.save(script), SAVE_DELAY_MILLISECONDS);
  }

  private async save(script: string): Promise<void> {
    try {
      await TasksService.SetWorktreeHook(this.projectId(), script);
      this.saved.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
