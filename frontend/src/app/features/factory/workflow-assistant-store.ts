import { computed, inject, Injectable, signal } from '@angular/core';
import { AssistantService, type Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';
import { unguardedStages } from './unguarded-stages';
import { WorkflowAssistantSettings } from './workflow-assistant-settings';
import { WorkflowConversations } from './workflow-conversations';
import { withInput } from './workflow-input';

/** What the agent answered about a workflow. */
export interface WorkflowAnswer {
  workflowId: string;
  explanation: string;
  /** How many exchanges came before what this answer proposes or changed. */
  exchangesBefore: number;
  /** The workflow before the agent changed it; undefined when it only replied. */
  before?: Workflow;
  /** What the agent proposes, until the user applies it. */
  proposal?: { from: Workflow; changed: Workflow };
}

/** Changes the workflow on screen as the user asks the default agent to. */
@Injectable({ providedIn: 'root' })
export class WorkflowAssistantStore {
  private readonly factory = inject(FactoryStore);
  private readonly agents = inject(AgentsStore);
  private readonly settings = inject(WorkflowAssistantSettings);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly conversations = inject(WorkflowConversations);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly agentName = computed(() => this.agents.displayName(this.agents.defaultProvider()));
  readonly pending = signal(false);
  private readonly lastAnswer = signal<WorkflowAnswer | undefined>(undefined);
  /** The last answer, while the workflow it is about shows. */
  readonly answer = computed(() => {
    const answer = this.lastAnswer();
    return answer?.workflowId === this.factory.workflow()?.id ? answer : undefined;
  });
  /** Whether the user closed the last answer over the graph; the conversation keeps it. */
  readonly dismissed = signal(false);
  private readonly asked = signal({ workflowId: '', question: '' });
  /** What the agent is working on, while the workflow it is about shows. */
  readonly question = computed(() => {
    const { workflowId, question } = this.asked();
    return this.pending() && workflowId === this.factory.workflow()?.id ? question : '';
  });
  /** What was said of the workflow on screen. */
  readonly conversation = computed(() => this.conversations.of(this.factory.workflow()?.id ?? ''));
  private request: ReturnType<typeof AssistantService.Improve> | undefined;

  /** Reports whether the agent answered: the request can be sent again otherwise. */
  async ask(question: string): Promise<boolean> {
    const before = this.factory.workflow();
    if (!before || this.pending()) {
      return false;
    }
    const proposal = this.answer()?.proposal;
    if (proposal && !this.current(proposal.from)) {
      // The proposal is about a workflow the user changed since.
      this.discard();
    }
    this.asked.set({ workflowId: before.id, question });
    this.pending.set(true);
    const exchanges = this.conversations.of(before.id);
    // The answer whose proposal this request follows up on.
    const shown = this.answer();
    const discussed = shown?.proposal ? shown : undefined;
    const request = AssistantService.Improve({
      // A follow-up is about what was just proposed, and with its input, even one the user never changed, for the agent to change it.
      workflow: withInput(discussed?.proposal?.changed ?? before, {}),
      question,
      exchanges: exchanges
        .filter(({ outcome }) => outcome !== 'dropped')
        .map((exchange) => ({ question: exchange.question, explanation: exchange.explanation })),
      providerIdentifier: this.settings.provider(),
      model: this.settings.model(),
      effort: this.settings.effort(),
    });
    this.request = request;
    try {
      const { explanation: said, workflow } = await request;
      if (this.request !== request) {
        return false;
      }
      const planned = this.settings.mode() === 'plan';
      if (workflow && !planned && !(await this.apply(before, workflow))) {
        return false;
      }
      const explanation =
        said || this.i18n.t(planned ? 'A change is ready to apply' : 'The workflow is changed');
      const outcome = !workflow ? 'answered' : planned ? 'proposed' : 'changed';
      this.conversations.add(before.id, { question, explanation, outcome });
      const exchangesBefore = discussed ? discussed.exchangesBefore : exchanges.length;
      if (outcome === 'changed') {
        // A change made from a proposal makes it too.
        this.conversations.settle(before.id, exchangesBefore, 'changed');
      }
      this.dismissed.set(false);
      this.lastAnswer.set({
        workflowId: before.id,
        exchangesBefore,
        explanation,
        before: workflow && !planned ? before : undefined,
        // A question about a proposal leaves it there to apply.
        proposal:
          workflow && planned
            ? { from: before, changed: workflow }
            : workflow
              ? undefined
              : discussed?.proposal,
      });
      return true;
    } catch (error) {
      if (this.request === request) {
        this.toasts.showFailure(error);
      }
      return false;
    } finally {
      if (this.request === request) {
        this.request = undefined;
        this.pending.set(false);
      }
    }
  }

  stop(): void {
    const request = this.request;
    this.request = undefined;
    this.pending.set(false);
    void request?.cancel();
  }

  /** Puts the workflow back as it was before the last answer. */
  async undo(): Promise<void> {
    const before = this.lastAnswer()?.before;
    this.discard();
    if (before) {
      await this.factory.restore(before);
    }
  }

  /** Applies what the agent proposed; it stays there when it cannot. */
  async applyProposal(): Promise<void> {
    const answer = this.answer();
    if (!answer?.proposal || this.pending()) {
      return;
    }
    const { from, changed } = answer.proposal;
    try {
      if (await this.apply(from, changed)) {
        this.conversations.settle(answer.workflowId, answer.exchangesBefore, 'changed');
        this.lastAnswer.set({ ...answer, before: from, proposal: undefined });
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Forgets the last answer, for the next request not to build on what is not there. */
  discard(): void {
    const answer = this.lastAnswer();
    if (answer) {
      this.conversations.settle(answer.workflowId, answer.exchangesBefore, 'dropped');
    }
    this.lastAnswer.set(undefined);
  }

  /** Forgets what was said of the workflow on screen. */
  startAgain(): void {
    const workflowId = this.factory.workflow()?.id;
    if (workflowId && !this.pending()) {
      this.conversations.clear(workflowId);
      this.lastAnswer.set(undefined);
    }
  }

  /** Applies a change, unless the user made another meanwhile or refuses it. */
  private async apply(before: Workflow, changed: Workflow): Promise<boolean> {
    const former = new Map((before.stages ?? []).map((stage) => [stage.id, stage.agent]));
    const unguarded = (await unguardedStages(changed)).filter(
      ({ id, agent }) => former.get(id)?.mode !== agent.mode,
    );
    const agreed =
      unguarded.length === 0 ||
      (await this.confirmations.ask({
        title: this.i18n.t('Change {name}?', { name: before.name }),
        message: this.i18n.t('Its agents would work without asking for permission in: {stages}.', {
          stages: unguarded.map((stage) => stage.name).join(', '),
        }),
        confirmLabel: this.i18n.t('Change the workflow'),
        tone: 'danger',
      }));
    if (!agreed) {
      return false;
    }
    if (!this.current(before)) {
      this.toasts.show(
        this.i18n.t('The workflow changed while the agent worked on it: ask again'),
        'warning',
      );
      return false;
    }
    await this.factory.replace(changed);
    return true;
  }

  /** Whether a workflow is still as it was. */
  private current(before: Workflow): boolean {
    const current = this.factory.workflows().find((workflow) => workflow.id === before.id);
    return JSON.stringify(current) === JSON.stringify(before);
  }
}
