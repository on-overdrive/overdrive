import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { Authentication } from '@backend/features/sshconnections';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import {
  SSHConnectionsStore,
  type ConnectionDraft,
} from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SSHSessionLauncher } from '@features/scripts/ssh-session-launcher';
import { SSHConnectionEditor } from './ssh-connection-editor';

const CONNECTION: ConnectionDraft = {
  id: 'connection',
  name: 'raspberry',
  host: 'pi.local',
  user: 'pi',
  port: 22,
  identityFile: '~/.ssh/id',
  authentication: Authentication.AuthenticationKey,
  description: '',
};

describe('SSHConnectionEditor', () => {
  it('asks for the passphrase of a locked key, then tests with it', async () => {
    const test = vi
      .fn()
      .mockRejectedValueOnce(
        new Error(JSON.stringify({ kind: 'passphraseNeeded', message: 'type the passphrase' })),
      )
      .mockResolvedValue(undefined);
    TestBed.configureTestingModule({
      providers: [
        { provide: SSHConnectionsStore, useValue: { test, testSettings: test } },
        ...[ConfirmationStore, ToastStore, PanelsStore, SSHSessionLauncher].map((provide) => ({
          provide,
          useValue: {},
        })),
      ],
    });
    const fixture = TestBed.createComponent(SSHConnectionEditor);
    fixture.componentRef.setInput('connection', CONNECTION);
    await fixture.whenStable();
    const element = fixture.nativeElement as HTMLElement;
    const field = () => element.querySelector<HTMLInputElement>('input[type=password]');
    expect(field()).toBeNull();

    element.querySelector<HTMLButtonElement>('.actions button')!.click();
    await vi.waitFor(() => expect(field()).not.toBeNull());
    expect(test).toHaveBeenLastCalledWith('connection', '');

    field()!.value = 'open sesame';
    field()!.dispatchEvent(new Event('input'));
    element.querySelector<HTMLButtonElement>('.actions button')!.click();
    await vi.waitFor(() =>
      expect(element.querySelector('.status')?.getAttribute('data-tone')).toBe('passed'),
    );
    // The choice to be asked each time is not saved yet.
    expect(test).toHaveBeenLastCalledWith(
      { ...CONNECTION, authentication: Authentication.AuthenticationKeyAsk },
      'open sesame',
    );
  });
});
