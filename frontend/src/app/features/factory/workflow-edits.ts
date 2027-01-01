import { Entry, Owner, type Link, type Stage, type Workflow } from '@backend/features/workflows';
import { isVertical, STAGE_HEIGHT, STAGE_WIDTH, type Point } from './graph-geometry';
import { entryStage } from './factory-task';
import { inputOf } from './workflow-input';
import { withRenamedMentions } from './stage-mentions';
import { AGENT_OF_THE_TASK, COLUMN_STEP, ROW_STEP } from './workflow-templates';

/** What the user can change of a stage. */
export type StageChanges = Partial<
  Pick<
    Stage,
    | 'name'
    | 'icon'
    | 'owner'
    | 'entry'
    | 'final'
    | 'instruction'
    | 'agent'
    | 'checks'
    | 'latestBase'
    | 'freshSession'
    | 'maximumRounds'
    | 'testCases'
  >
>;

/** Adds a stage under another one, which leads to it unless the work ends there. */
export function withStage(
  workflow: Workflow,
  added: { id: string; name: string },
  after: Stage | undefined,
): Workflow {
  const stage = newStage(added, freePlace(workflow.stages ?? [], after));
  const links = workflow.links ?? [];
  return {
    ...workflow,
    stages: [...(workflow.stages ?? []), stage],
    links:
      after && !after.final
        ? [...links, { fromStageId: after.id, toStageId: stage.id, condition: '' }]
        : links,
  };
}

/**
 * Adds a stage in the middle of a link, which then goes through it with its
 * condition. The stages after it move away when there is no room between them.
 */
export function withStageOnLink(
  workflow: Workflow,
  added: { id: string; name: string },
  link: Pick<Link, 'fromStageId' | 'toStageId'>,
): Workflow {
  const stages = workflow.stages ?? [];
  const from = stages.find((stage) => stage.id === link.fromStageId);
  const to = stages.find((stage) => stage.id === link.toStageId);
  if (!from || !to) {
    return workflow;
  }
  const { missing, axis, further, middle } = roomBetween(from, to);
  const spaced = movedAway(stages, axis, further, missing);
  return {
    ...workflow,
    stages: [...spaced, newStage(added, firstFree(spaced, middle))],
    links: (workflow.links ?? []).flatMap((existing) =>
      joinsSame(existing, link)
        ? [
            { ...existing, toStageId: added.id },
            { fromStageId: added.id, toStageId: existing.toStageId, condition: '' },
          ]
        : [existing],
    ),
  };
}

/**
 * Adds a stage between the input and the stage new tasks enter by, in its
 * place: they enter by the new one, which leads to it.
 */
export function withEntryStage(workflow: Workflow, added: { id: string; name: string }): Workflow {
  const entry = entryStage(workflow);
  if (!entry) {
    return workflow;
  }
  const input = inputOf(workflow);
  const { missing, axis, further, middle } = roomBetween(input, entry);
  const spaced = movedAway(workflow.stages ?? [], axis, further, missing);
  const stage = newStage(added, firstFree(spaced, middle));
  const link = { fromStageId: stage.id, toStageId: entry.id, condition: '' };
  const edited = {
    ...workflow,
    // An input beyond the stage moves away in its place.
    input: input[axis] >= further ? { ...input, [axis]: input[axis] + missing } : workflow.input,
    stages: [...spaced, stage],
    links: [...(workflow.links ?? []), link],
  };
  return withStageChanges(edited, stage.id, { entry: Entry.EntryCreated });
}

/** Where a stage goes between two places, and how far to move what is beyond to fit it. */
function roomBetween(from: Point, to: Point) {
  const vertical = isVertical(
    { ...from, id: '', height: STAGE_HEIGHT },
    { ...to, id: '', height: STAGE_HEIGHT },
  );
  const axis = vertical ? 'y' : 'x';
  const step = vertical ? ROW_STEP : COLUMN_STEP;
  const missing = Math.max(0, 2 * step - Math.abs(from[axis] - to[axis]));
  const middle = { x: Math.round((from.x + to.x) / 2), y: Math.round((from.y + to.y) / 2) };
  middle[axis] += Math.round(missing / 2);
  return { axis, missing, middle, further: Math.max(from[axis], to[axis]) } as const;
}

