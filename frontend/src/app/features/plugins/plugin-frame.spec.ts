import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { PluginHost } from '@core/plugins/plugin-host';
import type { PluginFrameSource } from '@core/plugins/plugin-interface-store';
import { PluginFrame } from './plugin-frame';

const SOURCE: PluginFrameSource = {
  key: 'helper:background',
  pluginIdentifier: 'helper',
  pluginName: 'Helper',
  panelIdentifier: '',
  title: 'Helper',
  url: '/plugin-files/helper/@overdrive/background.html',
};

describe('PluginFrame', () => {
  let detach: ReturnType<typeof vi.fn>;
  let attach: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    TestBed.resetTestingModule();
    detach = vi.fn();
    attach = vi.fn(() => detach);
    TestBed.configureTestingModule({ providers: [{ provide: PluginHost, useValue: { attach } }] });
    vi.spyOn(console, 'warn').mockImplementation(() => undefined);
  });

  afterEach(() => vi.restoreAllMocks());

  async function render() {
    const fixture = TestBed.createComponent(PluginFrame);
    fixture.componentRef.setInput('source', SOURCE);
    await fixture.whenStable();
    const element = (fixture.nativeElement as HTMLElement).querySelector('iframe')!;
    return { fixture, element };
  }

  it('loads the page of the plugin and attaches the frame', async () => {
    const { element } = await render();

    expect(element.getAttribute('src')).toBe(SOURCE.url);
    expect(attach).toHaveBeenCalledOnce();
    element.dispatchEvent(new Event('load'));
    expect(detach).not.toHaveBeenCalled();
  });

  it('does not reload the frame for a new source with the same address', async () => {
    const { fixture } = await render();

    fixture.componentRef.setInput('source', { ...SOURCE });
    await fixture.whenStable();

    expect(attach).toHaveBeenCalledOnce();
  });

  it('cuts the frame off once it navigates away from the page', async () => {
    const { element } = await render();

    element.dispatchEvent(new Event('load'));
    element.dispatchEvent(new Event('load'));

    expect(detach).toHaveBeenCalledOnce();
    expect(element.getAttribute('src')).toBe('about:blank');
    element.dispatchEvent(new Event('load'));
    expect(detach).toHaveBeenCalledOnce();
  });

  it('detaches the frame when it is destroyed', async () => {
    const { fixture } = await render();

    fixture.destroy();

    expect(detach).toHaveBeenCalledOnce();
  });
});
