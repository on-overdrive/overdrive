import { hideNativeContextMenu } from './native-context-menu';

describe('hideNativeContextMenu', () => {
  beforeAll(() => hideNativeContextMenu());

  function rightClick(tag: string): boolean {
    const element = document.body.appendChild(document.createElement(tag));
    const event = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
    element.dispatchEvent(event);
    element.remove();
    return event.defaultPrevented;
  }

  it('hides the menu outside text', () => {
    expect(rightClick('div')).toBe(true);
  });

  it('keeps the menu of text fields', () => {
    expect(rightClick('input')).toBe(false);
    expect(rightClick('textarea')).toBe(false);
  });
});
