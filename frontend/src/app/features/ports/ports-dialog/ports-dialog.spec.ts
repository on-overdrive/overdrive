import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { PortsDialog } from './ports-dialog';
import { PortsStore } from '../ports-store';

const LISTENER = { port: 8080, address: '0.0.0.0', processId: 10, processName: 'java.exe' };

describe('PortsDialog', () => {
  const stop = vi.fn<() => Promise<void>>();
  const stopAsAdministrator = vi.fn(() => Promise.resolve());
  const toasts = { show: vi.fn(), showFailure: vi.fn() };

  beforeEach(() => {
    vi.clearAllMocks();
    TestBed.configureTestingModule({
      providers: [
        {
          provide: PortsStore,
          useValue: {
            listeners: signal([{ ...LISTENER, own: false }]),
            loading: signal(false),
            refresh: () => Promise.resolve(),
            stop,
            stopAsAdministrator,
          },
        },
        { provide: ToastStore, useValue: toasts },
      ],
    });
  });

  /** Asks to stop the process and confirms it, the system answering with a failure. */
  async function stopFailingWith(kind: string) {
    stop.mockRejectedValueOnce(new Error(JSON.stringify({ kind, message: 'Refused' })));
    const fixture = TestBed.createComponent(PortsDialog);
    await fixture.whenStable();
    (fixture.nativeElement as HTMLElement)
      .querySelector<HTMLButtonElement>('app-listener-row button')!
      .click();
    await answer(true);
  }

  const question = () => TestBed.inject(ConfirmationStore).pending();
  const answer = async (confirmed: boolean) => {
    TestBed.inject(ConfirmationStore).answer(confirmed);
    await new Promise((resolve) => setTimeout(resolve));
  };

  it('offers to stop as an administrator a process that takes one', async () => {
    await stopFailingWith('needsAdministrator');
    expect(question()?.title).toBe('Stop java.exe as an administrator?');
    expect(stopAsAdministrator).not.toHaveBeenCalled();

    await answer(true);
    expect(stopAsAdministrator).toHaveBeenCalledOnce();
    expect(toasts.show).toHaveBeenCalledWith('java.exe stopped', 'success');
  });

  it('leaves the process when the user would rather not', async () => {
    await stopFailingWith('needsAdministrator');
    await answer(false);
    expect(stopAsAdministrator).not.toHaveBeenCalled();
    expect(toasts.show).not.toHaveBeenCalled();
  });

  it('tells any other failure', async () => {
    await stopFailingWith('invalidInput');
    expect(question()).toBeUndefined();
    expect(toasts.showFailure).toHaveBeenCalledOnce();
  });
});
