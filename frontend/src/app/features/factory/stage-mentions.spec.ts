import { describe, expect, it } from 'vitest';
import type { Stage, Workflow } from '@backend/features/workflows';
import {
  matchingStages,
  mentionedStages,
  stageTrigger,
  withRenamedMentions,
  withStageNames,
} from './stage-mentions';

const stage = (name: string, instruction = '') => ({ id: name, name, instruction }) as Stage;
const names = (stages: Stage[]) => stages.map(({ name }) => name);
const stages = [stage('Review'), stage('Review code'), stage('Agent review')];

describe('the mentions of stages', () => {
  it('starts at an @ that starts a word, and goes on over spaces', () => {
    expect(stageTrigger('Send to @agent re', 17)).toEqual({ query: 'agent re', start: 8 });
    expect(stageTrigger('Send to @agent', 5)).toBeUndefined();
    expect(stageTrigger('me@agent', 8)).toBeUndefined();
    expect(stageTrigger('@agent\nthen', 11)).toBeUndefined();
  });

  it('offers the stages that start with the query first', () => {
    expect(names(matchingStages([stages[2], stages[0]], 'rev'))).toEqual([
      'Review',
      'Agent review',
    ]);
    expect(matchingStages(stages, 'review then')).toEqual([]);
  });

  it('finds the longest name, whatever its case', () => {
    expect(names(mentionedStages('@review code or @Reviewers', stages))).toEqual(['Review code']);
    expect(withStageNames('@Review @review code.', stages)).toBe('“Review” “Review code”.');
  });

  it('follows a stage that changes its name', () => {
    const workflow = {
      stages: [stage('Review'), stage('Build', 'Then @Review, not @Build')],
    } as Workflow;
    expect(withRenamedMentions(workflow, 'Review', 'Look $&').stages![1].instruction).toBe(
      'Then @Look $&, not @Build',
    );
  });
});
