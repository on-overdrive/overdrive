import { Component, computed, input, output, signal } from '@angular/core';
import type { Answer, Question, Request as AgentRequest } from '@backend/features/conversations';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { MarkdownText } from './markdown-text';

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
  template: `
    <div class="card">
      @switch (request().kind) {
        @case ('question') {
          @for (
            question of request().questions ?? [];
            track question.question;
            let index = $index
          ) {
            <fieldset class="question">
              <legend>
                @if (question.header) {
                  <span class="header">{{ question.header }}</span>
                }
                {{ question.question }}
              </legend>
              @if (question.multiSelect) {
                <p class="hint">{{ 'Choose any that apply' | t }}</p>
              }
              <div class="options">
                @for (option of question.options ?? []; track option.label) {
                  <button
                    type="button"
                    class="option"
                    [class.chosen]="isChosen(index, option.label)"
                    [attr.aria-pressed]="isChosen(index, option.label)"
                    (click)="choose(index, question, option.label)"
                  >
                    <span class="mark" [class.square]="question.multiSelect">
                      @if (isChosen(index, option.label)) {
                        <app-icon name="check" [size]="11" />
                      }
                    </span>
                    <span class="option-text">
                      <span class="label">{{ option.label }}</span>
                      @if (option.description) {
                        <span class="description">{{ option.description }}</span>
                      }
                    </span>
                  </button>
                }
              </div>
              <textarea
                rows="1"
                class="other"
                [class.filled]="!!choices()[index]?.other"
                [placeholder]="'Or write your own answer' | t"
                [value]="choices()[index]?.other ?? ''"
                (input)="writeOther(index, $any($event.target).value)"
                (keydown.enter)="submitOnEnter($event)"
              ></textarea>
            </fieldset>
          }
          <div class="actions">
            <button type="button" class="link" (click)="released.emit()">
              {{ 'Answer in the terminal' | t }}
            </button>
            <button
              type="button"
              class="button small primary"
              [disabled]="!complete()"
              (click)="submitQuestions()"
            >
              {{ 'Answer' | t }}
            </button>
          </div>
        }
        @case ('plan') {
          <p class="title">
            <app-icon name="question" [size]="14" />{{ 'The agent proposes a plan' | t }}
          </p>
          <app-markdown-text class="plan" [text]="request().plan || '—'" />
          <fieldset class="question">
            <legend>{{ 'Would you like to proceed?' | t }}</legend>
            <div class="options">
              @for (choice of planChoices; track choice.mode; let index = $index) {
                <button type="button" class="option" (click)="approvePlan(choice.mode)">
                  <span class="mark number">{{ index + 1 }}</span>
                  <span class="option-text">
                    <span class="label">{{ choice.label | t }}</span>
                    <span class="description">{{ choice.description | t }}</span>
                  </span>
                </button>
              }
            </div>
            <textarea
              rows="1"
              class="other"
              [class.filled]="!!message()"
              [placeholder]="'Tell the agent what to change' | t"
              [value]="message()"
              (input)="message.set($any($event.target).value)"
              (keydown.enter)="keepPlanningOnEnter($event)"
            ></textarea>
          </fieldset>
          <div class="actions">
            <button type="button" class="link" (click)="released.emit()">
              {{ 'Answer in the terminal' | t }}
            </button>
            <button
              type="button"
              class="button small"
              [class.primary]="!!message().trim()"
              (click)="keepPlanning()"
            >
              {{ 'Keep planning' | t }}
            </button>
          </div>
        }
        @default {
          @if (request().tool; as tool) {
            <p class="title">
              <app-icon name="question" [size]="14" />
              {{ 'Allow {tool}?' | t: { tool: tool.name } }}
            </p>
            @if (tool.summary) {
              <code class="summary">{{ tool.summary }}</code>
            }
            @if (tool.diff || tool.input) {
              <pre class="details">{{ tool.diff || tool.input }}</pre>
            }
          }
          <div class="actions">
            <button type="button" class="link" (click)="released.emit()">
              {{ 'Answer in the terminal' | t }}
            </button>
            <button
              type="button"
              class="button small"
              (click)="
                answered.emit({ answers: {}, allow: false, always: false, message: '', mode: '' })
              "
            >
              {{ 'Deny' | t }}
            </button>
            @if (request().canAlwaysAllow) {
              <button
                type="button"
                class="button small"
                (click)="
                  answered.emit({ answers: {}, allow: true, always: true, message: '', mode: '' })
                "
              >
                {{ "Allow and don't ask again" | t }}
              </button>
            }
            <button
              type="button"
              class="button small primary"
              (click)="
                answered.emit({ answers: {}, allow: true, always: false, message: '', mode: '' })
              "
            >
              {{ 'Allow' | t }}
            </button>
          </div>
        }
      }
    </div>
  `,
  styles: `
    .card {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
      padding: var(--space-6);
      border: 1px solid color-mix(in srgb, var(--color-status-waiting) 55%, var(--color-border));
      border-radius: 14px;
      background: var(--color-surface);
    }
    .question {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      margin: 0;
      padding: 0;
      border: none;
    }
    legend {
      margin-bottom: var(--space-3);
      padding: 0;
      color: var(--color-text-strong);
      font-size: var(--text-md);
      font-weight: 500;
    }
    .header {
      margin-right: var(--space-3);
      padding: 1px var(--space-3);
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .hint {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .options {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
    }
    .option {
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: none;
      color: inherit;
      text-align: left;
      cursor: pointer;
    }
    .option:hover {
      background: var(--color-hover);
    }
    .option.chosen {
      border-color: var(--color-accent);
      background: var(--color-accent-soft);
    }
    .mark {
      display: inline-flex;
      flex: none;
      align-items: center;
      justify-content: center;
      width: 16px;
      height: 16px;
      margin-top: 2px;
      border: 1.5px solid var(--color-border-strong);
      border-radius: 50%;
      color: var(--color-on-accent);
    }
    .mark.number {
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .mark.square {
      border-radius: 4px;
    }
    .chosen .mark {
      border-color: var(--color-accent);
      background: var(--color-accent);
    }
    .option-text {
      display: flex;
      flex-direction: column;
      gap: 2px;
    }
    .label {
      color: var(--color-text-strong);
    }
    .description {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .other {
      display: block;
      box-sizing: border-box;
      width: 100%;
      min-height: 38px;
      max-height: 160px;
      padding: var(--space-3) var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-strong);
      line-height: 1.5;
      resize: none;
      field-sizing: content;
      transition:
        border-color 120ms,
        background-color 120ms;
    }
    .other::placeholder {
      color: var(--color-text-subtle);
    }
    .other:hover {
      border-color: var(--color-border-strong);
    }
    .other:focus,
    .other:focus-visible {
      outline: none;
      border-color: var(--color-accent);
    }
    .other.filled {
      border-color: var(--color-accent);
      background: var(--color-accent-soft);
    }
    .title {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      margin: 0;
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .summary {
      padding: var(--space-3) var(--space-4);
      border-radius: var(--radius-md);
      background: var(--color-background);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      overflow-wrap: anywhere;
    }
    .details,
    .plan {
      display: block;
      max-height: 260px;
      margin: 0;
      padding: var(--space-4);
      overflow: auto;
      border-radius: var(--radius-md);
      background: var(--color-background);
      font-size: var(--text-sm);
    }
    .details {
      white-space: pre-wrap;
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: flex-end;
      gap: var(--space-3);
    }
    .link {
      margin-right: auto;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      text-decoration: underline;
      cursor: pointer;
    }
    .link:hover {
      color: var(--color-text-strong);
    }
  `,
})
export class ChatRequest {
  readonly request = input.required<AgentRequest>();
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
