import { Component, DestroyRef, effect, inject, input, signal } from '@angular/core';
import type { BotActivityEvent } from '@backend/domain';
import { Service as BotsService, type Activity } from '@backend/features/bots';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { Icon, type IconName } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';

/** How an action reads in the activity, with its icon. */
interface ActivityLook {
  icon: IconName;
  label: string;
}

/** The actions a bot takes most, in words; the others show their command. */
const LOOKS: Record<string, ActivityLook> = {
  'schedule create': { icon: 'clock', label: 'Planned a scheduled task' },
  'schedule update': { icon: 'clock', label: 'Changed a scheduled task' },
  'schedule enable': { icon: 'clock', label: 'Turned a scheduled task on' },
  'schedule disable': { icon: 'clock', label: 'Turned a scheduled task off' },
  'schedule run': { icon: 'play', label: 'Ran a scheduled task now' },
  'schedule delete': { icon: 'trash', label: 'Deleted a scheduled task' },
  'task create': { icon: 'branch', label: 'Started a task' },
  'task start': { icon: 'play', label: 'Started the agent of a task' },
  'task resume': { icon: 'resume', label: 'Resumed a task' },
  'task stop': { icon: 'stop', label: 'Stopped a task' },
  'task rename': { icon: 'edit', label: 'Renamed a task' },
  'task delete': { icon: 'trash', label: 'Deleted a task' },
  'worktree create': { icon: 'folderPlus', label: 'Created a worktree' },
  'project add': { icon: 'folderPlus', label: 'Added a project' },
  'ssh run': { icon: 'terminal', label: 'Ran a command on a server' },
  'ssh upload': { icon: 'push', label: 'Sent files to a server' },
  'ssh download': { icon: 'pull', label: 'Fetched files from a server' },
  'ssh forward': { icon: 'ports', label: 'Opened a tunnel to a server' },
  'ssh close-tunnel': { icon: 'ports', label: 'Closed a tunnel' },
  'bot send': { icon: 'comment', label: 'Wrote to a bot' },
  'message received': { icon: 'comment', label: 'Received a message' },
  'woken by a schedule': { icon: 'clock', label: 'Woken by a scheduled task' },
  'bot react': { icon: 'bell', label: 'Changed what it reacts to' },
  'reacted to overdrive-started': { icon: 'play', label: 'Reacted to Overdrive opening' },
  'reacted to computer-woke': { icon: 'sun', label: 'Reacted to the computer waking' },
  'conversation deleted': { icon: 'trash', label: 'A conversation was deleted' },
};

/**
 * What a bot did and what happened to it, newest first, kept in its folder:
 * every command of Overdrive it ran, the messages it got, what woke it.
 */
@Component({
  selector: 'app-bot-activity',
  imports: [Icon, TranslatePipe],
  template: `
    <h2>{{ 'Activity' | t }}</h2>
    <ol>
      @for (activity of activities(); track $index) {
        <li [class.failed]="activity.failed" [title]="activity.error || activity.detail">
          <span class="icon"><app-icon [name]="lookOf(activity).icon" [size]="13" /></span>
          <span class="text">
            <span class="label">{{ lookOf(activity).label | t: { action: activity.action } }}</span>
            @if (activity.detail) {
              <span class="detail" [class.monospace]="activity.kind === 'command'">{{
                activity.detail
              }}</span>
            }
            @if (activity.failed) {
              <span class="error">{{ activity.error || ('It failed' | t) }}</span>
            }
          </span>
          <span class="when">{{ when(activity) }}</span>
        </li>
      } @empty {
        <li class="empty">{{ 'What the bot does in Overdrive shows here.' | t }}</li>
      }
    </ol>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
    }
    h2 {
      margin: 0;
      padding: var(--space-5) var(--space-6) var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.04em;
      text-transform: uppercase;
    }
    ol {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      margin: 0;
      padding: 0 var(--space-4) var(--space-5);
      overflow-y: auto;
      list-style: none;
    }
    li {
      display: grid;
      grid-template-columns: 24px minmax(0, 1fr) auto;
      gap: var(--space-3);
      align-items: start;
      padding: var(--space-3);
      border-radius: var(--radius-md);
    }
    li:hover {
      background: var(--color-hover);
    }
    .icon {
      display: grid;
      place-items: center;
      width: 24px;
      height: 24px;
      border-radius: 50%;
      background: var(--color-background);
      color: var(--color-text-muted);
    }
    .failed .icon {
      color: var(--color-danger);
    }
    .text {
      display: flex;
      flex-direction: column;
      gap: 2px;
      min-width: 0;
    }
    .label {
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .detail,
    .error {
      display: -webkit-box;
      overflow: hidden;
      font-size: var(--text-xs);
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      overflow-wrap: anywhere;
    }
    .detail {
      color: var(--color-text-subtle);
    }
    .error {
      color: var(--color-danger);
    }
    .when {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      white-space: nowrap;
    }
    .empty {
      display: block;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class BotActivity {
  readonly botId = input.required<string>();
  private readonly i18n = inject(I18nStore);
  protected readonly activities = signal<Activity[]>([]);

  constructor() {
    effect(() => {
      void this.load(this.botId());
    });
    const stopListening = onRuntimeEvent<BotActivityEvent>('bots:activity', (event) => {
      if (event.botId === this.botId()) {
        void this.load(event.botId);
      }
    });
    inject(DestroyRef).onDestroy(stopListening);
  }

  protected lookOf(activity: Activity): ActivityLook {
    return LOOKS[activity.action] ?? { icon: 'command', label: 'Ran {action}' };
  }

  protected when(activity: Activity): string {
    return timeSince(activity.at, this.i18n.language());
  }

  private async load(botId: string): Promise<void> {
    try {
      const activities = (await BotsService.Activity(botId)) ?? [];
      if (botId === this.botId()) {
        this.activities.set(activities);
      }
    } catch {
      // The activity shows again at the next change.
    }
  }
}
