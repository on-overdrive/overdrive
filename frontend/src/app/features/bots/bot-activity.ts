import { Component, DestroyRef, effect, inject, input, signal } from '@angular/core';
import type { BotActivityEvent } from '@backend/domain';
import { Service as BotsService, type Activity, type Usage } from '@backend/features/bots';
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
    @if (usage(); as usage) {
      @if (usage.supported) {
        <div class="usage">
          <div class="figure">
            <span class="value">{{ compact(usage.week.total) }}</span>
            <span class="caption">{{ 'Tokens these 7 days' | t }}</span>
          </div>
          <div class="figure">
            <span class="value">{{ compact(usage.all.total) }}</span>
            <span class="caption">{{ 'Tokens in all' | t }}</span>
          </div>
          <div class="figure">
            <span class="value">{{ money(usage.all.cost) }}</span>
            <span class="caption">{{ 'At the API prices' | t }}</span>
          </div>
        </div>
      }
    }
    <ol>
      @for (activity of activities(); track $index) {
        <li [class.failed]="activity.failed" [title]="tooltip(activity)">
          <app-icon [name]="lookOf(activity).icon" [size]="13" />
          <span class="label">{{ lookOf(activity).label | t: { action: activity.action } }}</span>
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
    .usage {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: var(--space-3);
      margin-bottom: var(--space-5);
    }
    .figure {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
    }
    .value {
      color: var(--color-text-strong);
      font-size: var(--text-lg);
      font-weight: 600;
      font-variant-numeric: tabular-nums;
    }
    .caption {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    ol {
      max-height: 340px;
      margin: 0;
      padding: 0;
      overflow-y: auto;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-2);
      border-radius: var(--radius-sm);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    li:hover {
      background: var(--color-hover);
    }
    .failed {
      color: var(--color-danger);
    }
    .label {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      color: var(--color-text);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .failed .label {
      color: var(--color-danger);
    }
    .when {
      font-size: var(--text-xs);
      white-space: nowrap;
    }
    .empty {
      display: block;
      padding: 0 var(--space-2);
    }
  `,
})
export class BotActivity {
  readonly botId = input.required<string>();
  private readonly i18n = inject(I18nStore);
  protected readonly activities = signal<Activity[]>([]);
  protected readonly usage = signal<Usage | undefined>(undefined);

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

  /** The detail and the failure of an action, shown on hover. */
  protected tooltip(activity: Activity): string {
    return [activity.detail, activity.error].filter(Boolean).join('\n\n');
  }

  protected compact(tokens: number): string {
    return new Intl.NumberFormat(this.i18n.language(), {
      notation: 'compact',
      maximumFractionDigits: 1,
    }).format(tokens);
  }

  protected money(dollars: number): string {
    return new Intl.NumberFormat(this.i18n.language(), {
      style: 'currency',
      currency: 'USD',
      maximumFractionDigits: dollars < 10 ? 2 : 0,
    }).format(dollars);
  }

  protected when(activity: Activity): string {
    return timeSince(activity.at, this.i18n.language());
  }

  private async load(botId: string): Promise<void> {
    try {
      const [activities, usage] = await Promise.all([
        BotsService.Activity(botId),
        BotsService.Usage(botId),
      ]);
      if (botId === this.botId()) {
        this.activities.set(activities ?? []);
        this.usage.set(usage);
      }
    } catch {
      // The activity shows again at the next change.
    }
  }
}
