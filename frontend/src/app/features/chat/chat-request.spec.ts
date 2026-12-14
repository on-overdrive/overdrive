import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import type { Answer, Question } from '@backend/features/conversations';
import { ChatRequest } from './chat-request';

function question(optionCount: number, multiSelect: boolean): Question {
  const options = Array.from({ length: optionCount }, (_, index) => ({
    label: `Option ${index + 1}`,
    description: '',
  }));
  return { question: 'Which one?', header: 'Pick', options, multiSelect };
}

function show(questions: Question[]): { page: HTMLElement; answers: Answer[]; refresh(): void } {
  const fixture = TestBed.createComponent(ChatRequest);
  fixture.componentRef.setInput('request', {
    id: 'request',
    taskId: 'task',
    terminalId: 'terminal',
    kind: 'question',
    questions,
    tool: null,
    plan: '',
    canAlwaysAllow: false,
    askedAt: '',
  });
  const answers: Answer[] = [];
  fixture.componentInstance.answered.subscribe((answer) => answers.push(answer));
  fixture.detectChanges();
  const page = fixture.nativeElement as HTMLElement;
  return { page, answers, refresh: () => fixture.detectChanges() };
}

describe('ChatRequest questions', () => {
  it.each([1, 2, 3, 4])('shows a question with %i options', (optionCount) => {
    const { page } = show([question(optionCount, false)]);
    expect(page.querySelectorAll('.option').length).toBe(optionCount);
  });

  it('answers a single choice question at the click', () => {
    const { page, answers } = show([question(3, false)]);
    (page.querySelectorAll('.option')[1] as HTMLButtonElement).click();
    expect(answers).toEqual([
      { answers: { 'Which one?': 'Option 2' }, allow: false, always: false, message: '' },
    ]);
  });

  it('joins the choices of a multiSelect question', () => {
    const { page, answers, refresh } = show([question(3, true)]);
    const options = page.querySelectorAll<HTMLButtonElement>('.option');
    options[0].click();
    options[2].click();
    refresh();
    (page.querySelector('.button.primary') as HTMLButtonElement).click();
    expect(answers[0].answers).toEqual({ 'Which one?': 'Option 1, Option 3' });
  });

  it('sends the free text of Other', () => {
    const { page, answers, refresh } = show([question(2, false)]);
    const other = page.querySelector('textarea') as HTMLTextAreaElement;
    other.value = 'Something else';
    other.dispatchEvent(new Event('input'));
    refresh();
    (page.querySelector('.button.primary') as HTMLButtonElement).click();
    expect(answers[0].answers).toEqual({ 'Which one?': 'Something else' });
  });
});
