import { Component, computed, input, output, signal } from '@angular/core';
import type { Answer, Question, Request as AgentRequest } from '@backend/features/conversations';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { MarkdownText } from '../markdown-text/markdown-text';

/** The answer of the user for each question, being chosen. */
interface Choice {
  labels: string[];
  /** Words of the user's own, which take the place of the options. */
  other: string;
}

/** How an approved plan goes on, as Claude Code offers it in the terminal. */
const PLAN_CHOICES = [
  {
    mode: 'auto',
    label: 'Yes, and use auto mode',
    description: 'A classifier approves the safe actions and asks for the rest',
  },
  {
    mode: 'acceptEdits',
    label: 'Yes, and accept edits',
    description: 'Edits files freely, asks before commands',
  },
  {
    mode: 'default',
    label: 'Yes, manually approve edits',
    description: 'Asks before editing files and running commands',
  },
];

/**
 * A question or a permission request of the agent, answered in the chat:
 * the agent waits until then. "Answer in the terminal" lets the agent ask
 * there instead.
 */
@Component({
  selector: 'app-chat-request',
  imports: [Icon, TranslatePipe, MarkdownText],
  templateUrl: './chat-request.html',
  styleUrl: './chat-request.css',
})
export class ChatRequest {
  readonly request = input.required<AgentRequest>();
  /** Whether the agent can ask in its terminal instead. */
  readonly hasTerminal = input(true);
  readonly answered = output<Answer>();
  readonly released = output();

  protected readonly planChoices = PLAN_CHOICES;
  protected readonly choices = signal<Choice[]>([]);
  protected readonly message = signal('');
  /** Whether every question has an answer. */
  protected readonly complete = computed(() =>
    (this.request().questions ?? []).every((_, index) => this.answerOf(index) !== ''),
  );

  /** Approves the plan, and goes on in the chosen permission mode. */
  protected approvePlan(mode: string): void {
    this.answered.emit({ answers: {}, allow: true, always: false, message: '', mode });
  }

  /** Declines the plan, telling the agent what to change, if anything. */
  protected keepPlanning(): void {
    this.answered.emit({
      answers: {},
      allow: false,
      always: false,
      message: this.message(),
      mode: '',
    });
  }

  /** Enter sends what to change; Shift+Enter starts a new line. */
  protected keepPlanningOnEnter(event: Event): void {
    const key = event as KeyboardEvent;
    if (key.shiftKey || key.isComposing || !this.message().trim()) {
      return;
    }
    event.preventDefault();
    this.keepPlanning();
  }

  protected isChosen(index: number, label: string): boolean {
    return this.choices()[index]?.labels.includes(label) ?? false;
  }

  protected choose(index: number, question: Question, label: string): void {
    this.update(index, (choice) => {
      if (!question.multiSelect) {
        return { labels: [label], other: '' };
      }
      const labels = choice.labels.includes(label)
        ? choice.labels.filter((chosen) => chosen !== label)
        : [...choice.labels, label];
      return { ...choice, labels };
    });
    // A single question with a single choice is answered at the click.
    const questions = this.request().questions ?? [];
    if (questions.length === 1 && !question.multiSelect) {
      this.submitQuestions();
    }
  }

  protected writeOther(index: number, other: string): void {
    const multiSelect = this.request().questions?.[index]?.multiSelect;
    this.update(index, (choice) => ({ labels: multiSelect ? choice.labels : [], other }));
  }

  /** Enter answers; Shift+Enter starts a new line. */
  protected submitOnEnter(event: Event): void {
    const key = event as KeyboardEvent;
    if (key.shiftKey || key.isComposing) {
      return;
    }
    event.preventDefault();
    this.submitQuestions();
  }

  protected submitQuestions(): void {
    if (!this.complete()) {
      return;
    }
    const answers: Record<string, string> = {};
    (this.request().questions ?? []).forEach((question, index) => {
      answers[question.question] = this.answerOf(index);
    });
    this.answered.emit({ answers, allow: false, always: false, message: '', mode: '' });
  }

  /** The answer to a question: the chosen labels, then the user's own words. */
  private answerOf(index: number): string {
    const choice = this.choices()[index];
    if (!choice) {
      return '';
    }
    return [...choice.labels, choice.other.trim()].filter(Boolean).join(', ');
  }

  private update(index: number, change: (choice: Choice) => Choice): void {
    const choices = [...this.choices()];
    choices[index] = change(choices[index] ?? { labels: [], other: '' });
    this.choices.set(choices);
  }
}
