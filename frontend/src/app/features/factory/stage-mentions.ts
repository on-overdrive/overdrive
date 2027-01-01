import type { Stage, Workflow } from '@backend/features/workflows';

/** A mention being typed: what follows the @, and where the @ is. */
export interface StageTrigger {
  query: string;
  start: number;
}

/** The mention the cursor is in. Names hold spaces: it goes on to the end of the line. */
export function stageTrigger(text: string, cursor: number): StageTrigger | undefined {
  const typed = /(?:^|[\s(])@([^@\n]*)$/.exec(text.slice(0, cursor));
  return typed ? { query: typed[1], start: cursor - typed[1].length - 1 } : undefined;
}

/** The stages whose name holds a query, those that start with it first. */
export function matchingStages(stages: readonly Stage[], query: string): Stage[] {
  const wanted = query.toLowerCase();
  const name = (stage: Stage) => stage.name.toLowerCase();
  const holding = stages.filter((stage) => name(stage).includes(wanted));
  return [
    ...holding.filter((stage) => name(stage).startsWith(wanted)),
    ...holding.filter((stage) => !name(stage).startsWith(wanted)),
  ];
}

/** The stages a text mentions, each once. */
export function mentionedStages(text: string, stages: readonly Stage[]): Stage[] {
  const mentioned = new Set<Stage>();
  replaceMentions(text, stages, (stage) => {
    mentioned.add(stage);
    return '';
  });
  return [...mentioned];
}

/** The text as an agent reads it, with the names of the stages in quotes. */
export function withStageNames(text: string, stages: readonly Stage[]): string {
  return replaceMentions(text, stages, (stage) => `“${stage.name.trim()}”`);
}

/** Keeps the mentions of a stage in every instruction when its name changes. */
export function withRenamedMentions(workflow: Workflow, stageId: string, name: string): Workflow {
  const stages = workflow.stages ?? [];
  return {
    ...workflow,
    stages: stages.map((stage) => ({
      ...stage,
      instruction: replaceMentions(stage.instruction, stages, (mentioned, written) =>
        mentioned.id === stageId ? `@${name}` : written,
      ),
    })),
  };
}

function replaceMentions(
  text: string,
  stages: readonly Stage[],
  replace: (stage: Stage, written: string) => string,
): string {
  // “@Review code” mentions the stage “Review code” before “Review”.
  const names = stages
    .map((stage) => stage.name.trim())
    .filter(Boolean)
    .sort((first, second) => second.length - first.length)
    .map((name) => name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
  if (names.length === 0) {
    return text;
  }
  const mention = new RegExp(`(^|[^\\p{L}\\p{N}])@(${names.join('|')})(?![\\p{L}\\p{N}])`, 'giu');
  return text.replace(mention, (whole, before: string, name: string) => {
    const stage = stages.find(
      (candidate) => candidate.name.trim().toLowerCase() === name.toLowerCase(),
    );
    return stage ? before + replace(stage, `@${name}`) : whole;
  });
}
