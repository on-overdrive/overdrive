import { Component, input, output, viewChild } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatDictationButton } from '../chat-dictation-button/chat-dictation-button';
import { ChatModeChip } from '../chat-mode-chip/chat-mode-chip';
import { ChatModelChip } from '../chat-model-chip/chat-model-chip';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/**
 * The tools under the message field: mention files, see or switch the model
 * and the mode, dictate, stop the turn and send.
 */
@Component({
  selector: 'app-chat-composer-toolbar',
  imports: [
    Icon,
    TranslatePipe,
    ChatDictationButton,
    ChatModeChip,
    ChatModelChip,
    ShortcutPopupTrigger,
  ],
  templateUrl: './chat-composer-toolbar.html',
  styleUrl: './chat-composer-toolbar.css',
})
export class ChatComposerToolbar {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly provider = input('');
  readonly agentName = input('');
  readonly working = input(false);
  readonly disabled = input(false);
  /** Whether the agent runs, to take commands such as a change of model. */
  readonly running = input(true);
  /** Whether the message will run as a shell command. */
  readonly shellMode = input(false);
  /** Shows the microphone even when the settings turn dictation off. */
  readonly dictationOffered = input(false);
  readonly canSend = input(false);
  readonly mentionRequested = output();
  /** A command to send the agent, such as a change of model. */
  readonly command = output<string>();
  /** The words dictated, to insert where the cursor is. */
  readonly transcribed = output<string>();
  readonly stopped = output();
  readonly sendRequested = output();
  /** The dictation, which Escape cancels from the field. */
  readonly dictation = viewChild(ChatDictationButton);
}
