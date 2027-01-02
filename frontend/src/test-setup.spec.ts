import { describe, expect, it, vi } from 'vitest';

describe('the window the specs share', () => {
  it('may be asked for a frame while the timers are fake', () => {
    vi.useFakeTimers();
    const field = document.body.appendChild(document.createElement('input'));
    field.focus();
    field.remove();
  });

  it('still draws its frames in the next spec', async () => {
    expect(vi.isFakeTimers()).toBe(false);
    const drawn = vi.fn();
    requestAnimationFrame(drawn);
    await vi.waitFor(() => expect(drawn).toHaveBeenCalledOnce());
  });
});
