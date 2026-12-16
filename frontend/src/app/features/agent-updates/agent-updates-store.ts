import { DestroyRef, effect, inject, Injectable, signal, untracked } from '@angular/core';
import { Service as AgentsService, type CLIUpdate } from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { announce, unannouncedUpdates } from './agent-updates';

const ANNOUNCED_STORAGE_KEY = 'overdrive.agentUpdates.announced';

/** How often the versions of the agents are read again. */
const CHECK_INTERVAL_MILLISECONDS = 6 * 60 * 60 * 1000;

/**
 * Where each agent command line stands against its latest version: read at
 * launch and every few hours, each new version announced once. An update
 * runs in the scripts panel, where the user follows it.
 */
@Injectable({ providedIn: 'root' })
export class AgentUpdatesStore {
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly globalRuns = inject(GlobalRunsStore);
  private readonly terminalStates = inject(TerminalStatesStore);

  readonly updates = signal<CLIUpdate[]>([]);
  readonly checking = signal(false);
  /** The terminals of the updates under way, by agent. */
  readonly updating = signal<Record<string, string>>({});
  private announced = readAnnounced();

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void this.check();
    const timer = setInterval(() => void this.check(), CHECK_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(timer));
    // An update that ended is read again, to show the new version.
    effect(() => {
      const updating = this.updating();
      const ended = Object.entries(updating).filter(
        ([, terminalId]) => !this.terminalStates.stateOf(terminalId).running,
      );
      if (ended.length > 0) {
        untracked(() => {
          this.updating.update((current) => {
            const next = { ...current };
            for (const [identifier] of ended) {
              delete next[identifier];
            }
            return next;
          });
          void this.check();
        });
      }
    });
  }

  /** Reads the versions again; announces each new version once. */
  async check(): Promise<void> {
    if (!inDesktopHost() || this.checking()) {
      return;
    }
    this.checking.set(true);
    try {
      const updates = (await AgentsService.CLIUpdates()) ?? [];
      this.updates.set(updates);
      const fresh = unannouncedUpdates(updates, this.announced);
      for (const update of fresh) {
        this.toasts.show(
          this.i18n.t('{agent} {version} is available', {
            agent: update.displayName,
            version: update.latestVersion,
          }),
          'information',
          { label: this.i18n.t('Update'), run: () => void this.update(update) },
        );
      }
      if (fresh.length > 0) {
        this.announced = announce(this.announced, fresh);
        writeAnnounced(this.announced);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.checking.set(false);
    }
  }

  /** Runs the update of an agent in the scripts panel. */
  async update(update: CLIUpdate): Promise<void> {
    if (this.updating()[update.identifier]) {
      return;
    }
    const terminalId = crypto.randomUUID();
    try {
      await AgentsService.UpdateCLI(update.identifier, terminalId);
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    const title = this.i18n.t('Update {agent}', { agent: update.displayName });
    await this.globalRuns.adopt(terminalId, title, async () => {
      await this.update(update);
      return this.updating()[update.identifier];
    });
    this.globalRuns.show(terminalId);
    this.updating.update((updating) => ({ ...updating, [update.identifier]: terminalId }));
  }
}

function readAnnounced(): Record<string, string> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(ANNOUNCED_STORAGE_KEY) ?? '{}');
    return stored && typeof stored === 'object' ? (stored as Record<string, string>) : {};
  } catch {
    return {};
  }
}

function writeAnnounced(announced: Record<string, string>): void {
  try {
    localStorage.setItem(ANNOUNCED_STORAGE_KEY, JSON.stringify(announced));
  } catch {
    // Without storage, an update may be announced again at the next launch.
  }
}
