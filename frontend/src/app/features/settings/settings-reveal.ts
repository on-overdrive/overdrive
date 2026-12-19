/** Where the pages of the settings name a setting. */
const LABEL_SELECTOR = '.row-label, .card-title, .field-label, .title, h3';
/** How long a page may take to load before its setting is given up. */
const LOADING_MILLISECONDS = 3000;
const HIGHLIGHT_MILLISECONDS = 1800;

/**
 * Scrolls to a setting of the page and lights it up for a moment, once the
 * page has loaded it, on its tab when the page has some. Returns what stops
 * waiting for it.
 */
export function revealSetting(page: HTMLElement, label: string, tab?: string): () => void {
  const deadline = performance.now() + LOADING_MILLISECONDS;
  let frame = requestAnimationFrame(function look() {
    // The content of the tab shows by the next look at the latest.
    const shown = tab ? showTab(page, tab) : leaveDetail(page);
    const setting = shown ? findSetting(page, label) : undefined;
    if (setting) {
      setting.scrollIntoView({ block: 'center' });
      setting.animate([{ background: 'var(--color-selection)' }, { background: 'transparent' }], {
        duration: HIGHLIGHT_MILLISECONDS,
        easing: 'ease-in',
      });
    } else if (performance.now() < deadline) {
      frame = requestAnimationFrame(look);
    }
  });
  return () => cancelAnimationFrame(frame);
}

/**
 * Whether a tab is on screen; it is chosen when it is not. A page that opens
 * an item in its place, such as an agent, marks the items as tabs with
 * data-settings-tab, the open one with the value "shown", and the way back to
 * them with data-settings-back.
 */
export function showTab(page: HTMLElement, name: string): boolean {
  const tab = [...page.querySelectorAll<HTMLElement>('[role="tab"], [data-settings-tab]')].find(
    // Its icon is a character of a font, part of the text of the whole tab.
    (candidate) => candidate.querySelector('.name')?.textContent.trim() === name,
  );
  if (tab?.getAttribute('aria-selected') === 'true' || tab?.dataset['settingsTab'] === 'shown') {
    return true;
  }
  if (tab) {
    tab.click();
  } else {
    page.querySelector<HTMLElement>('[data-settings-back]')?.click();
  }
  return false;
}

/** Whether the page shows its own settings, leaving the item it opened. */
function leaveDetail(page: HTMLElement): boolean {
  const back = page.querySelector<HTMLElement>('[data-settings-back]');
  back?.click();
  return !back;
}

/** The row of a setting, or its title when it heads a group. */
export function findSetting(page: HTMLElement, label: string): HTMLElement | undefined {
  const named = [...page.querySelectorAll<HTMLElement>(LABEL_SELECTOR)].find((element) => {
    const text = element.textContent.trim();
    // A label may carry a badge, such as "Experimental".
    return text === label || text.startsWith(`${label} `);
  });
  return named?.closest<HTMLElement>('.row') ?? named;
}
