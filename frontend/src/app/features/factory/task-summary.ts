import { computed, inject, Injectable, type Signal } from '@angular/core';
import { TestListState } from '@backend/features/workflows';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { forgeLook } from '@shared/review-states';
import { AgentWords } from './agent-words';
import { FactoryStore } from './factory-store';
import { waitsForAnswer, type FactoryTask } from './factory-task';
import { FactoryViewStore } from './factory-view-store';
import { QuestionsStore } from './questions-store';
import { approvedStages } from './stage-paths';
import { TaskChanges } from './task-changes';
import { TaskMoves } from './task-moves';
import { sentenceOf, speaksForItself, takesAnswer } from './task-sentences';
import {
  asksSomething,
  failedChecksOf,
  isForUser,
  isTested,
  nextStepOf,
  reportFor,
  sinceWhen,
  situationOf,
  type BranchState,
} from './task-situation';
import type { StepContext } from './task-step-words';
import { TestListsStore } from './test-lists-store';
import { TestReturns } from './test-returns';

const MESSAGE_LINES = 6;
/** Beside the cases to test, or once the task is done, a report is not the first thing to read. */
const SUMMARY_LINES = 3;

/** What the details of a task show of it: one thing to read, and one to do or answer. */
@Injectable()
export class TaskSummary {
  private readonly agents = inject(AgentsStore);
  private readonly changes = inject(TaskChanges);
  private readonly exits = inject(SandboxExitsStore);
  private readonly history = inject(TaskMoves);
  private readonly questions = inject(QuestionsStore);
  private readonly returns = inject(TestReturns);
  private readonly reviews = inject(ReviewsStore);
  private readonly store = inject(FactoryStore);
  private readonly tests = inject(TestListsStore);
  private readonly views = inject(FactoryViewStore);
  private readonly words = inject(AgentWords);

  /** The task on screen, which its details give when they are made. */
  entry!: Signal<FactoryTask>;

  /** The pull request, while it is still to merge. */
  readonly pullRequest = computed(() => {
    const pullRequest = this.reviews.reviewOf(this.entry().task.id)?.pullRequest;
    return ['open', 'draft'].includes(pullRequest?.state ?? '') ? pullRequest! : undefined;
  });
  private readonly cases = computed(() => this.tests.listOf(this.entry().task.id));
  /** What is on the branch. The cases are written for the surest base, and may know better. */
  private readonly branch = computed((): BranchState => {
    const empty = this.cases()?.state === TestListState.TestsUnchanged;
    const changed = empty ? false : this.changes.of(this.entry().task.id);
    return { changed, mergeable: !!this.pullRequest() };
  });
  private readonly situation = computed(() =>
    situationOf(this.entry(), this.history.moves(), this.branch()),
  );
  readonly since = computed(() => sinceWhen(this.entry(), this.history.moves()));
  readonly failedChecks = computed(() => failedChecksOf(this.situation(), this.history.moves()));
  private readonly tested = computed(() => isTested(this.entry(), this.cases()));
  /** The cases are for a user who tests, or to look back at once the task is done. */
  readonly casesShown = computed(
    () => this.entry().stage.final || (isForUser(this.entry()) && !this.entry().look.working),
  );

  /** The conversation beside the details says it all, and has a field of its own. */
  readonly inChat = this.views.agentChatShown;
  /** Whether the agent asks with a message: no permission, which a message cannot answer. */
  private readonly asksInWords = computed(
    () =>
      this.words.readable() === undefined ||
      (this.words.readable() === true && !this.words.toolUnderWay() && this.words.text() !== ''),
  );
  private readonly asksInCard = computed(
    () =>
      this.questions.of(this.entry().task.id).length > 0 ||
      this.exits.exits().some(({ taskId }) => taskId === this.entry().task.id),
  );
  /** Whether the agent waits on something only its terminal shows. */
  private readonly asksInTerminal = computed(
    () => waitsForAnswer(this.entry()) && !this.asksInCard() && !this.asksInWords(),
  );
  /** What the agent told of its work, or else the last thing it said. */
  readonly said = computed(() => {
    const entry = this.entry();
    const lines = this.tested() || entry.stage.final ? SUMMARY_LINES : MESSAGE_LINES;
    const report = reportFor(entry, this.history.moves());
    if (report) {
      const heading = { text: 'Report of {stage}', values: { stage: report.fromStage } };
      return { text: report.report, lines, heading, reported: true };
    }
    const silent = this.inChat() || this.tested() || this.asksInCard() || this.asksInTerminal();
    const text = silent || speaksForItself(entry, this.situation()) ? '' : this.words.text();
    const agent = this.agents.displayName(entry.task.providerIdentifier);
    const heading = { text: 'Last message of {agent}', values: { agent } };
    return text ? { text, lines, heading, reported: false } : undefined;
  });
  /** What the agent said is being read: nothing stands in for it meanwhile. */
  private readonly pending = computed(
    () => this.words.readable() === undefined && !speaksForItself(this.entry(), this.situation()),
  );
  readonly reason = computed(() => sentenceOf(this.entry(), this.situation()));
  /** Why the task is where it is, unless what its agent said or the next step tells it. */
  readonly sentence = computed(() => {
    if (this.situation() === 'empty') {
      return this.next() ? undefined : this.reason();
    }
    const told = this.next() || this.said() || this.pending();
    return told && this.situation() !== 'stopped' ? undefined : this.reason();
  });

  private readonly answers = computed(
    () =>
      !this.inChat() &&
      !this.asksInCard() &&
      !this.asksInTerminal() &&
      takesAnswer(this.entry(), this.situation(), this.tested()),
  );
  readonly fieldShown = computed(() => this.answers() && this.words.answerable());
  readonly unanswerable = computed(() => this.answers() && !this.words.answerable());
  readonly placeholder = computed(() =>
    waitsForAnswer(this.entry()) || asksSomething(this.words.text())
      ? 'Answer the agent…'
      : 'Write to the agent…',
  );

  private readonly onward = computed(() =>
    approvedStages(this.store.workflow(), this.entry().stage.id),
  );
  readonly next = computed(() => {
    const situation = this.situation();
    if (situation === 'stalled' && this.pending()) {
      return undefined;
    }
    return nextStepOf(this.entry(), {
      ...this.branch(),
      situation,
      // The chat has its own way there.
      inTerminal: this.asksInTerminal() && !this.inChat(),
      words: this.words.text(),
      returnsTo: this.returns.stageOf(this.entry().task.id),
      onward: this.onward(),
    });
  });
  /** The stage the next step leads to. */
  private readonly nextStage = computed(() => {
    const action = this.next()?.action;
    return action === 'sendBack'
      ? this.returns.stageOf(this.entry().task.id)
      : action === 'move'
        ? this.onward()[0]?.stage
        : undefined;
  });
  readonly stepContext = computed((): StepContext => {
    const repository = this.reviews.reviewOf(this.entry().task.id)?.repository;
    return {
      reason: this.reason(),
      stage: this.nextStage(),
      pullRequest: this.pullRequest(),
      forge: forgeLook(repository?.provider ?? '')?.name ?? repository?.host ?? '',
    };
  });
}