/** Moves the stages from a place on, down or to the right. */
function movedAway(
  stages: readonly Stage[],
  axis: 'x' | 'y',
  from: number,
  distance: number,
): Stage[] {
  return stages.map((stage) =>
    stage[axis] >= from ? { ...stage, [axis]: stage[axis] + distance } : stage,
  );
}

function newStage(added: { id: string; name: string }, place: Point): Stage {
  return {
    ...added,
    icon: 'stage',
    owner: Owner.OwnerAgent,
    entry: Entry.EntryManual,
    final: false,
    instruction: '',
    agent: AGENT_OF_THE_TASK,
    ...place,
  };
}

/** Changes a stage. Tasks enter one way by one stage: it takes that way from the others. */
export function withStageChanges(
  workflow: Workflow,
  stageId: string,
  changes: StageChanges,
): Workflow {
  const taken = changes.entry === Entry.EntryManual ? undefined : changes.entry;
  const mentioning = changes.name ? withRenamedMentions(workflow, stageId, changes.name) : workflow;
  return {
    ...workflow,
    stages: (mentioning.stages ?? []).map((stage) => {
      if (stage.id === stageId) {
        return { ...stage, ...changes };
      }
      return taken && stage.entry === taken ? { ...stage, entry: Entry.EntryManual } : stage;
    }),
  };
}

/** Removes a stage and its links, unless it is the last one. */
export function withoutStage(workflow: Workflow, stageId: string): Workflow {
  const stages = (workflow.stages ?? []).filter((stage) => stage.id !== stageId);
  if (stages.length === 0) {
    return workflow;
  }
  const links = (workflow.links ?? []).filter(
    (link) => link.fromStageId !== stageId && link.toStageId !== stageId,
  );
  return { ...workflow, stages, links };
}

/** Sets a link between two stages, with its condition, in place of the one they had. */
export function withLink(workflow: Workflow, link: Link): Workflow {
  const links = workflow.links ?? [];
  return links.some((existing) => joinsSame(existing, link))
    ? {
        ...workflow,
        links: links.map((existing) => (joinsSame(existing, link) ? link : existing)),
      }
    : { ...workflow, links: [...links, link] };
}

/** Links two stages, unless they already are: their link keeps its condition. */
export function withNewLink(workflow: Workflow, fromStageId: string, toStageId: string): Workflow {
  const link = { fromStageId, toStageId, condition: '' };
  return (workflow.links ?? []).some((existing) => joinsSame(existing, link))
    ? workflow
    : withLink(workflow, link);
}

export function withoutLink(
  workflow: Workflow,
  link: Pick<Link, 'fromStageId' | 'toStageId'>,
): Workflow {
  return {
    ...workflow,
    links: (workflow.links ?? []).filter((existing) => !joinsSame(existing, link)),
  };
}

function joinsSame(
  link: Pick<Link, 'fromStageId' | 'toStageId'>,
  other: Pick<Link, 'fromStageId' | 'toStageId'>,
): boolean {
  return link.fromStageId === other.fromStageId && link.toStageId === other.toStageId;
}

/** The place under a stage, or the first free one to its right. */
function freePlace(stages: readonly Stage[], after: Stage | undefined): Point {
  return firstFree(stages, { x: after?.x ?? 0, y: (after?.y ?? 0) + ROW_STEP });
}

/** A place, or the first one to its right that no stage takes. */
function firstFree(stages: readonly Stage[], wanted: Point): Point {
  const place = { ...wanted };
  while (
    stages.some(
      (stage) =>
        Math.abs(stage.x - place.x) < STAGE_WIDTH && Math.abs(stage.y - place.y) < ROW_STEP / 2,
    )
  ) {
    place.x += COLUMN_STEP;
  }
  return place;
}
