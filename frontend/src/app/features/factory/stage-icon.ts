import { isIconName, type IconName } from '@shared/icon/icon';

/** The icon saved for a stage or a workflow, or a plain one when unknown. */
export function stageIcon(name: string): IconName {
  return isIconName(name) ? name : 'stage';
}
