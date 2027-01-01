import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project, Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectChecksStore } from '@features/project-run/project-checks-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { ChecksCommand } from './checks-command';

describe('ChecksCommand', () => {
  const command = signal<string | undefined>(undefined);
  const checks = { commandOf: () => command(), load: vi.fn(), save: vi.fn() };
  const runs = { configureChecks: vi.fn() };
  const toasts = { showFailure: vi.fn() };
  const main = { id: 'web-main', projectId: 'web' } as Task;
  let fixture: ComponentFixture<ChecksCommand>;
  let host: HTMLElement;

  beforeEach(() => {
    [checks.load, checks.save, runs.configureChecks, toasts.showFailure].forEach((mock) =>
      mock.mockReset(),
    );
    checks.load.mockResolvedValue(undefined);
    checks.save.mockImplementation(async (_: string, saved: string) => command.set(saved.trim()));
    TestBed.configureTestingModule({
      providers: [
        { provide: ProjectChecksStore, useValue: checks },
        { provide: ProjectRunStore, useValue: runs },
        { provide: ToastStore, useValue: toasts },
        { provide: TasksStore, useValue: { mainOf: () => main } },
      ],
    });
  });

  function show(shown: string | undefined): HTMLInputElement {
    command.set(shown);
    fixture = TestBed.createComponent(ChecksCommand);
    fixture.componentRef.setInput('project', { id: 'web', name: 'Shop' } as Project);
    fixture.detectChanges();
    host = fixture.nativeElement as HTMLElement;
    return host.querySelector('input')!;
  }
  async function type(field: HTMLInputElement, typed: string): Promise<void> {
    field.value = typed;
    field.dispatchEvent(new Event('change'));
    await fixture.whenStable();
    fixture.detectChanges();
  }

  it('shows the command of the project, under its name', () => {
    const field = show('npm test');
    expect(checks.load).toHaveBeenCalledExactlyOnceWith('web');
    expect(field.value).toBe('npm test');
    expect(field.labels![0].textContent).toContain('Shop');
    expect(field.placeholder).toBe('');
  });

  it('tells that nothing is checked without a command, once it is known', async () => {
    const field = show(undefined);
    expect(field.disabled).toBe(true);
    expect(field.placeholder).toBe('');
    command.set('');
    fixture.detectChanges();
    expect(field.disabled).toBe(false);
    expect(field.placeholder).toBe('None: nothing is checked');
    await type(field, ' make test ');
    expect(checks.save).toHaveBeenCalledExactlyOnceWith('web', ' make test ');
    expect(field.placeholder).toBe('');
    expect(field.value).toBe('make test');
  });

  it('gives the previous command back when the new one could not be saved', async () => {
    const field = show('npm test');
    checks.save.mockRejectedValue(new Error('disk full'));
    await type(field, 'make');
    expect(toasts.showFailure).toHaveBeenCalledOnce();
    expect(field.value).toBe('npm test');
  });

  it('cannot be changed when it could not be read', async () => {
    checks.load.mockRejectedValue(new Error('disk full'));
    const field = show(undefined);
    await fixture.whenStable();
    expect(toasts.showFailure).toHaveBeenCalledOnce();
    expect(field.disabled).toBe(true);
  });

  it('opens the run settings of the project at its checks', () => {
    show('npm test');
    host.querySelector('button')!.click();
    expect(runs.configureChecks).toHaveBeenCalledExactlyOnceWith(main);
  });
});
