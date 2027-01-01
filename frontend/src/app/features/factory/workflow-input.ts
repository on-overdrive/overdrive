import { InputSource, type Input, type Workflow } from '@backend/features/workflows';
import type { IssueTracker } from '@core/integrations/issue-trackers-store';
import { entryStage } from './factory-task';
import { STAGE_HEIGHT, STAGE_WIDTH, type StageBox } from './graph-geometry';
import { COLUMN_STEP, ROW_STEP } from './workflow-templates';

/** Tells the input from the stages, in the drawing of the links. */
export const INPUT_ID = 'workflow-input';

/** The source of each tracker. */
export const TRACKER_SOURCES: Record<IssueTracker, InputSource> = {
  jira: InputSource.InputJira,
  linear: InputSource.InputLinear,
};

/** The tracker of a source, connected or not; undefined for tasks written by hand. */
export function trackerOfSource(source: InputSource): IssueTracker | undefined {
  return (['jira', 'linear'] as const).find((tracker) => TRACKER_SOURCES[tracker] === source);
}

/** Where the tasks of a workflow come from: by hand, near the first stage, until the user changes it. */
export function inputOf(workflow: Workflow): Input {
  return workflow.input ?? { source: InputSource.InputManual, ...freePlace(workflow) };
}

export function withInput(workflow: Workflow, changes: Partial<Input>): Workflow {
  return { ...workflow, input: { ...inputOf(workflow), ...changes } };
}

export function inputBox(input: Input): StageBox {
  return { id: INPUT_ID, x: input.x, y: input.y, height: STAGE_HEIGHT };
}

/** Over the stage new tasks enter by, else to its left, else over the whole graph. */
function freePlace(workflow: Workflow): { x: number; y: number } {
  const stages = workflow.stages ?? [];
  const { x, y } = entryStage(workflow) ?? { x: 0, y: 0 };
  const places = [
    { x, y: y - ROW_STEP },
    { x: x - COLUMN_STEP, y },
  ];
  const free = places.find((place) =>
    stages.every(
      (stage) =>
        Math.abs(stage.x - place.x) >= STAGE_WIDTH || Math.abs(stage.y - place.y) >= STAGE_HEIGHT,
    ),
  );
  return free ?? { x, y: Math.min(...stages.map((stage) => stage.y)) - ROW_STEP };
}
