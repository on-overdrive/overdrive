import { Permission } from '@backend/features/plugins';

/** Starts a permission reaching an origin, such as `network:https://api.github.com`. */
const NETWORK_PERMISSION_PREFIX = 'network:';

/** What a permission lets a plugin do, in words for the user. */
export interface PermissionDescription {
  title: string;
  description: string;
  /** Fills the placeholders of the title and the description. */
  parameters: Record<string, string>;
}

const DESCRIPTIONS: Record<Permission, Omit<PermissionDescription, 'parameters'>> = {
  [Permission.$zero]: { title: 'Unknown permission', description: '' },
  [Permission.PermissionThemes]: {
    title: 'Add themes',
    description: 'Adds color themes to choose in the appearance settings.',
  },
  [Permission.PermissionAgents]: {
    title: 'Add agents',
    description: 'Adds agents whose command line runs on this computer when a task starts.',
  },
  [Permission.PermissionContextProfiles]: {
    title: 'Add context profiles',
    description: 'Adds instructions and files given to the agents of the tasks using them.',
  },
  [Permission.PermissionStyles]: {
    title: 'Restyle the interface',
    description:
      'Adds stylesheets that can change any part of the window and load remote fonts or images.',
  },
  [Permission.PermissionStatusBar]: {
    title: 'Add status bar items',
    description: 'Adds buttons to the status bar.',
  },
  [Permission.PermissionCommands]: {
    title: 'Add and run commands',
    description: 'Adds commands to the palette and runs the commands of the application.',
  },
  [Permission.PermissionPanels]: {
    title: 'Show panels',
    description: 'Shows its own pages in the side panel, in a sandbox.',
  },
  [Permission.PermissionBackground]: {
    title: 'Run in the background',
    description: 'Runs its script in a sandbox while the application is open.',
  },
  [Permission.PermissionNotifications]: {
    title: 'Show notifications',
    description: 'Shows short messages at the bottom of the window.',
  },
  [Permission.PermissionProjectsRead]: {
    title: 'Read the projects',
    description: 'Reads the names and folders of your projects.',
  },
  [Permission.PermissionTasksRead]: {
    title: 'Read the tasks',
    description: 'Reads the tasks, their branches and the state of their agents.',
  },
  [Permission.PermissionTasksCreate]: {
    title: 'Create tasks',
    description: 'Creates tasks whose agent starts working on a prompt the plugin writes.',
  },
  [Permission.PermissionProcessRun]: {
    title: 'Run commands on this computer',
    description: 'Runs programs with your rights: it can read, change or delete your files.',
  },
};

/** Describes a permission, the network ones included. */
export function describePermission(permission: string): PermissionDescription {
  if (permission.startsWith(NETWORK_PERMISSION_PREFIX)) {
    return {
      title: 'Reach {origin}',
      description: 'Sends requests to {origin} and reads the answers, which can carry your data.',
      parameters: { origin: permission.slice(NETWORK_PERMISSION_PREFIX.length) },
    };
  }
  return {
    ...(DESCRIPTIONS[permission as Permission] ?? DESCRIPTIONS[Permission.$zero]),
    parameters: {},
  };
}
