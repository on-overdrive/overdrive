import { describe, expect, it } from 'vitest';
import { FRENCH } from '@shared/i18n/translations/french';
import { SETTINGS_INDEX } from './settings-index';
import { findSetting, showTab } from './settings-reveal';
import { searchSettings } from './settings-search';
import { SETTINGS_SECTIONS } from './settings-sections';

const english = (text: string): string => text;
const french = (text: string): string => (FRENCH as Record<string, string>)[text] ?? text;
const found = (query: string, translate = english): string[] =>
  searchSettings(query, translate).map(({ section, label }) =>
    label ? `${section.identifier}/${label}` : section.identifier,
  );

describe('searchSettings', () => {
  it('finds nothing without a word', () => {
    expect(found('  ')).toEqual([]);
    expect(found('zzz')).toEqual([]);
  });

  it('puts what is named so before what only mentions it', () => {
    const results = found('approv');
    expect(results[0]).toBe('gitServer/Approvals required');
    expect(found('gitlab')[0]).toBe('gitServer/GitLab');
  });

  it('finds each service by its name, on the page of its theme', () => {
    expect(found('jira')[0]).toBe('issues/Jira');
    expect(found('linear')[0]).toBe('issues/Linear');
    expect(found('jenkins')[0]).toBe('continuousIntegration/Jenkins');
    expect(found('sonar')[0]).toBe('continuousIntegration/Sonar');
  });

  it('takes every word, in any order', () => {
    expect(found('board pull')).toContain('gitServer/Pull request board');
    expect(found('board zzz')).toEqual([]);
  });

  it('searches in the language of the interface, accents or not, and in English', () => {
    for (const query of ['approbations requises', 'approvals']) {
      expect(found(query, french)).toContain('gitServer/Approvals required');
    }
    expect(found('mises a jour', french)).toContain('general/Updates');
  });
});

describe('SETTINGS_INDEX', () => {
  const settings = Object.values(SETTINGS_INDEX).flat();

  it('holds the settings of every page', async () => {
    // Pages are read as text: most need the backend to render.
    const { readFileSync, readdirSync } = await import('node:fs' as string);
    const folder = 'src/app/features/settings';
    // Each component has a folder of its own. These rows show only while a script is edited.
    const files = (readdirSync(folder, { recursive: true }) as string[])
      .map((file) => file.replaceAll('\\', '/'))
      .filter((file) => /(?<!\.spec)\.(ts|html)$/.test(file) && !file.startsWith('script-editor/'));
    const labels = files.flatMap((file) =>
      [
        ...(readFileSync(`${folder}/${file}`, 'utf8') as string).matchAll(
          /class="(?:row-label|card-title)"\s*>\s*\{\{\s*'([^']+)'\s*\|\s*t\s*\}\}/g,
        ),
      ].map((match) => match[1]),
    );
    expect(labels.length).toBeGreaterThan(30);
    const indexed = new Set(settings.map((setting) => setting.label));
    expect(labels.filter((label) => !indexed.has(label))).toEqual([]);
  });

  it('uses the texts of the pages, which have a translation', () => {
    const services = ['GitHub', 'GitLab', 'Gitea', 'Jenkins', 'Sonar', 'Jira', 'Linear'];
    const names = new Set([...services, ...SETTINGS_SECTIONS.map((section) => section.label)]);
    const texts = settings.flatMap(({ label, hint }) => (hint ? [label, hint] : [label]));
    expect(texts.filter((text) => !names.has(text) && !(text in FRENCH))).toEqual([]);
  });
});

describe('findSetting', () => {
  it('finds the row of a label, with or without a badge', () => {
    const page = document.createElement('div');
    page.innerHTML = `
      <h3 class="card-title">Updates</h3>
      <div class="row" id="a"><span class="row-label">Chats</span></div>
      <div class="row" id="b"><span class="row-label">Chat <span>Experimental</span></span></div>`;
    expect(findSetting(page, 'Chat')?.id).toBe('b');
    expect(findSetting(page, 'Updates')?.className).toBe('card-title');
    expect(findSetting(page, 'Missing')).toBeUndefined();
  });
});

describe('showTab', () => {
  it('opens an item of a page, leaving the item open for another one', () => {
    const page = document.createElement('div');
    const clicked: string[] = [];
    const listen = (element: Element | null, name: string) =>
      element?.addEventListener('click', () => clicked.push(name));

    page.innerHTML = `
      <button data-settings-tab id="codex"><span class="name">Codex</span></button>
      <button data-settings-tab id="claude"><span class="name">Claude Code</span></button>`;
    listen(page.querySelector('#claude'), 'claude');
    expect(showTab(page, 'Claude Code')).toBe(false);
    expect(clicked).toEqual(['claude']);

    page.innerHTML = `
      <button data-settings-back id="back">Agents</button>
      <span data-settings-tab="shown"><span class="name">Codex</span></span>`;
    listen(page.querySelector('#back'), 'back');
    expect(showTab(page, 'Codex')).toBe(true);
    expect(showTab(page, 'Claude Code')).toBe(false);
    expect(clicked).toEqual(['claude', 'back']);
  });
});
