import { computed, Injectable, signal } from '@angular/core';

const SIDE_PANEL_STORAGE_KEY = 'overdrive.side-panel';
const COMPACT_SIDEBAR_STORAGE_KEY = 'overdrive.compact-sidebar';
const WIDTHS_STORAGE_KEY = 'overdrive.panel-widths';
const SCRIPTS_PANEL_HEIGHT_STORAGE_KEY = 'overdrive.scripts-panel-height';

/** Width limits of the resizable panels, in pixels. */
export const SIDEBAR_WIDTH = { minimum: 200, default: 264, maximum: 480 };
/** Width of the sidebar once compact, in pixels. */
export const COMPACT_SIDEBAR_WIDTH = 56;
export const SIDE_PANEL_WIDTH = { minimum: 300, default: 440, maximum: 900 };
/** Width of the conversations of a bot, beside the chosen one. */
export const BOT_CONVERSATIONS_WIDTH = { minimum: 180, default: 264, maximum: 520 };
/** Height limits of the scripts panel, in pixels. */
export const SCRIPTS_PANEL_HEIGHT = { minimum: 120, default: 320, maximum: 1200 };
/** The scripts panel never takes more of the window than this, so the workspace stays usable. */
const SCRIPTS_PANEL_MAXIMUM_WINDOW_SHARE = 0.7;

interface PanelWidths {
  sidebar: number;
  sidePanel: number;
  botConversations: number;
}

/** Tabs of the palette, each listing one kind of entry; "all" lists every kind. */
export type PaletteTab = 'all' | 'tasks' | 'commands' | 'scripts' | 'ssh' | 'files';

/** Side panel tabs; a plugin panel is `plugin:<plugin>:<panel>`. */
export type SidePanelTab =
  'changes' | 'commit' | 'graph' | 'sessions' | 'search' | 'files' | `plugin:${string}`;

/** Which panels and overlays are open. */
@Injectable({ providedIn: 'root' })
export class PanelsStore {
  readonly sidePanelOpen = signal(readSidePanelPreference());
  /** The compact sidebar shows the projects' avatars and their tasks as tiles. */
  readonly sidebarCompact = signal(readCompactSidebarPreference());
  readonly sidePanelTab = signal<SidePanelTab>('changes');
  readonly paletteOpen = signal(false);
  /** The tab the palette opens on. */
  readonly paletteTab = signal<PaletteTab>('all');
  readonly settingsOpen = signal(false);
  readonly portsOpen = signal(false);
  /** Bumped to ask the search tab to focus its field. */
  readonly searchFocusRequest = signal(0);
  /** The pull request board covers the task area while it is open. */
  readonly boardOpen = signal(false);
  /** Whether the experiment of the factory is on; `FactoryExperiment` keeps it. */
  readonly factoryEnabled = signal(false);
  private readonly factoryWanted = signal(false);
  /** The factory covers the whole window but its bars while it is open. */
  readonly factoryOpen = computed(() => this.factoryEnabled() && this.factoryWanted());
  /** The page of a plugin covering the task area, by its key; empty for none. */
  readonly pluginPage = signal('');
  /** The review of the task on screen covers the task area while it is open. */
  readonly reviewOpen = signal(false);
  /** The settings section shown when the settings open. */
  readonly settingsSection = signal('general');
  /** The setting of that section to scroll to, by its label; empty for none. */
  readonly settingsLabel = signal('');
  readonly sidebarWidth = signal(readWidths().sidebar);
  readonly sidePanelWidth = signal(readWidths().sidePanel);
  readonly botConversationsWidth = signal(readWidths().botConversations);
  readonly scriptsPanelHeight = signal(readScriptsPanelHeight());
  /**
   * Whether the review made the sidebar compact, to give it the room, and
   * puts it back once closed. Choosing a sidebar meanwhile keeps that choice.
   */
  private sidebarCompactedForReview = false;
  /** Whether the review was opened from the factory, which shows again once it closes. */
  private reviewFromFactory = false;

