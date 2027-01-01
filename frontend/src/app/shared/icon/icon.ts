import { Component, computed, input } from '@angular/core';

/**
 * Code points of the Phosphor icon font, bundled with the application. The
 * comment gives the Phosphor name of each icon.
 */
const ICON_GLYPHS = {
  plus: '\u{e3d4}', // plus
  minus: '\u{e32a}', // minus
  close: '\u{e4f6}', // x
  play: '\u{e3d0}', // play
  stop: '\u{e46c}', // stop
  microphone: '\u{e326}', // microphone
  resume: '\u{e038}', // arrow-counter-clockwise
  trash: '\u{e4a6}', // trash
  chevronRight: '\u{e13a}', // caret-right
  chevronDown: '\u{e136}', // caret-down
  chevronLeft: '\u{e138}', // caret-left
  more: '\u{e1fe}', // dots-three
  handle: '\u{e794}', // dots-six
  bug: '\u{e5f4}', // bug
  idea: '\u{e2dc}', // lightbulb
  locate: '\u{e1d6}', // crosshair
  splitRight: '\u{e546}', // columns
  splitDown: '\u{e5a2}', // rows
  fullScreen: '\u{e1d0}', // corners-out
  leaveFullScreen: '\u{e1ce}', // corners-in
  terminal: '\u{eae8}', // terminal-window
  branch: '\u{e278}', // git-branch
  file: '\u{e230}', // file
  folder: '\u{e24a}', // folder
  settings: '\u{e272}', // gear-six
  search: '\u{e30c}', // magnifying-glass
  filter: '\u{e268}', // funnel-simple
  check: '\u{e182}', // check
  verified: '\u{e606}', // seal-check
  question: '\u{e3e8}', // question
  push: '\u{e08e}', // arrow-up
  pull: '\u{e03e}', // arrow-down
  discard: '\u{e08a}', // arrow-u-up-left
  sun: '\u{e472}', // sun
  moon: '\u{e330}', // moon
  monitor: '\u{e32e}', // monitor
  bell: '\u{e0ce}', // bell
  refresh: '\u{e036}', // arrow-clockwise
  command: '\u{e1c4}', // command
  history: '\u{e1a0}', // clock-counter-clockwise
  clock: '\u{e19a}', // clock
  context: '\u{e34e}', // notebook
  diff: '\u{e27c}', // git-diff
  edit: '\u{e3b4}', // pencil-simple
  copy: '\u{e1ca}', // copy
  external: '\u{e5de}', // arrow-square-out
  agent: '\u{e762}', // robot
  bot: '\u{e436}', // smiley
  share: '\u{e408}', // share-network
  sidebar: '\u{ec24}', // sidebar-simple
  gauge: '\u{e628}', // gauge
  folderPlus: '\u{e258}', // folder-plus
  folderOpen: '\u{e256}', // folder-open
  collapseAll: '\u{e532}', // arrows-in-line-vertical
  expandAll: '\u{e536}', // arrows-out-line-vertical
  treeView: '\u{ee48}', // tree-view
  listView: '\u{e2f0}', // list
  sparkle: '\u{e6a2}', // sparkle
  money: '\u{e550}', // currency-dollar
  arrange: '\u{e67c}', // tree-structure
  star: '\u{e46a}', // star
  pin: '\u{e3e2}', // push-pin
  unpin: '\u{e3e4}', // push-pin-slash
  show: '\u{e220}', // eye
  hide: '\u{e224}', // eye-slash
  tab: '\u{e0f6}', // browsers
  pullRequest: '\u{e282}', // git-pull-request
  merged: '\u{e280}', // git-merge
  fork: '\u{e27e}', // git-fork
  github: '\u{e576}', // github-logo
  gitlab: '\u{e694}', // gitlab-logo
  kanban: '\u{eb54}', // kanban
  build: '\u{e80e}', // hammer
  passed: '\u{e184}', // check-circle
  failed: '\u{e4f8}', // x-circle
  pending: '\u{e602}', // circle-dashed
  warning: '\u{e4e2}', // warning-circle
  aborted: '\u{e3de}', // prohibit
  comment: '\u{e168}', // chat-circle
  user: '\u{e4c2}', // user
  fire: '\u{e242}', // fire
  ports: '\u{eb56}', // plugs
  readAll: '\u{e53a}', // checks
  review: '\u{e238}', // file-magnifying-glass
  remoteControl: '\u{e1e0}', // device-mobile
  toolbox: '\u{eca0}', // toolbox
  wrench: '\u{e5d4}', // wrench
  download: '\u{e20c}', // download-simple
  globe: '\u{e288}', // globe
  lock: '\u{e2fa}', // lock
  unlock: '\u{e306}', // lock-open
  shield: '\u{e40a}', // shield
  factory: '\u{e760}', // factory
  stage: '\u{e1da}', // cube
  plan: '\u{e198}', // clipboard-text
  approval: '\u{e40c}', // shield-check
  code: '\u{e1bc}', // code
  test: '\u{e79e}', // flask
  flag: '\u{e244}', // flag
  pause: '\u{e39e}', // pause
  next: '\u{e06c}', // arrow-right
} as const;

/** Name of an available icon. */
export type IconName = keyof typeof ICON_GLYPHS;

/** Whether a name read at runtime, from a plugin for instance, is an icon. */
export function isIconName(name: string): name is IconName {
  return Object.hasOwn(ICON_GLYPHS, name);
}

/** Draws an icon of the Phosphor font; it follows the text color. */
@Component({
  selector: 'app-icon',
  template: '{{ glyph() }}',
  host: { 'aria-hidden': 'true', '[style.font-size.px]': 'size()' },
  styleUrl: './icon.css',
})
export class Icon {
  readonly name = input.required<IconName>();
  readonly size = input(16);
  protected readonly glyph = computed(() => ICON_GLYPHS[this.name()]);
}
