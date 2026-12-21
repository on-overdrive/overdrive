import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { Action, Decision } from '@backend/features/sshconnections';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { SSHAccessPrompt } from './ssh-access-prompt';

describe('SSHAccessPrompt', () => {
  it('waits for the passphrase of a locked key before it lets the agent connect', async () => {
    const decide = vi.fn().mockResolvedValue(undefined);
    const request = {
      id: 'request',
      connectionName: 'raspberry',
      taskId: 'task',
      taskTitle: 'Task',
      action: Action.ActionRun,
      detail: 'uptime',
      reason: '',
      needsPassword: false,
      needsPassphrase: true,
      lockedKey: '/home/pi/.ssh/id',
      passphraseRefused: true,
      granted: true,
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: SSHConnectionsStore, useValue: { requests: signal([request]), decide } },
        ...[ToastStore, TasksStore, WorkspaceActions].map((provide) => ({
          provide,
          useValue: {},
        })),
      ],
    });
    const fixture = TestBed.createComponent(SSHAccessPrompt);
    await fixture.whenStable();
    const element = fixture.nativeElement as HTMLElement;
    const connect = element.querySelector<HTMLButtonElement>('.primary')!;
    const field = element.querySelector<HTMLInputElement>('input[type=password]')!;
    expect(field.placeholder).toContain('/home/pi/.ssh/id');
    expect(element.querySelector('.refused')).not.toBeNull();
    expect(connect.disabled).toBe(true);

    field.value = 'open sesame';
    field.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    connect.click();
    expect(decide).toHaveBeenCalledWith('request', Decision.DecisionOnce, 'open sesame');
  });
});
