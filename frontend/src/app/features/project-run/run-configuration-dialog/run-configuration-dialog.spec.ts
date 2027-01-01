import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectRunStore } from '../project-run-store';
import { RunConfigurationDialog } from './run-configuration-dialog';

describe('RunConfigurationDialog', () => {
  const task = { id: 'task', projectId: 'web', worktreePath: '/web' } as Task;
  /** Answers a call of the backend from its arguments. */
  const backend = vi.fn<(...values: unknown[]) => unknown>();
  const checksWanted = signal(false);

  beforeEach(() => {
    backend.mockReset();
    checksWanted.set(false);
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) =>
      Response.json(backend(...JSON.parse(String(options?.body)).args.args) ?? null),
    );
    TestBed.overrideComponent(RunConfigurationDialog, {
      set: { imports: [], template: '', styleUrl: undefined, styles: '' },
    });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ProjectRunStore,
          useValue: {
            configuring: signal(task),
            repairing: signal(''),
            checksWanted,
            start: vi.fn(),
          },
        },
        { provide: ProjectsStore, useValue: { find: () => ({ name: 'web' }) } },
        {
          provide: ScriptsStore,
          useValue: { interpreter: () => undefined, availableInterpreters: signal([]) },
        },
        { provide: ToastStore, useValue: { showFailure: vi.fn() } },
      ],
    });
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  /** What the template reads and calls. */
  interface Shown {
    checks(): string;
    loaded(): boolean;
    save(task: Task, andRun: boolean): Promise<void>;
  }
  const show = () =>
    TestBed.createComponent(RunConfigurationDialog).componentInstance as unknown as Shown;

  it('reads the checks of the project, and saves them with the run command', async () => {
    backend.mockImplementation((...values) =>
      values.length === 2
        ? { command: 'npm start', interpreter: '', suggestion: { command: '', framework: '' } }
        : 'npm test',
    );
    const dialog = show();
    await vi.waitFor(() => expect(dialog.loaded()).toBe(true));
    expect(dialog.checks()).toBe('npm test');
    await dialog.save(task, false);
    expect(backend).toHaveBeenLastCalledWith('web', 'npm test');
  });

  it.each([true, false])('goes to the checks when the user came for them: %s', async (wanted) => {
    TestBed.overrideComponent(RunConfigurationDialog, {
      set: { template: '@if (task()) {<input #checksField />}' },
    });
    checksWanted.set(wanted);
    backend.mockImplementation((...values) =>
      values.length === 2 ? { command: '', interpreter: '', suggestion: { command: '' } } : '',
    );
    const fixture = TestBed.createComponent(RunConfigurationDialog);
    const host = fixture.nativeElement as HTMLElement;
    document.body.append(host);
    const dialog = fixture.componentInstance as unknown as Shown;
    // The settings may be read before the dialog first shows.
    await vi.waitFor(() => expect(dialog.loaded()).toBe(true));
    fixture.detectChanges();
    expect(document.activeElement === host.querySelector('input')).toBe(wanted);
    await dialog.save(task, false);
    expect(checksWanted()).toBe(false);
  });

  it('is not ready to save when the settings could not be read', async () => {
    backend.mockImplementation(() => {
      throw new Error('disk full');
    });
    const dialog = show();
    await vi.waitFor(() => expect(TestBed.inject(ToastStore).showFailure).toHaveBeenCalled());
    expect(dialog.loaded()).toBe(false);
  });
});