  resizeSidebar(delta: number): void {
    this.sidebarWidth.set(clamp(this.sidebarWidth() + delta, SIDEBAR_WIDTH));
    this.storeWidths();
  }

  /** The side panel grows when its first edge moves back. */
  resizeSidePanel(delta: number): void {
    this.sidePanelWidth.set(clamp(this.sidePanelWidth() - delta, SIDE_PANEL_WIDTH));
    this.storeWidths();
  }

  resizeBotConversations(delta: number): void {
    this.botConversationsWidth.set(
      clamp(this.botConversationsWidth() + delta, BOT_CONVERSATIONS_WIDTH),
    );
    this.storeWidths();
  }

  resetBotConversations(): void {
    this.botConversationsWidth.set(BOT_CONVERSATIONS_WIDTH.default);
    this.storeWidths();
  }

  resetSidebar(): void {
    this.sidebarWidth.set(SIDEBAR_WIDTH.default);
    this.storeWidths();
  }

  resetSidePanel(): void {
    this.sidePanelWidth.set(SIDE_PANEL_WIDTH.default);
    this.storeWidths();
  }

  /** The scripts panel grows when its top edge moves up. */
  resizeScriptsPanel(delta: number): void {
    const limits = {
      ...SCRIPTS_PANEL_HEIGHT,
      maximum: Math.min(
        SCRIPTS_PANEL_HEIGHT.maximum,
        window.innerHeight * SCRIPTS_PANEL_MAXIMUM_WINDOW_SHARE,
      ),
    };
    const current = Math.min(this.scriptsPanelHeight(), limits.maximum);
    this.scriptsPanelHeight.set(clamp(current - delta, limits));
    this.storeScriptsPanelHeight();
  }

  resetScriptsPanel(): void {
    this.scriptsPanelHeight.set(SCRIPTS_PANEL_HEIGHT.default);
    this.storeScriptsPanelHeight();
  }

  private storeScriptsPanelHeight(): void {
    try {
      localStorage.setItem(SCRIPTS_PANEL_HEIGHT_STORAGE_KEY, String(this.scriptsPanelHeight()));
    } catch {
      // The height applies to this session only.
    }
  }

  private storeWidths(): void {
    try {
      const widths: PanelWidths = {
        sidebar: this.sidebarWidth(),
        sidePanel: this.sidePanelWidth(),
        botConversations: this.botConversationsWidth(),
      };
      localStorage.setItem(WIDTHS_STORAGE_KEY, JSON.stringify(widths));
    } catch {
      // The widths apply to this session only.
    }
  }

  toggleSidePanel(): void {
    this.sidePanelOpen.update((open) => !open);
    try {
      localStorage.setItem(SIDE_PANEL_STORAGE_KEY, String(this.sidePanelOpen()));
    } catch {
      // The choice applies to this session only.
    }
  }

  toggleCompactSidebar(): void {
    this.sidebarCompactedForReview = false;
    this.sidebarCompact.update((compact) => !compact);
    try {
      localStorage.setItem(COMPACT_SIDEBAR_STORAGE_KEY, String(this.sidebarCompact()));
    } catch {
      // The choice applies to this session only.
    }
  }

  openPalette(tab: PaletteTab = 'all'): void {
    this.paletteTab.set(tab);
    this.paletteOpen.set(true);
  }

  toggleBoard(): void {
    this.closeFactory();
    this.pluginPage.set('');
    this.boardOpen.update((open) => !open);
  }

  openBoard(): void {
    this.closeFactory();
    this.pluginPage.set('');
    this.boardOpen.set(true);
  }

  closeBoard(): void {
    this.boardOpen.set(false);
  }

  toggleFactory(): void {
    this.boardOpen.set(false);
    this.pluginPage.set('');
    this.factoryWanted.set(this.factoryEnabled() && !this.factoryOpen());
  }

  closeFactory(): void {
    this.factoryWanted.set(false);
  }

