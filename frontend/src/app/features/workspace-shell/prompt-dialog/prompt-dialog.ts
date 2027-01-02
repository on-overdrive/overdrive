import { Component, ElementRef, inject, viewChild } from '@angular/core';
import { PromptStore } from '@core/dialogs/prompt-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** Asks the pending question of the prompt store. */
@Component({
  selector: 'app-prompt-dialog',
  imports: [TranslatePipe, DialogFrame, Autofocus, ShortcutPopupTrigger],
  templateUrl: './prompt-dialog.html',
  styleUrl: './prompt-dialog.css',
})
export class PromptDialog {
  protected readonly option = viewChild<ElementRef<HTMLInputElement>>('option');
  protected readonly prompts = inject(PromptStore);
}
