import { Service as AgentsService } from '@backend/features/agents';
import { Owner, type Stage, type Workflow } from '@backend/features/workflows';

/** The stages whose agent runs in a mode its catalog calls dangerous. */
export async function unguardedStages(workflow: Workflow): Promise<Stage[]> {
  const chosen = (workflow.stages ?? []).filter(
    (stage) => stage.owner === Owner.OwnerAgent && !stage.final && stage.agent.mode,
  );
  if (chosen.length === 0) {
    return [];
  }
  const catalogs = (await AgentsService.Catalogs()) ?? {};
  return chosen.filter(({ agent }) => {
    const modes = catalogs[agent.providerIdentifier]?.modes ?? [];
    const known = modes.find((mode) => mode.identifier === agent.mode);
    // A mode unknown here may be dangerous too.
    return !known || known.dangerous;
  });
}
