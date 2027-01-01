import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { ImagePreview } from './image-preview';

describe('ImagePreview', () => {
  let fixture: ComponentFixture<ImagePreview>;
  const dialog = () => (fixture.nativeElement as HTMLElement).querySelector('dialog')!;
  const originalShowModal = HTMLDialogElement.prototype.showModal;
  const showModal = vi.fn(function (this: HTMLDialogElement) {
    this.setAttribute('open', '');
  });

  beforeEach(async () => {
    HTMLDialogElement.prototype.showModal = showModal;
    fixture = TestBed.createComponent(ImagePreview);
    fixture.componentRef.setInput('source', 'data:image/png;base64,AAAA');
    await fixture.whenStable();
  });

  afterEach(() => {
    fixture.destroy();
    showModal.mockClear();
    HTMLDialogElement.prototype.showModal = originalShowModal;
  });

  // In a panel that clips or transforms, a fixed overlay was cut: the top
  // layer of a modal dialog is cut by nothing.
  it('opens the image in the top layer, sized to the window', () => {
    expect(showModal).toHaveBeenCalledOnce();
    expect(dialog().open).toBe(true);
    expect(dialog().querySelector('img')?.getAttribute('src')).toBe('data:image/png;base64,AAAA');
  });

  it('keeps the dialogs nobody asked for closed while it shows', () => {
    const unprompted = TestBed.inject(UnpromptedDialogs);
    expect(unprompted.allowed()).toBe(false);
    fixture.destroy();
    expect(unprompted.allowed()).toBe(true);
  });

  it('closes on Escape and on a click', () => {
    const closed = vi.fn();
    fixture.componentInstance.closed.subscribe(closed);
    const cancel = new Event('cancel', { cancelable: true });
    dialog().dispatchEvent(cancel);
    expect(cancel.defaultPrevented).toBe(true);
    dialog().click();
    expect(closed).toHaveBeenCalledTimes(2);
  });
});
