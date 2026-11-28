import {
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import type { MountedEditor } from './code-editor-setup';

/** A small code editor: line numbers, history, search and syntax colours. */
@Component({
  selector: 'app-code-editor',
  template: '',
  styles: `
    :host {
      display: block;
      min-height: 0;
      overflow: hidden;
      border: 1px solid var(--color-border-strong);
      border-radius: var(--radius-md);
      background: var(--color-field);
    }
    :host(:focus-within) {
      border-color: var(--color-accent);
      box-shadow: 0 0 0 3px var(--color-accent-soft);
    }
  `,
})
export class CodeEditor {
  readonly value = input.required<string>();
  /** One of shell, powershell, python or javascript. */
  readonly language = input('');
  readonly label = input('Code');
  readonly valueChange = output<string>();

  private readonly editor = signal<MountedEditor | undefined>(undefined);

  constructor() {
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    const destroyRef = inject(DestroyRef);
    afterNextRender(async () => {
      const { mountEditor } = await import('./code-editor-setup');
      if (destroyRef.destroyed) {
        return;
      }
      this.editor.set(
        mountEditor(host.nativeElement, {
          value: this.value(),
          language: this.language(),
          label: this.label(),
          changed: (value) => this.valueChange.emit(value),
        }),
      );
    });
    // A new value from outside, such as another script, replaces the text.
    effect(() => this.editor()?.setValue(this.value()));
    effect(() => this.editor()?.setLanguage(this.language()));
    destroyRef.onDestroy(() => this.editor()?.destroy());
  }
}
