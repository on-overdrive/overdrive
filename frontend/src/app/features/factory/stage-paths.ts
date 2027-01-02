import { Owner, type Stage, type Workflow } from '@backend/features/workflows';
import { entryStage } from './factory-task';

/** A stage that may follow another, and the condition to go there. */
export interface NextStage {
  stage: Stage;
  condition: string;
}

/** The stages the links of a workflow lead to from one of its stages. */
export function nextStages(workflow: Workflow | undefined, stageId: string): NextStage[] {
  return (workflow?.links ?? [])
    .filter((link) => link.fromStageId === stageId)
    .flatMap((link) => {
      const stage = workflow?.stages?.find((candidate) => candidate.id === link.toStageId);
      return stage ? [{ stage, condition: link.condition }] : [];
    });
}

/**
 * The stages a new task can go through without this one: a stage that only
 * this one leads to comes after, even with a link that returns. For a stage
 * new tasks never reach, those that lead to it.
 */
function stagesBefore(workflow: Workflow, stageId: string): Set<string> {
  const entry = entryStage(workflow)?.id ?? '';
  if (reached(workflow, entry).has(stageId)) {
    return reached(workflow, entry, stageId);
  }
  const ids = (workflow.stages ?? []).map(({ id }) => id);
  return new Set(ids.filter((id) => id !== stageId && reached(workflow, id).has(stageId)));
}

/** The stages the links lead to from one, itself included, without going through one to avoid. */
function reached(workflow: Workflow, fromId: string, avoidedId = ''): Set<string> {
  const found = new Set<string>();
  const waiting = [fromId];
  for (let id = waiting.shift(); id !== undefined; id = waiting.shift()) {
    if (id !== avoidedId && !found.has(id)) {
      found.add(id);
      waiting.push(...nextStages(workflow, id).map(({ stage }) => stage.id));
    }
  }
  return found;
}

/**
 * The stages an approval may lead to: those that come after, and among them
 * the ones without a condition when there are some.
 */
export function approvedStages(workflow: Workflow | undefined, stageId: string): NextStage[] {
  if (!workflow) {
    return [];
  }
  const next = nextStages(workflow, stageId);
  const earlier = stagesBefore(workflow, stageId);
  const onward = next.filter(({ stage }) => !earlier.has(stage.id));
  const candidates = onward.length > 0 ? onward : next;
  const unconditional = candidates.filter((candidate) => !candidate.condition);
  return unconditional.length > 0 ? unconditional : candidates;
}

/** The way back of a task whose user asks for changes. */
export interface ChangesReturn {
  /** The stage where its agent makes them. */
  stage: Stage;
  /** The stage it goes to once they are made. */
  next: Stage;
}

/**
 * Finds the earlier stage of an agent that a task goes back to for changes;
 * from the end, as from the stage before. The backend finds the same one.
 */
export function changesReturn(
  workflow: Workflow | undefined,
  stageId: string,
): ChangesReturn | undefined {
  const stage = workflow?.stages?.find(({ id }) => id === stageId);
  if (!workflow || !stage) {
    return undefined;
  }
  if (!stage.final) {
    return returnFrom(workflow, stage);
  }
  for (const candidate of leadingTo(workflow, stageId)) {
    const back =
      candidate.owner === Owner.OwnerAgent
        ? { stage: candidate, next: stage }
        : returnFrom(workflow, candidate);
    if (back) {
      return back;
    }
  }
  return undefined;
}

/**
 * Prefers the earlier stage a link leads back to. Without one, takes the
 * closest stage of an agent before, or the one that stage itself sends the
 * work back to, as an agent that reviews does.
 */
function returnFrom(workflow: Workflow, stage: Stage): ChangesReturn | undefined {
  const closest = linkedBack(workflow, stage) ?? closestBefore(workflow, stage);
  if (!closest) {
    return undefined;
  }
  const target = linkedBack(workflow, stage) ?? linkedBack(workflow, closest) ?? closest;
  return { stage: target, next: stepTowards(workflow, target, stage) };
}

/** The earlier stage of an agent that a link of a stage leads to. */
function linkedBack(workflow: Workflow, stage: Stage): Stage | undefined {
  const earlier = stagesBefore(workflow, stage.id);
  return nextStages(workflow, stage.id).find(
    ({ stage: target }) => earlier.has(target.id) && worksThere(target),
  )?.stage;
}

function closestBefore(workflow: Workflow, stage: Stage): Stage | undefined {
  const earlier = stagesBefore(workflow, stage.id);
  const seen = new Set([stage.id]);
  const waiting = [stage.id];
  for (let id = waiting.shift(); id !== undefined; id = waiting.shift()) {
    for (const before of leadingTo(workflow, id)) {
      if (!earlier.has(before.id) || seen.has(before.id)) {
        continue;
      }
      if (worksThere(before)) {
        return before;
      }
      seen.add(before.id);
      waiting.push(before.id);
    }
  }
  return undefined;
}

/** The stage that follows one on the shortest way to another. */
function stepTowards(workflow: Workflow, from: Stage, to: Stage): Stage {
  const seen = new Set([from.id]);
  const ways = nextStages(workflow, from.id).map(({ stage }) => ({ first: stage, last: stage }));
  for (let way = ways.shift(); way; way = ways.shift()) {
    if (way.last.id === to.id) {
      return way.first;
    }
    if (!seen.has(way.last.id)) {
      seen.add(way.last.id);
      const { first, last } = way;
      ways.push(...nextStages(workflow, last.id).map(({ stage }) => ({ first, last: stage })));
    }
  }
  return to;
}

/** The stages a link goes from to another, in the order of the links. */
function leadingTo(workflow: Workflow, stageId: string): Stage[] {
  return (workflow.links ?? [])
    .filter((link) => link.toStageId === stageId)
    .flatMap((link) => workflow.stages?.find(({ id }) => id === link.fromStageId) ?? [])
    .filter((stage) => !stage.final);
}

function worksThere(stage: Stage): boolean {
  return stage.owner === Owner.OwnerAgent && !stage.final;
}

/** Whether a task that goes from a stage to another returns to an earlier one. */
export function goesBack(
  workflow: Workflow | undefined,
  fromStageId: string,
  toStageId: string,
): boolean {
  return !!workflow && stagesBefore(workflow, fromStageId).has(toStageId);
}