  togglePluginPage(key: string): void {
    this.closeFactory();
    this.boardOpen.set(false);
    this.pluginPage.update((open) => (open === key ? '' : key));
  }

  openPluginPage(key: string): void {
    this.closeFactory();
    this.boardOpen.set(false);
    this.pluginPage.set(key);
  }

  closePluginPage(): void {
    this.pluginPage.set('');
  }

  openReview(): void {
    this.reviewFromFactory = this.factoryOpen();
    this.closeFactory();
    this.boardOpen.set(false);
    this.pluginPage.set('');
    if (!this.reviewOpen() && !this.sidebarCompact()) {
      // Not saved: the sidebar comes back as it was once the review closes.
      this.sidebarCompact.set(true);
      this.sidebarCompactedForReview = true;
    }
    this.reviewOpen.set(true);
  }

  /** Closes the review, and goes back to the factory when it was opened from there. */
  closeReview(): void {
    const fromFactory = this.reviewOpen() && this.reviewFromFactory;
    this.leaveReview();
    if (fromFactory) {
      this.boardOpen.set(false);
      this.pluginPage.set('');
      this.factoryWanted.set(true);
    }
  }

  /** Closes the review for what the user went to instead. */
  leaveReview(): void {
    this.reviewFromFactory = false;
    if (this.reviewOpen() && this.sidebarCompactedForReview) {
      this.sidebarCompact.set(false);
    }
    this.sidebarCompactedForReview = false;
    this.reviewOpen.set(false);
  }

  toggleReview(): void {
    if (this.reviewOpen()) {
      this.closeReview();
    } else {
      this.openReview();
    }
  }

  /** Leaves the pages that cover the sidebar, for what it is asked to show. */
  uncoverSidebar(): void {
    this.closeFactory();
    this.settingsOpen.set(false);
  }

  openSettings(section = 'general', label = ''): void {
    this.settingsSection.set(section);
    this.settingsLabel.set(label);
    this.settingsOpen.set(true);
  }

  showSidePanel(tab: SidePanelTab): void {
    this.sidePanelTab.set(tab);
    if (!this.sidePanelOpen()) {
      this.toggleSidePanel();
    }
  }
}

function readSidePanelPreference(): boolean {
  try {
    return localStorage.getItem(SIDE_PANEL_STORAGE_KEY) !== 'false';
  } catch {
    return true;
  }
}

function clamp(width: number, limits: { minimum: number; maximum: number }): number {
  return Math.min(Math.max(Math.round(width), limits.minimum), limits.maximum);
}

function readScriptsPanelHeight(): number {
  try {
    const stored = Number(localStorage.getItem(SCRIPTS_PANEL_HEIGHT_STORAGE_KEY));
    return clamp(stored || SCRIPTS_PANEL_HEIGHT.default, SCRIPTS_PANEL_HEIGHT);
  } catch {
    return SCRIPTS_PANEL_HEIGHT.default;
  }
}

function readWidths(): PanelWidths {
  try {
    const stored = JSON.parse(
      localStorage.getItem(WIDTHS_STORAGE_KEY) ?? '{}',
    ) as Partial<PanelWidths>;
    return {
      sidebar: clamp(stored.sidebar ?? SIDEBAR_WIDTH.default, SIDEBAR_WIDTH),
      sidePanel: clamp(stored.sidePanel ?? SIDE_PANEL_WIDTH.default, SIDE_PANEL_WIDTH),
      botConversations: clamp(
        stored.botConversations ?? BOT_CONVERSATIONS_WIDTH.default,
        BOT_CONVERSATIONS_WIDTH,
      ),
    };
  } catch {
    return {
      sidebar: SIDEBAR_WIDTH.default,
      sidePanel: SIDE_PANEL_WIDTH.default,
      botConversations: BOT_CONVERSATIONS_WIDTH.default,
    };
  }
}

function readCompactSidebarPreference(): boolean {
  try {
    return localStorage.getItem(COMPACT_SIDEBAR_STORAGE_KEY) === 'true';
  } catch {
    return false;
  }
}
