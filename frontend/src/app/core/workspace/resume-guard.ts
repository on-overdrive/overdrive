import { inject, Injectable } from '@angular/core';
import { SandboxChoice, type LimitShare, type PlanShare } from '@backend/domain';
import {
  ResumePolicy,
  Service as TasksService,
  type AgentStartRequest,
  type ResumeCost,
} from '@backend/features/tasks';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** How to go on with a resume: as asked, with a new session, or not at all. */
export type ResumeDecision = 'resume' | 'startFresh' | 'cancel';

const TOKENS_PER_THOUSAND = 1000;

/**
 * Applies the token savings before an agent resumes: asks first when resuming
 * would send a costly conversation again, and tells when a new session starts
 * instead.
 */
@Injectable({ providedIn: 'root' })
export class ResumeGuard {
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  async decide(
    request: Omit<AgentStartRequest, 'resume' | 'startFresh' | 'sandbox'>,
  ): Promise<ResumeDecision> {
    let cost: ResumeCost;
    try {
      cost = await TasksService.ResumeCost({
        ...request,
        resume: true,
        startFresh: false,
        sandbox: SandboxChoice.SandboxChoiceDefault,
      });
    } catch {
      return 'resume';
    }
    if (cost.action === ResumePolicy.ResumePolicyStartFresh) {
      // The backend starts the new session itself.
      this.toasts.show(
        this.i18n.t('A new session starts instead: {reason}', { reason: this.reasonOf(cost) }),
      );
      return 'resume';
    }
    if (cost.action !== ResumePolicy.ResumePolicyWarn) {
      return 'resume';
    }
    const choice = await this.confirmations.choose({
      title: this.i18n.t('Resume this conversation?'),
      message: [
        this.i18n.t('Resuming it is costly: {reason} A new session starts from scratch.', {
          reason: this.reasonOf(cost),
        }),
        ...planShareSentences(cost.planShare, (key, parameters) => this.i18n.t(key, parameters)),
      ].join(' '),
      confirmLabel: 'Resume anyway',
      alternativeLabel: 'Start a new session',
      tone: 'primary',
    });
    return choice === 'confirmed' ? 'resume' : choice === 'alternative' ? 'startFresh' : 'cancel';
  }

  private reasonOf(cost: ResumeCost): string {
    const tokens = Math.round(cost.conversationTokens / TOKENS_PER_THOUSAND);
    if (cost.cacheExpired && cost.largeConversation) {
      return this.i18n.t(
        'its prompt cache expired, so its {tokens}k tokens are read again at the full price.',
        { tokens },
      );
    }
    if (cost.cacheExpired) {
      return this.i18n.t(
        'its prompt cache expired, so the whole conversation is read again at the full price.',
      );
    }
    return this.i18n.t('it holds {tokens}k tokens of context, read again with every message.', {
      tokens,
    });
  }
}

/** Translates a sentence of the interface with its parameters. */
type Translate = (key: string, parameters: Record<string, string>) => string;

/**
 * How much of the plan limits of Claude resuming would use, an estimate the
 * backend learns from the history of the limits; nothing when unknown.
 */
export function planShareSentences(
  planShare: PlanShare | null | undefined,
  translate: Translate,
): string[] {
  const limits: [LimitShare | null | undefined, string][] = [
    [
      planShare?.fiveHour,
      'It would use about {share} of the 5-hour limit of Claude, now at {used}.',
    ],
    [
      planShare?.sevenDay,
      'It would use about {share} of the weekly limit of Claude, now at {used}.',
    ],
  ];
  return limits
    .filter((limit): limit is [LimitShare, string] => !!limit[0])
    .map(([share, sentence]) =>
      translate(sentence, {
        share: shareText(share.percentage),
        used: shareText(share.usedPercentage),
      }),
    );
}

/** A share in percent, rounded; a small share stays visible. */
function shareText(percentage: number): string {
  return percentage > 0 && percentage < 1 ? '<1%' : `${Math.round(percentage)}%`;
}
