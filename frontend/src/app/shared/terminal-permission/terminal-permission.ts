import { Component, computed, inject, input, output } from '@angular/core';
import type { TerminalMenu } from '@backend/features/conversations';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';

/** The answers of Claude Code, as short as its terminal has them, said in full. */
const ANSWERS: Record<string, string> = {
  always: 'Always allow',
  'this session': 'Allow for this session',
  deny: 'Deny',
};

/** The answer that suits most: it allows, and leaves nothing behind in the settings. */
const MAIN_ANSWER = 'this session';

const SANDBOX_QUESTION = /^Allow (\S+) in the sandbox\?$/;

/**
 * A permission an agent asks for in its terminal while its prompt stays open,
 * such as a site its sandbox blocks, answered here with all its choices.
 */
@Component({
  selector: 'app-terminal-permission',
  imports: [Icon, TranslatePipe],
  templateUrl: './terminal-permission.html',
  styleUrl: './terminal-permission.css',
})
export class TerminalPermission {
  private readonly i18n = inject(I18nStore);
  readonly menu = input.required<TerminalMenu>();
  /** The place of the chosen answer among the options of the menu. */
  readonly answered = output<number>();

  protected readonly question = computed(() => {
    const question = this.menu().question;
    const host = SANDBOX_QUESTION.exec(question)?.[1];
    return host ? this.i18n.t('Allow {host} in the sandbox?', { host }) : question;
  });
  protected readonly answers = computed(() =>
    (this.menu().options ?? []).map(({ label }) => ({
      label: ANSWERS[label] ?? label,
      main: label === MAIN_ANSWER,
    })),
  );
}
