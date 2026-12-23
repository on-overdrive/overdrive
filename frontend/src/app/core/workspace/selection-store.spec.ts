import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { SelectionStore } from './selection-store';

describe('SelectionStore', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  it('tells a choice even of the same task, but not a task selected behind the factory', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.select('task');
    selection.select('task');
    expect(selection.choices()).toBe(2);
    selection.selectBehind('created');
    expect([selection.taskId(), selection.choices()]).toEqual(['created', 2]);
  });

  it('hides the bot on the projects view and shows the last task again', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.select('task');
    selection.selectBot('bot');
    expect(selection.sidebarView()).toBe('bots');

    selection.changeSidebarView('projects');

    expect(selection.botId()).toBe('');
    expect(selection.taskId()).toBe('task');
  });

  it('resumes the last bot when going back to the bots view', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.selectBot('bot');
    selection.changeSidebarView('branches');

    selection.changeSidebarView('bots');

    expect(selection.botId()).toBe('bot');
  });

  it('leaves the bots view when a task is chosen elsewhere, as from the palette', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.selectBot('bot');

    selection.select('task');

    expect(selection.sidebarView()).toBe('projects');
    expect(selection.botId()).toBe('');
  });

  it('keeps the branches view when a task is chosen from it', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.changeSidebarView('branches');

    selection.select('task');

    expect(selection.sidebarView()).toBe('branches');
  });

  it('opens on the last bot when the window starts on the bots view', () => {
    TestBed.inject(SelectionStore).selectBot('bot');
    TestBed.resetTestingModule();

    const reopened = TestBed.inject(SelectionStore);

    expect(reopened.sidebarView()).toBe('bots');
    expect(reopened.botId()).toBe('bot');
  });

  it('shows Skills & tools in the bots view, and leaves it for a bot, a task or another view', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.openSkills();
    expect(selection.skillsOpen()).toBe(true);
    expect(selection.sidebarView()).toBe('bots');

    selection.selectBot('bot');
    expect(selection.skillsOpen()).toBe(false);

    selection.openSkills();
    selection.changeSidebarView('projects');
    expect(selection.skillsOpen()).toBe(false);
  });

  it('closes the screen of a bot when another bot or a task is chosen', () => {
    const selection = TestBed.inject(SelectionStore);
    selection.botIdForEditing.set('bot');
    selection.selectBot('other');
    expect(selection.botIdForEditing()).toBeUndefined();

    selection.botIdForEditing.set('');
    selection.select('task');
    expect(selection.botIdForEditing()).toBeUndefined();
  });
});
