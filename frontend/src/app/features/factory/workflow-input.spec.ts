import { describe, expect, it } from 'vitest';
import { InputSource, type Stage } from '@backend/features/workflows';
import { inputOf, withInput } from './workflow-input';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const workflow = (name: string) =>
  workflowFrom(
    WORKFLOW_TEMPLATES.find((template) => template.name === name)!,
    (text) => text,
  );

describe('inputOf', () => {
  it.each([
    ['over the first stage', 'Simple', { x: 30, y: -140 }],
    ['to its left when a stage is over it', 'Plan first', { x: 30, y: 220 }],
  ])('is manual, %s', (_place, name, place) => {
    expect(inputOf(workflow(name))).toEqual({ source: InputSource.InputManual, ...place });
  });

  it('goes over the whole graph when nothing is free near the stage', () => {
    const plan = workflow('Plan first');
    const extra = { ...plan.stages![0], id: 'extra', x: 30, y: 220 } as Stage;
    const crowded = { ...plan, stages: [...plan.stages!, extra] };
    expect(inputOf(crowded)).toMatchObject({ x: 340, y: -140 });
  });

  it('keeps its place when its source changes', () => {
    const changed = withInput(workflow('Simple'), { source: InputSource.InputJira });
    expect(inputOf(changed)).toEqual({ source: InputSource.InputJira, x: 30, y: -140 });
  });
});
