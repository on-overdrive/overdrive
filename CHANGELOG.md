# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The factory, an experiment to turn on in the settings, under General: its
  button, next to the pull requests, shows the tasks of every
  project in the stages of a workflow, over the whole window; the button again, or
  Escape, goes back to your worktrees. Start from one of
  three workflows or from a custom one, add others beside it, and edit their
  stages and the links between them; Cancel puts the workflow back as it was
  before you edited it. It holds the tasks created from it, and those you add from
  their menu in the sidebar. A task added takes its stage from its
  pull request, until you drag it to another; stages are for an agent or for
  you, and each task can be given to the other. Drag the stages to arrange the
  graph, drag its background or scroll to move around it, and zoom or center it
  again with its buttons. Drag a dot on the
  edge of a stage to another to link them, click a link to change it, and
  use the + in its middle to add a stage there. Auto layout arranges the stages
  in the least room, with as few links crossed as possible. Write to the agents from the box over the graph,
  the same as in the chats, mentioning one or several with @, and give a stage
  the instruction its agent is offered when you move a task there. The questions of the agents, their
  permission requests and the trust of a new project are answered there too.
  Tasks move on by themselves: agents know the stage of their task and finish it
  with a tool, `stage_finish`, and a pull request that opens or is merged moves
  its task. Right click a task, a stage or the graph for what can be done there.
  Read the Jira or Linear issue of a task from its details, and give it a
  description, which its agent reads when it starts.
  Review the changes of a task from there too: closing the review, or sending
  it to the agent, leads back to the factory. Approve them there to move the
  task to the next stage; sending comments moves it back to its agent, and a
  message that asks for changes has the agent take it back. Double click a
  workflow to rename it, or a stage to edit it. In the settings of a stage, choose the agent
  that works there, with its model, effort and permission mode: it takes over
  when a task arrives, once the previous agent ends its turn. Type @ in the
  instruction of a stage to mention another one.
- The graph of a workflow starts with an input block: tasks written by hand, or
  made from the issues of Jira or Linear when they are connected. It tells how
  many of your issues are ready to start, and offers them, the most urgent
  first: click one to start it in the workflow at once.
- In the factory, the agent picks the project of a new task from what you write or
  from its issue. Choose the project yourself in the same place.
- Ask to change or improve a workflow in the message field of the factory. The agent tells what it changed, and Undo puts the
  workflow back. Choose its model and effort there, or the Plan mode to see the
  change before it applies, and dictate with the microphone.
- Questions asked to Claude Code outside a task, such as a change of workflow, the
  choice of a project or the triage of a review, use the default Claude account.
- Switch the factory between Graph and Chat: the chat shows the conversation with
  the agent of the chosen task, or what was said of the workflow without one.
- History, beside Graph, Chat and Stats, tells what happened to the tasks of every
  workflow, the last things first: moves, checks, who did it and with which agent.
  Filter it by task, agent or result, search it, the reports too, and turn its
  pages. Unfold a line for its report and the output of its checks. History, in
  the menu of a task, opens it on that task.
- Find your workflows again in the New workflow screen: your favorites, and those
  you changed lately. Closing a workflow keeps it there, to open it again as you
  left it. Mark one as a favorite with its star, or from the menu of its tab.
- Hold the tasks of a stage until the checks of their project pass, such as its
  tests. Set their command in the stage, for each project, or under Checks in the
  run settings of the project: it is the same one, and no agent can change it.
  What fails goes back to the agent. Mark the links that send the work back,
  which need no checks.
- Start a stage with a new conversation, for a review that does not judge its own
  work. The agents hand a report from a stage to the next, and work sent back
  resumes the conversation where it was done.
- Give a task that comes back to a stage too often to you, instead of letting
  the agents go round in circles.
- Test a task from a list of cases, when a stage of yours asks for it: an agent
  that did not do the work writes what to try by hand. Tick each case, or tell
  what happens instead with screenshots, and send the failing ones back to the
  agent. Work that comes back keeps the ticks its changes leave alone, and the
  graph shows how far you are.
- The graph of the factory and the panel beside it are two islands: drag one by
  the six dots at its top onto the other to swap them, and resize them from the
  space between.
  They look like the split panes of a terminal.
- The factory tells when a task stalls: its agent stopped, ended its turn
  without finishing its stage, could not get its instruction, or had its checks
  cut short when Overdrive closed. The task counts among those waiting for you,
  tells why in its details, and a button there has its agent go on. One held
  back while your usage is high goes on by itself once it drops, and an agent
  about to take over still does after a restart.
- Bring the latest base into the branch of a task before its checks, with an
  option of its stage, so two tasks that each pass do not break the base
  together. Conflicts go back to the agent.
- Stats, beside Graph and Chat in the factory: how long the tasks stay in each
  stage, how many are right the first time, and what a finished one costs. They
  count the tasks deleted since.
- Close a workflow of the factory with the cross of its tab or the middle click,
  as the tabs of the terminals, once confirmed.
- Share the workflows of the factory. Right click the tab of one to export it to a
  file, which a colleague imports from the New workflow screen.
  Connect a git repository there to find the workflows of your team beside the
  templates, read again each time the screen opens. What you add is a copy,
  yours to change; one whose agents ask no permission warns first.
- In the history, an expanded commit shows its whole message, author and
  hash, without cutting them. A click on one of its files shows what the
  commit changed in it.
- The right click menu of a commit merges it, or its branch, into the branch
  of the worktree, or rebases the branch onto it. Uncommitted changes are set
  aside meanwhile, and a merge or rebase that meets conflicts is undone.
- The cards of the sidebar show what each workspace weighs on disk, in MB or
  GB, dependencies included. Hide it in the settings, under Task cards.
- Opus 5.6 and Sonnet 5.6 are in the models to choose from, along with earlier
  ones still served, such as Opus 4.8, and their tokens are priced. The list
  goes by family, then from the newest generation to the oldest.
- Type to filter the models in the chat, and find one by its name, such as
  "opus 5.6", wherever a model is chosen.
- A click on a card of the pull request board opens its branch in Overdrive.
  When no worktree has it, a dialog offers to create one; when no project has
  the repository, it offers to clone it into a folder you choose, or to add a
  clone you already have, then takes you there. The button that opens the
  forge stays.
- The chat answers the plan of Claude Code as the terminal does: approve it
  and go on in auto mode, accepting edits, or approving them by hand, or tell
  the agent what to change.
- Experimental: Claude Code can run in its sandbox, on macOS and Linux. A
  Sandbox switch in its settings, off by default, keeps the commands it runs
  from writing outside the worktree, its git repository, temporary folders and
  package caches, and from reading your credentials. The agent does not start if
  the sandbox cannot; on Linux it needs `bubblewrap` and `socat`. Commands may
  listen on local ports, for development servers and tests. Its Read, Edit and
  Write tools are not confined.
- Experimental: the same switch works on Windows, where Claude Code has no
  sandbox: Overdrive confines the agent itself. Its tools and its commands write
  only to the worktree, its git repository, the configuration of Claude Code, a
  temporary folder and package caches. It limits neither what they read, your
  credentials included, nor the network, and every sandboxed agent may write to
  the folders of the others. The first start copies Git for Windows and can take
  a minute.
- A lock in the header of a Claude Code pane tells whether its agent runs in
  the sandbox. A click restarts that agent in or out of it, resuming its
  conversation; a resumed conversation keeps its choice. The lock shows once the
  Sandbox switch is on.
- The lock of the sandbox, in the header of a pane, is green when closed and red
  when open.
- The chat of an agent with permission modes, Claude Code or Codex, shows the
  one it runs in beside its model, and switches it: Auto, Plan, YOLO and so on.
  The agent restarts and resumes its conversation, which keeps the mode.
- On macOS, the icon in the Dock shows how many agents wait for your answer. It
  follows the Questions switch of the notification settings.
- A command starting with `!` that Claude Code proposes in the chat has a button
  that runs it, once the agent rests.
- Reorder the worktrees of a project: drag one in the sidebar, or use Move up
  and Move down in its menu. New worktrees come first.
- The blocks of code in the chat are coloured in their language. One that names
  none but starts with `!` or `$` is coloured as a shell command.
- A new SSH connection can be filled from the hosts of your shell history, read
  only when you ask.
- An SSH connection can sign in with a password, typed each time it is used or
  saved, in the Keychain on macOS and in a file only you can read elsewhere.
  Saving it is dangerous, as the settings warn: programs running under your
  account could read it. Agents never receive the password.
- An SSH connection can use a key with a passphrase, typed each time it is used
  or saved, in the Keychain on macOS and in a file only you can read elsewhere.
  Saving it is dangerous, as the settings warn. Agents never receive it.
- Bots can be a cat, an egg or a bunny: three soft shapes, two kinds of plain
  eyes and three colors join the choices of their face. The bots already made
  keep theirs.
- The Mermaid diagrams agents write are drawn in the chat, in the colours of the
  theme. Click one to enlarge it, or show its code with its button.
- The list of subagents in the chat tells the tokens each one used so far, and
  warns of those past a million. Point at the count for its detail.
- Choose the branch the changes of a task are compared with, from a menu with
  a search, under Against. It is the base branch of the project by default; each
  task keeps its choice, which its review follows.
- An agent its sandbox blocks can ask you to run a command outside it: allow it
  once, until the agent stops, or always for the project, or deny it. The
  request shows in the chat, the factory or over the window. The settings of
  the agent list what you allowed for good. Not on Windows yet.
- The status bar names the project and the task on screen, before its branch.
  Right-click the bar to hide it.
- A Files tab in the side panel shows the files of the worktree as a tree, with
  the letter of those changed and a filter. A click opens a file in a tab of
  the workspace, as the search does.
- Rest the pointer on a button to see its keyboard shortcut, as you set it in the
  settings, in a small popup beside the button.
- Shortcuts for the factory, ⌘⌥F (Ctrl+Alt+F on Windows and Linux), and for the
  views of the sidebar: ⌘⌥P for Projects, ⌘⌥B for Branches and ⌘⌥O for Bots. They
  work from the factory and the settings too, and can be changed in the settings.

- On macOS, the menu bar holds the commands of Overdrive: new agents, terminals
  and worktrees, projects, panels, the review and the run of a task, the panes,
  and help. It follows your shortcuts and your language, and greys out what
  cannot be done yet. The website, the release notes and the page to report an
  issue are in the command palette too.

### Changed

- On macOS, ⌘⌥→ and ⌘⌥← go to the next and previous pane, and ⌘⌥↓ and ⌘⌥↑ to the
  next and previous task. They replace ⌘] and ⌘[, and ⌘⇧] and ⌘⇧[, which French
  keyboards among others cannot type. In Arabic, ⌘⌥← goes to the next pane, on the
  left. Windows and Linux keep the brackets, with Ctrl, as Linux desktops take
  Ctrl+Alt+arrows. A shortcut you changed in the settings stays.
- The chat view is no longer marked as experimental in the settings.
- Only the tasks created from the factory, or added to it, show there and follow
  a workflow. Those in progress leave it with this update: choose Add to the
  factory in their menu in the sidebar to put them back. Tasks started by an
  agent stay out too, and closing a workflow keeps its tasks for when it opens
  again.
- A light runs around the mark of the tasks whose agent works, in the factory.
- The details of a task in the factory tell where it is, show what its agent last
  said, and have a field to answer it: a stopped agent starts again with your
  message. At the bottom, always in view, one button at most does what comes
  next, such as having the agent go on or opening the pull request, with a
  sentence that tells why, over Open the conversation. Click the title to rename
  the task. The rest, such as the folder of its worktree, is behind the `…`
  button, and the switch between Agent and You is gone. The message field under
  the graph is for the workflow, and for the tasks mentioned with @, no more for
  the chosen one.
- The menus of a project and of a bot conversation gather the groups and
  folders to move it to in a submenu, Move to group or Move to folder, instead
  of one entry for each.
- The dialog that cleans up old branches is easier to use. A branch shows once,
  whatever its copies: its box ticks them all, and the chip of each copy, local
  or on a remote, ticks that copy alone. Each project folds, and its header
  stays in view and counts the ticked branches. The filters tell how many
  branches they hold, and two links tick the merged branches or untick them
  all.
- The workflow Plan first has a stage for you, Your review, between the review of
  the agent and the end. Workflows made from it before do not change: add the
  stage there, or make the workflow again.

### Fixed

- On macOS 27, the page reacts to the pointer again: buttons light up under it,
  and the cursor changes over links, text fields and the edges of the panels.
- Next task and Previous task follow the order of the sidebar, in Projects and in
  Branches, and leave out the tasks it hides or filters out.
- On macOS, the shortcuts with Option work, such as ⌘⌥N for a new worktree, and the
  settings record the letter you press with Option, on AZERTY keyboards too.
- The shortcuts written on the search of the title bar and on the buttons New task,
  New terminal and New agent are those you set in the settings. New task showed
  the one of a new agent.
- In the factory, a task without a change on its branch says that there is
  nothing to test yet, instead of an error, and its cases are written once there
  is one. Nothing asks to review or to merge it meanwhile. Errors of the factory read as sentences, those kept before too, and
  Write the cases again shows that it tries, then when it failed.
- In French, a time past reads “il y a 4 min”, no more “-4 min”.
- Closing Overdrive while it creates a worktree no longer loses it. It waits for
  git to finish, up to 10 seconds, and its task keeps the worktree, where you can
  start the agent once Overdrive is open again.
- The handles that resize the panes, the panels and the lists show in the middle
  of their gap, no longer against one side. In Arabic, they are on the edge they
  resize and follow the pointer.
- The cleanups of old branches and of stale worktrees no longer open on their own
  over the setup of the first launch, nor until the next launch after it. At any
  other time they wait until no other dialog is open.
- The conversations of a bot show when their last message was written, and sort by
  the day they really began. Each start of the application dated them all anew.
- When the sandbox of Claude Code blocks a site, the chat and the factory show the
  question with its answers: always allow, allow for this session, or deny. They
  sent you to the terminal, or showed nothing.
- The Sessions tab lists the conversations of a workspace, each once, with its
  title, your last message and when it was last used. It listed every start of
  an agent, by date alone, even those in which nothing was said.
- An update downloads over a slow connection too: it was given up after thirty
  seconds, and now only once nothing arrives for that long.
- The number on the icon in the Dock leaves once you looked at the agent that
  asks, rather than only once you answered it. It comes back when it asks again.
- A code review can be sent to the agent of a task that was not opened since
  Overdrive started, and starts the agent again when it stopped.
- Overdrive sees again that Claude Code asks whether to trust a repository, now
  that it words the question differently: a message sent then no longer stops
  the agent.
- A folder added as a project before it became a git repository, by git init
  or a clone, loses its "no git" badge and gets worktrees.
- A command the agent started, then moved to the background when a message
  arrived, no longer shows in the chat as a "!" command of yours that runs: it
  joins the other commands the agent runs in the background.
- The description and comments of an issue show their headings, lists, tables,
  code and links, rather than the markup of Jira. The agent of the task reads
  them in Markdown too.
- A menu opened from a button low in the window, such as the model of the
  chat, stays against it while you filter its items.
- Deleting an old remote branch the remote already deleted, as GitHub does
  once a pull request is merged, no longer fails with "remote ref does not
  exist": the copy left by the last fetch goes instead.
- On Windows, no terminal window opens any more while Overdrive looks for the
  updates of the agents, as it does after its own update, or reads the sign-in
  of a Claude account.
- On Windows, an agent starts in the sandbox even when terminals left running by
  an update still belong to a version of Overdrive without it.
- On Windows, the first agent in the sandbox no longer stays on Starting for
  minutes: the package caches open while it runs, and may refuse downloads until
  then. The pane tells that the sandbox is being prepared.
- On Windows, opening a folder to the sandbox no longer lowers the programs it
  holds, such as the Go toolchain of the module cache, which then could not write
  outside the sandbox even when you ran them yourself. Programs lowered by
  0.34.0-dev stay so: `icacls <program> /setintegritylevel medium` restores one.
- On Windows, two Overdrive applications, such as an installed one and one in
  development, can prepare the sandbox at the same time.
- When an agent cannot start, the message tells why.
- Approving a plan from the chat goes on with it: the terminal no longer keeps
  asking.
- The chat shows the model a `/model` command switched to at once, not at the
  next turn.
- When the agent waits on a menu in its terminal, such as a plan to approve
  after a visit to the terminal or the switch of the model of a cached
  conversation, the chat shows its choices and answers in its place.
- Switching the mode of an agent, or its sandbox, keeps the model and effort
  it runs with, even right after a `/model` switch.
- An image opened from the chat shows whole, no longer cut by the pane around
  it.
- Deleting a branch together with its copy on a remote is reviewed as losing
  its commits, no longer as keeping them on another branch.
- What a bot may use without asking shows its name in the settings of an SSH
  connection, rather than an identifier.
- The Delete button of an SSH connection shows in the light theme.
- The conversations of a bot show when their last message was written; resuming
  them, as when Overdrive opens, no longer dates them all from that moment.
- Overdrive uses less of the processor: the usage alerts read only what was
  added to the transcripts of Claude Code, rather than all of them every few
  minutes, and the badge of an agent that waits for you no longer pulses.
- Notifications that arrive within the same moment keep their order in the
  history.
- On macOS and Linux, the notifications of the system leave once they are of no
  more use: when Overdrive comes to the front, when the agent has its answer,
  or after five seconds while Overdrive is in front.
- The chat of Claude Code shows a command run with `!` as soon as it starts,
  typed in the chat or in the terminal, rather than once it ends. Not on
  Windows.
- The meters of the limits keep the colour of their pace: it no longer falls
  back to that of the share used until the option is switched off and on.
- The changes of an update leave out those the development version you run
  already listed.
- Discarding the changes of a file can no longer discard every change of the
  worktree, delete the worktree, or delete what a symbolic link leads to.
- Saving a file from the review no longer writes through a symbolic link that
  leaves the worktree, nor over a change an agent made since the review loaded
  the file.
- The search in the files of a workspace tells when git cannot list them,
  instead of finding nothing.
- A bot that runs with another Claude account than the home one starts without
  asking whether to trust its folder. The chat of a bot no longer offers to
  answer in a terminal, which bots do not have.
- The question whether to trust a folder is answered from the chat.
- A workspace no longer shows an agent at work once the shell it was typed in
  closed.
- A folder added as a project loses its "no git" badge as soon as it becomes a
  git repository, rather than the next time the projects are read.
- In the factory, an agent no longer ends a task in a stage such as Done before
  its pull request is merged. Once the agent is done the task is yours, and the
  merge moves it to the end. You can still move it there yourself.
- A pull request merged while Jenkins or Sonar cannot be read moves its task in
  the factory, and so does one first read once merged when its task waits for it.
- Going to a task that waits for you, from the status bar or a notification,
  shows it in the sidebar: its project, group or branch unfolds, a filter that
  hides it is lifted, and the list scrolls to it. The branches you fold in the
  sidebar now stay folded between sessions.

### Security

- When the agent of a task runs in a sandbox, the checks of its stage in the
  factory run in one too: they write only where the agent may, read no credentials
  and reach local ports only, and the git steps around them run no hook. They do
  not run when that sandbox cannot start. A command you always allow outside the
  sandbox for the project also runs there as its checks, and the history of the
  task says so. Their temporary folder is out of the reach of agents, and a link
  does not open what it leads to: a package cache that is a link stays read only.
  The checks of Codex agents are not confined yet.
- An update installs only once its archive matches the checksum the release
  publishes; a release without one is not offered.
- Links in a terminal, the chat, a Markdown file or a plugin open only when
  they lead to a web page or an email: other schemes, which the system hands
  to whatever application claims them, are ignored.
- On Windows, dictation installs a pinned build of whisper.cpp, checked
  against its SHA-256, instead of the newest pre-release of the project.
- An agent in the sandbox can no longer open another folder to its next start
  by rewriting the git files of its worktree: the git folder it may write is
  the one git laid out for the worktree, which names it back.
- Reading a repository no longer runs the code an agent in the sandbox left in
  it. Git runs the hooks, filters, diff and merge drivers and file monitors a
  repository sets up, and Overdrive runs git outside the sandbox: having the
  changes of a task on screen was enough. Once an agent ran in the sandbox in a
  project, Overdrive reads its changes, history and files without running any of
  them. The edits inside submodules no longer show there, which the changes tell,
  and files that go through a filter, such as those of Git LFS, may show as
  modified. Nothing changes in the other projects.
- In the same projects, what changes the repository runs in the sandbox of the
  agents, with its hooks and filters, or does not run when the sandbox cannot
  start. A link an agent leaves in the git folder no longer leads git to your
  other files, and the temporary folder of git there is out of its reach. When a
  hook stops a commit, a push, a merge, a rebase, a pull or the change of a
  branch on its remote, read what it said and choose to go on without the hooks;
  giving up leaves the branch as it was. Fetches, pushes and signatures run
  outside, in a copy, with your own configuration of git: they refuse a setting
  of the repository that could run a program on the way to its remote, and sign
  only the commits you asked for. What would change `.claude/settings.json`,
  `.mcp.json` and the like is refused before it starts. The babysitter skips the
  hooks there, and so do new worktrees.
- Starting an agent, removing a task, copying its shared files and hiding the
  files of Overdrive from git no longer follow a link an agent in the sandbox
  left on the way. The context of a task, a handoff and the plugins of OpenCode,
  Pi and Kimi Code are written in the worktree or not at all.
- A link opens nothing to an agent in the sandbox. An agent could put one in place
  of a package cache, such as `~/.npm`, to open another folder to the next start:
  a cache that is a link now stays read only, which the agent is told. If you moved
  a cache to another disk yourself, the
  [documentation](docs/command-line.md#links-and-the-sandbox-of-an-agent) tells how
  to open it. No agent starts in a worktree that an agent in the sandbox could have
  made a link. On Windows, an agent in the sandbox does not start either when its
  worktree, the git folder or the folder of Claude Code is a link.
- An agent in the sandbox no longer leaves it by asking Overdrive to run something
  in its place. The application it starts with `app run` runs in a sandbox too: on
  macOS it reaches local ports only, and it reaches neither Docker nor your desktop.
  On Linux it keeps the network, and before Linux 6.12
  [your X server may stay in its reach](docs/command-line.md#running-the-application).
  The agent can ask you to let it run outside. The Run button shows you a command such an agent wrote
  before running it. Setting a worktree hook or a schedule, adding a project,
  creating a worktree with a setup script and starting an agent without a sandbox
  ask you first, with exactly what would run. Once an agent ran in a sandbox on
  this computer, these commands also ask when you type them yourself: see the
  [documentation](docs/command-line.md#what-overdrive-runs-for-an-agent-in-the-sandbox).
- An agent can no longer pass for another one by naming its task, and so use the
  commands and SSH connections you allowed to it. Overdrive knows each agent by a
  secret token it gets when it starts. Once an agent ran in a sandbox on this
  computer, the agents that were running during this update have to be started again
  before they can use what you allowed them. The
  [documentation](docs/command-line.md#access) tells where this is a real barrier.
- An agent no longer moves its task to any stage of the factory, such as past the
  merge of its pull request, by hiding who it is. `overdrive stage move` run by no
  known agent, so also when you type it in a terminal, asks you in the window of
  Overdrive, each time, with the task and the stage.

## [0.29.0] - 2026-12-19

### Added

- New agent chooses the Claude account Claude Code runs with when several are
  configured, starting on that of the project. With Claude Code as the only
  agent, it now opens to choose the account.
- The header of a Claude Code agent names the Claude account its session runs
  with, once a second account is configured.

### Removed

- The model of a conversation no longer changes: the button with a sparkle in
  the header of its pane, `task model` on the command line and the `--model`
  and `--effort` of `task resume` are gone. `task create`, `task start` and
  the `task_create` tool of the agents still take them for a new agent.

## [0.28.0] - 2026-12-19

### Added

- The settings of a bot are a screen with sections: Identity, Agent &
  model, Skills & tools, Triggers and Activity. A new bot still asks only its
  name, face and agent first.
- A bot has its own agent, model, effort and context profile, the MCP servers
  of the library it gets, with the tools it leaves out of each, and the tools
  of Overdrive it leaves out. Claude Code, Codex and OpenCode take HTTP servers
  and leave tools out; other agents get no server of the library, and the
  screens say so.
- Skills & tools, reached from the bots list: a library of MCP servers, local
  commands or HTTP addresses with their headers, imported from Claude Code and
  its accounts or added by hand. Each can be tested to list its tools, turned
  off, and given to every bot with a switch.
- A bot can have an image of its own, PNG, JPEG, WebP or GIF up to 2 MB, in
  place of its drawn face, which comes back when the image is removed.
- The soul.md of a bot can be edited in its settings, with Save and Cancel,
  beside Open in…. While the marks of its temperament stay, another
  temperament rewrites only that section.
- Bots can be pinned, under a Pinned label, and reordered by drag and drop in
  the list and in the compact sidebar, or with Move up and Move down in their
  menu.
- The conversations of a bot can be searched by title and by what was said,
  with an excerpt of each match, sorted by latest activity, creation date or
  title, pinned, and put in folders that can be renamed, folded, reordered and
  deleted, which never deletes their conversations.
- The conversation of an agent can go on with another model: the button with
  a sparkle in the header of its pane, or `task model` on the command line. A
  running agent restarts on it at once and resumes its conversation.
  `task create`, `task start`, `task resume` and the `task_create` tool of the
  agents take `--model` and `--effort` too.

### Changed

- The bots have a rounder, glossier face: a jelly body with a highlight, a
  darker rim and a soft shadow on the ground, glossy hats and things they hold,
  and they blink now and then. Every part, colour and motion saved in a bot
  draws as before.
- The drop-down lists open over their button when there is no room under it,
  and stay inside the window.

## [0.27.0] - 2026-12-19

### Added

- An agent can be turned off in its settings: it stays installed and its
  conversations still resume, but new tasks, new agents, transfers, reviews,
  bots and schedules no longer offer it, nor does Overdrive announce its
  updates.
- Claude accounts, such as a personal and a work subscription: add them in
  Settings → Agents, sign each in, and choose the account of each project.
  Each keeps its own sign-in, settings and conversations, in a folder of its
  own. One is the default account, that of the projects which chose none; any
  account can be removed but the last. A conversation goes on with the account
  it began with, and the Transfer button hands it over to another account.
  Without a second account, nothing changes.
- Settings → General chooses the update channel: Stable, as until now, or Dev,
  which also offers the development versions published ahead of the next one.
- Agents that work at the same time in the same folder are put in touch:
  Overdrive tells each what you asked the other and how to write to it, so they
  commit their own files only and warn each other. The header of each agent
  shows it is in sync with the other, a click goes there, and their messages
  show in the chat. See [Command line](docs/command-line.md).
- A setting hides the tool calls in the chat, which then shows what the agents
  say and what they do now. Turning it on warns first that the commands they
  run and the files they change no longer show.
- Plugins do more, each with its permission. They can declare settings, which
  you change in Settings → Plugins, show a page in the center of the window,
  opened from the title bar, and read a Jira issue with its parent. On Windows,
  they can also sign you in to a web application in a window of Overdrive and
  send requests there as you, without seeing its cookies. See
  [Plugins](docs/plugins.md).

### Changed

- With a single agent installed and turned on, New agent starts it at once,
  and the new task and transfer dialogs no longer ask which agent to use.
- Settings → Agents lists the built-in agents with their version and their
  update; a click opens the settings of one agent, such as its mode, its model
  and, for Claude Code, its Claude accounts. The search opens the agent of the
  setting it finds. The custom agents have a card of their own below.
- The messages Overdrive sends a bot on an event or a schedule show as a line
  from Overdrive, not as yours.
- A bot no longer reacts to Overdrive opening again within an hour, such as
  after an update, and plans the work of every day as a schedule.

### Fixed

- While an agent starts, or resumes after weighing the cost, its pane says it
  is starting instead of offering to start it, and an agent that stopped shows
  its buttons over the chat as well as over the terminal.
- OpenCode tells its latest version, read from its GitHub releases, and offers
  its update as the other agents do.
- A new version of Claude Code is announced as soon as it is out, read from
  the npm registry on the update channel set in Claude Code, rather than days
  later, once Claude Code noted it.
- Voice dictation no longer fails with "The request is not allowed" after
  WebKit refused the microphone once.
- Links and code inside bold or italic text show as such, and a long cell no
  longer squeezes the other columns of a table to a letter wide.

## [0.26.0] - 2026-12-18

### Added

- A plugin can start an agent in a new tab of a task, in its worktree, on a
  prompt, with `overdrive.tasks.startAgent` and the `tasks.create` permission.
  See [Plugins](docs/plugins.md).
- A task that could not check out its branch, because another worktree holds
  it, such as one left by another tool or a deleted task, offers to reopen
  that worktree, or the task working there, or to remove it, after telling what
  removing it would lose.

### Changed

- A bot shows at once when you switch to it, with the conversations read last
  time, and a spinner while they are read the first time. The chat shows one
  too while it reads a conversation.

### Fixed

- On macOS, a message sent from the chat while Claude Code asked whether to
  trust its folder answered "No, exit", which stopped the agent. The chat sees
  the question again and points to it in the terminal.
- A task a bot started showed as led by a nameless workspace: it names the
  bot, and a click shows it.

## [0.25.0] - 2026-12-17

### Added

- Ctrl+F, or Cmd+F on macOS, searches the conversation of a chat: the matches
  are highlighted, and Enter and Shift+Enter go from one to the next.
- The shells Claude Code runs in the background open from their pill in the
  chat, to read their whole command and follow what they print, and each can be
  stopped there. Stopping one needs macOS or Linux.
- Teams of agents: the agent that starts tasks, in its project or in others,
  leads them, and Overdrive writes to it each time one of them ends
  its turn. The agents wait for each other with signals, such as a generated
  client: the one that waits ends its turn and is written to once the signal is
  raised. The sidebar and the header of the agent show who leads and who is led,
  and a click goes from one to the other. See
  [Command line](docs/command-line.md).
- The chat folds the messages another agent, a bot or Overdrive sends to the
  agent into one line, apart from yours, that shows the whole message on a
  click.
- The review of a pull request can use another model and effort than the
  default ones. A resumed review keeps them, and the dialog leads to the
  default prompt of the reviews in the settings.

## [0.24.0] - 2026-12-17

### Added

- A Keyboard shortcuts page in the settings changes the shortcut of any
  command, or turns it off, such as to leave Ctrl+B to an agent in its
  terminal. The change stays on this computer and can be reset.
- A dot on the Bots tab of the sidebar tells, from the projects or the
  branches, that a bot asks something, finished or failed. Its color tells
  which, and it goes once you look at the bot.
- The chat shows the next message Claude Code suggests once it answered, faint
  in the empty field as in its terminal. Tab, or a click on the key, writes it
  there, to change or send.
- A click of the mouse wheel closes a tab of a workspace, or a run of the
  scripts panel that is not pinned.
- The changes of a file show with syntax colors, in the review of a task and in
  the changes to commit.
- A Markdown file opened in a tab shows as a preview or as its text, with a
  switch that remembers the choice. Links open the browser, another file of the
  workspace or a section of the page.
- A button copies a block of code of the chat to the clipboard.
- A plugin installed from a repository of github.com/on-overdrive shows as
  verified in the settings, as long as its files are unchanged.

### Changed

- A quieter interface: section labels are in sentence case instead of
  spaced capitals, no text is heavier than semibold, spacing follows a 4px
  grid, and short hints and messages end without a period.

### Fixed

- The files git ignores, such as a local configuration, are found in the Files
  tab of the command palette and after an @ in the chat. The folders it ignores
  whole, such as dependencies, stay out.
- The alerts of a limit that fills up and of a budget name the project of each
  task, as "main" may be the branch of any. In the window, they are larger,
  with one line for each conversation.
- A message sent from the chat to a resumed Claude Code conversation, in a
  folder it does not trust yet, no longer answers "No, exit" to its question,
  which stopped the agent. The chat points to the question in the terminal.

## [0.23.1] - 2026-12-17

### Fixed

- On Windows, Claude Code installed with npm did not start: "'ExitPlanMode…' is
  not recognized". The agents installed with npm are now started without the
  command prompt, which read their settings as commands.

## [0.23.0] - 2026-12-16

### Added

- The token usage settings show how much Claude reads from its prompt cache,
  and what sending conversations again cost: after the cache expired, after a
  change of model, or for another cause.
- The token usage settings show what each task used, and the average cost of a
  merged pull request. The conversations left behind by `/clear` and those of
  removed tasks count too.
- Scheduled tasks, bots, pull request reviews and the triage of changes can
  each have their own model and effort, in the settings of the agent. A
  conversation keeps them when it resumes, so its cache stays valid.
- Budgets, in Settings → Token savings: a run of a scheduled task or of a bot
  in the background stops, or warns, at the amount you choose, and a task you
  work on warns each time it spends its budget once more. Claude Code only.
- A button reads the Claude plan usage again, in its popover, which shows that
  it loads when it opens and when you switch between 5 hours and 7 days.
- The subagents of a chat show the model and the effort they run with, and each
  can be stopped without stopping its agent: it ends before its next action.
  Claude Code only.

### Fixed

- Reviewing the stale branches from the settings opens over the settings, no
  longer behind them, and Escape closes the review alone.
- Right after a limit of the Claude plan resets, its forecast no longer counts
  the share of the window that just ended as used in the new one.
- The kept branches of the stale branches settings no longer sit under a large
  empty space.
- The subagents running in the background show in the chat, even after the turn
  of their agent.
- An agent of Claude Code stopped by a usage limit, or by another error of the
  API, no longer shows as working: its turn shows as failed.
- The chart of the Claude plan usage no longer writes "now" over the time of
  the reset when it is close, and keeps its tooltip inside the popover.
- The collapsed sidebar lists the branches or the bots when that view is
  chosen, instead of always the projects.
- The Run tab and the tabs of scripts no longer come back empty when Overdrive
  opens again: they leave with their terminal. A run kept going by an update
  keeps its tab.

## [0.22.0] - 2026-12-16

### Added

- Hovering a message of the chat shows the date and time it was sent.
- The up arrow in an empty chat field takes back the messages queued for
  Claude Code, to edit them before they are sent, as in its terminal; an Edit
  button under them does the same.
- A notification warns when Claude Code uses its tokens fast enough to reach
  the 5-hour or weekly limit before the reset, and names the conversations
  responsible with their share. Settings → Notifications chooses the limits
  watched and whether to warn at the limit or from 90, 80 or 70% of it.
- Voice dictation can be turned off in Settings → Voice dictation: the chat
  then shows no microphone, and Overdrive neither records nor transcribes.
- The tab that runs the project shows a play icon, green while it runs.
- Animations: dialogs, the command palette and the settings rise in, menus
  unfold, messages pop up, new tasks and chat messages slide in, and buttons
  give under the click. Changing task, settings page, tab of the side panel or
  view of the sidebar fades the new one in, the side and scripts panels slide
  in, and switches slide to the chosen option. Settings → Appearance turns them
  on or off, or follows the system when it asks for less motion.
- An SSH connection can be tested before it is saved, and every connection at
  once with Test all, each marked connected or failed in the list. A failure
  says what to do, such as adding the key to the agent or accepting the key of
  the host.
- The cleanup of old branches lets you choose which branches are never
  deleted (release/*, hotfix/*, staging and production at first, as patterns
  or by name from the list), filter the list by name, message, author, merged
  or not, local or remote and project, and see what each branch would lose:
  merged, copied on another branch, or the only copy of its commits. Merged
  local branches go at once; anything else goes through a review that names
  what is lost. A deletion can be undone, from its message or from the
  settings, and a branch that got new commits since it was listed is not
  deleted.
- Settings > Appearance chooses the font of the interface and the monospace
  font of code and terminals, among a few common ones. Open terminals follow
  the change; a font missing from the computer falls back to the system's.
- The `overdrive` MCP server, now given to every Claude Code, Codex and
  OpenCode agent, lets it list your pull requests, read the status of a
  branch, list, create and talk to tasks, and run the project in its Run tab.
  `overdrive review board` and `overdrive review show` do the same from the
  command line. Settings > Token savings turns each of its tools off.
- In the chat of Claude Code, a message that starts with "!" runs as a shell
  command, as in its terminal: the command shows as sent, and what it printed
  shows as a Bash call.
- Ctrl+Shift+N finds a file of the workspace by its name, in a Files tab of the
  command palette, and opens it in the editor of Overdrive. New worktree moves
  to Ctrl+Alt+N.
- Overdrive tells when Claude Code or Codex has a new version, from what each
  one notes of its releases, and updates it in the scripts panel on request.
  Settings → Agents shows the version of each agent; OpenCode shows its version
  only.
- After a project is added, Overdrive offers to prepare its worktrees: the
  default agent writes the hook, or the hook of another project is copied. The
  offer can be turned off in Settings → Worktree hooks.

### Changed

- Settings → Scripts puts the option that opens the scripts panel above the
  scripts, as it applies to all of them; with no script, the page shows one
  card with a New script button.

### Fixed

- A shell command sent from the chat with a space after its "!" stayed on
  Sending… for good.
- The switch between the chat and the terminal of an agent covered the first
  message: it sits in the header of the pane now.
- A workspace with no terminal and no agent can run the project: its empty
  state has a Run the project button.
- A message sent from the chat in a folder new to Claude Code answered "No,
  exit" when it asked whether to trust the folder: the agent stopped and the
  message was lost. The chat now points to the question in the terminal, and
  keeps the message.
- A message an agent stopped without reading returns to the field of the chat.
- Opening Overdrive a second time, then closing it, left the agents of the first
  window unable to reach it: their tools, SSH included, answered that the
  application is not running. They reach it again within seconds.
- Opening Overdrive while it runs shows its window, rather than a second one
  that resumed the same agents again.

## [0.21.0] - 2026-12-15

### Added

- An empty group of projects says so, and takes the project dropped on it.
- Once a project runs, a card above its Run tab shows where it answers, such as
  http://localhost:4200/, to open in the browser or copy.
- Jump back in: after six hours away from Overdrive, open or not, a dialog
  offers the latest tasks with an agent; the ticked ones are opened and their
  agent resumed. Turn it on in the General settings.
- A worktree whose pull request was merged more than a day ago is marked stale
  in the sidebar, and a dialog offers to delete it with its branch. One that
  would lose uncommitted changes or commits is left unticked, and says why. The
  main workspace, main, master, develop and the base branch are never offered.
  "Delete the stale worktrees" in the command palette opens it again.
- Stale branches: local and remote branches without a commit for a while,
  from two weeks to six months, are offered for deletion, project by project.
  Only the merged ones are ticked at first; a remote one is deleted on its
  remote for everyone. Main, master, develop, the base branch and the
  branches of a worktree are never offered. Turn it on in the General settings.

### Fixed

- An agent's question asked while another task was shown went to its terminal
  instead of the chat; it now waits in the chat until the pane switches to its
  terminal. A subagent at work no longer hides that its agent waits for you.
- A project dropped in the gap between two cards of the sidebar went to the end
  of the list; it now lands where the line shows.
- Projects could not be dragged while the sidebar sorted them by name, activity
  or worktrees, without a word. Dropping one now goes back to your own order.
- The tabs of the side panel of a review no longer break over two lines when it
  is narrow: the others show their icon only.
- On Windows, "Show in the file manager" opened a window that stayed hidden, on
  the Documents folder for a worktree; it now shows the folder.
- The command palette left lines of the previous list painted below the
  matches until the window was redrawn.
- With the bots on, switching the sidebar back to the projects left the bot
  conversation on screen. The bots view now resumes the last bot, and the
  projects and branches views the last task.

## [0.20.0] - 2026-12-15

### Added

- After the setup of the first launch, an optional tour shows the basics on the
  interface itself: add a project, create a worktree, run the application,
  review the code and follow the pull requests. The real screens show a sample
  project for what is not there yet. Start it again with "Start the
  tour" in the command palette.
- A session can be transferred to an agent in another worktree of the project,
  from the same dialog. The new agent is told where the previous one worked and
  how to read its changes; those not committed stay in their worktree.
- In a split tab, a button puts a pane in full screen, over the others, and
  back. The others keep running under it.
- Kimi Code, the coding agent of Moonshot AI, is built in: choose its
  permission mode, model and flags in the settings, open its configuration
  files, and resume its last conversation. It starts with the context of the
  task; it takes no first instruction, so type yours once it is open.
- Sonar, on SonarQube Cloud or a SonarQube Server, joins the integrations.
  The quality gate of each branch shows with its builds, on its pull request
  when it has one, and a gate that fails or recovers is notified. The review
  lists the open issues of the branch: show their line, comment on them, or
  send them all to the agent. The project key is read from
  sonar-project.properties, build.gradle, pom.xml or package.json, or chosen
  in the settings.
- Clicking the branch of a project in the sidebar can open an agent instead of
  a terminal: turn it on in the Agents settings. It starts the default agent
  when none runs there, or resumes the one of the last launch.
- The font size of the interface and the terminals can be changed in the
  Appearance settings, or with Ctrl (Command on macOS) and = or -.
- F5 reads the pull requests again while their board is open.
- The setup of the first launch asks which server hosts your repositories
  before it shows how to connect it, and a new optional step connects Jira or
  Linear the same way.
- On Windows, the menu of new tabs opens a terminal as an administrator in the
  worktree, in a window of its own.
- The connection to Gitea tells which permissions its token needs.
- A new task on a Jira or Linear issue assigned to someone else says so, and asks
  before it creates the worktree.
- Group related projects, such as the services of one product, under a colored,
  pinnable card in the sidebar: drag a project onto a group or use *Move to* in
  its menu.
- Search the files of a workspace from the Search tab of the side panel
  (Ctrl+Shift+F), with case and regular expression toggles; ignored files are
  left out. A click on a line opens the file in a tab of the workspace, at that
  line, next to the terminals. Edit it there and save with Ctrl+S. When an
  agent changes the file, the tab reloads it, or asks first if you have
  unsaved edits.
- In the chat, typing / lists the commands and skills in alphabetical order,
  then the first five that match what follows, those whose name starts with
  it first. Once one is completed with Tab or Enter, its argument shows
  faintly after the cursor until something is typed. The skills and
  commands of the enabled Claude Code plugins are listed too, as
  superpowers:brainstorming.
- In the chat of Claude Code, /resume and /rewind open their choice in the chat
  instead of the terminal. /resume lists the other conversations of the
  worktree with their first message; /rewind lists your messages, then asks
  whether the code goes back with the conversation, and puts the message back
  in the field.

### Changed

- The integrations of the settings are grouped by theme: source control,
  continuous integration with Jenkins and Sonar, and issues with Jira and
  Linear. Each service has its tab, with a green dot once connected, and the
  menu tells how many work on each page. The projects of Jenkins and Sonar show
  once these are connected.

### Fixed

- On Windows, the bots on Claude Code never answered: it waited, out of sight, to
  be told that their folder is trusted.
- The chat no longer shows the report of a subagent as a message of yours: it
  is in the call that started the subagent, a click away. A message from
  another agent shows as a notice.
- The branch view of the sidebar did not show which workspaces run their
  project.
- Typing / in the chat missed most of the skills of Claude Code: its own, and
  those of plugins and of claude.ai. They are listed once the agent has
  received a first message. A personal or project skill goes by the name of
  its folder, as in the terminal.
- A chat beside a terminal left the keyboard in the terminal when its pane took
  the focus: its message field now takes it.
- On Windows, a worktree could not be deleted while a program worked in its
  folder, even once empty: the branch and the task now go, and the empty folder
  follows once the program lets go of it. When files are in use, the dialog says
  which and offers to try again.
- On Windows, stopping a process that takes an administrator failed with an
  unreadable message: the listening ports now offer to stop it as one.
- The chat stayed empty when another Overdrive, such as a development build, had
  started the same agent since: it now follows the agent running in its terminal.
- The window could not be moved while a dialog was open, such as the setup of
  the first launch.
- On Windows, the setup offered a folder again, and added it twice, when its path
  was written with another case, such as c:/ and C:/.
- In the Changes and Commit tabs and the diff view, the name and buttons of a
  file scrolled away with its diff: they now stay at the top until the next file
  takes their place.

## [0.19.0] - 2026-12-13

### Added

- The token usage settings show your activity over the last year, a square for
  each day, the busier the stronger: your commits and their lines, the pull
  requests you opened and the sessions of your agents, with your active days
  and your streaks. Overdrive keeps the totals of each day, even once the
  branches and the transcripts they come from are gone. The first reading goes
  back a year; sessions only go back as far as their transcripts.
- One time range applies to the whole token usage page: 7, 30 or 90 days, 12
  months or all time. It is remembered.
- The task cards show how many of their agents are in each status, so a
  question no longer hides the agents still at work.
- Choose what the task cards show, in the appearance settings, with a preview
  of the card: the branch, the agent, the pull request and its builds, the
  linked projects, the prompt cache, the running project, the subagents, the
  background commands and the statuses.
- Two more notification sounds: Success and Warning.

### Changed

- The card of a project folder also shows its subagents and whether the project
  runs.
- The token usage settings show the tokens per active day, in place of those of
  the last 30 days.

### Fixed

- The recurring jobs of a bot and its reactions continue their previous
  conversation instead of opening one each time.
- The side panel closes while you talk to a bot, and cannot be opened there.

## [0.18.0] - 2026-12-13

### Added

- The status bar shows a phone while the focused agent is Claude Code, lit
  once its remote control is on. A click turns remote control on, then opens
  the session on claude.ai.
- A right click on the status bar chooses what it shows.
- The settings have a search field, also under `Ctrl+F` or `Cmd+F`: it finds
  each setting by its name or description, and shows where it is.
- Asked to run the application, agents start it in the Run tab of their
  workspace, where you see it too, and read its output while it keeps running:
  `overdrive app run`, `app logs` and `app stop`. The tab opens behind the one
  on screen. The command becomes the run command of the project, unless you
  set one yourself. The agents already running learn it once resumed.
- Bots look after the agents of your tasks: they list them, read what they
  say, wait for them, write to them, interrupt, stop and resume them, and check,
  restore and delete worktrees. An agent told something learns which bot wrote
  it. Permissions and questions stay yours to answer. From the command line:
  `overdrive task agents`, `read`, `wait`, `send` and `interrupt`, and
  `overdrive worktree status`, `restore` and `delete`.
- Bots have a temperament: cheerful, curious, grumpy, smug, shy, dreamy,
  deadpan or zany. It shows in their lids, brows, gaze, posture and mouth,
  whatever their parts, and in a gesture when the pointer reaches them. The
  bots you have take one from their name; choose another in their appearance.
  Their eyes are larger, they stand on feet, and there are uneven eyes and a
  fang to choose from.
- The temperament of a bot also gives it a voice, in a part of its `soul.md`
  that changes with it. The rest of the file wins where the two disagree.
- Bots improve their `soul.md` from what you tell them, and say what they
  changed. They are told to take this from your own messages only.
- Bots wear hats (cap, top hat, cowboy, detective, wizard, crown) and glasses
  (round, square, sunglasses, monocle), and hold a magnifying glass, a mug or a
  wrench, all at once if you like.

### Changed

- The automatic merge calls its choice to merge without a review "No approval",
  in the settings and on the review card.
- The conversations of a bot show the face it makes in each, its state and the
  whole width of its title, by day and in the color of the bot. Drag the edge
  of the list to resize it; a double click puts it back.
- The settings of a bot show its `soul.md` without editing it: open it in your
  editor from there.

### Fixed

- The cup of the status bar stays in line with the other items once it steams.

## [0.17.0] - 2026-12-12

### Added

- GitLab, on gitlab.com or a self-managed site, connected in the settings with
  a token or through the login of `glab`: the merge request and the pipeline
  of a branch, opening a merge request, the pull request board, babysitting
  and automatic merges. GitLab projects decide between merge commits and a
  linear history, so merging with a rebase needs fast-forward merges there.
- The token usage settings break the tokens of a period down by project,
  conversation and tool, beside the models.
- The chat sends a message to Claude Code now, without waiting for the turn
  to end: `Ctrl+X` then `S`, `Ctrl+Enter`, or the link under a queued message.
  A running command goes on in the background; an answer being written stops.
- The changes to commit can show as a tree of folders, with the same switch as
  the changes of a task and the review. A folder can be staged, unstaged or
  discarded whole.
- Bots move as they work, in a way chosen for each: they look around, type on
  a laptop, think, turn a gear, hop, dance or stay still.
- The bots and their conversations show a spinner at work, a question mark
  when they wait for an answer and a check once finished, like the tasks.

### Changed

- An ended conversation of a bot goes on by writing to it, without resuming
  it first.
- The settings of a bot are sorted in pages, and its face has one of its own.
- The sound of a notification is chosen beside its switch, rather than in a
  second list.

### Fixed

- The time left before a usage limit of Claude takes into account the agents
  at work, the size of their context, their model and their effort, and the
  answers of the subagents. It could announce minutes for a limit about to be
  reached.
- The questions and permission requests of an agent went to its terminal
  rather than to the chat once the window had been hidden for a while.
- A pasted message showed twice in the chat, the second as still being sent.
- Deleting a worktree warned about losing commits that a squash or a rebase
  had merged already.

## [0.16.0] - 2026-12-11

### Added

- Bots, an experiment to turn on in Settings → General: agents with a
  personality, kept in their `soul.md`, a memory and a face drawn from parts,
  that live in their own folder outside git. Each bot holds several
  conversations, shown as a chat of what is said, without the tools; each is
  named from how it started, and can be renamed or deleted with the
  scheduled tasks the bot created in it.
- Bots act in Overdrive through its command line: they plan scheduled tasks
  that wake them, write to each other, and tell the user something with a
  notification. They can react when Overdrive opens or the computer wakes;
  such a conversation runs in the background and goes away silently unless
  the bot has something to tell.
- The settings of a bot show what wakes it, every action it took, and the
  tokens it used with their cost at the API prices.
- The changes of a task and the files of the review can show as a tree of
  folders, one switch for both, and every folder folds at once.
- The window asking before a costly resume tells how much of the 5-hour and
  weekly limits of Claude resuming would use, next to how much is used. The
  price of a percent is learnt from the history of the limits and the
  answers of Claude Code on this computer.
- The chat shows the shells an agent left running in the background, and the
  sidebar marks the tasks that have one.
- The context meter of the chat offers to clear the conversation beside
  compacting it, and the chat shows while a conversation is compacted.

### Changed

- The notifications of background tasks show as notices in the chat rather
  than as messages of the user.
- The sidebar remembers which projects are folded.
- A finished task reads "Task finished" rather than "Turn finished".
- Collapsing every file of the changes no longer flips on its own as the
  agent changes more files.

### Fixed

- A message sent with images in the chat showed twice for a moment.
- The chat sent the user to the terminal when the agent ended its turn on a
  question, which the chat answers.
- An agent working outside git was told it worked on a branch.

## [0.15.0] - 2026-12-11

### Added

- Plugins can run code (manifest `apiVersion` 2): a background script and
  panels in the side panel, in sandboxed frames that reach the application
  only through `window.overdrive`. From there they add status bar items and
  commands, show notifications, keep values, read projects and tasks, create
  tasks, run commands and send requests.
- Plugins have permissions. A new plugin, or an update asking for more, does
  nothing until it is reviewed in Settings → Plugins, where each permission is
  allowed, denied or asked each time. Running commands, creating tasks and
  reaching the network ask by default, showing exactly what the plugin wants
  to do.
- Token savings, in the settings: resuming a conversation whose cache
  expired, or a large one, resumes, asks first or starts a new session, which
  then gets a digest of the previous conversation taken from its transcript.
  Agents compact at a chosen share of their context, the MCP tools of
  Overdrive can be left out of the agents, and scheduled tasks and the
  babysitter wait while a usage limit of Claude is nearly used up.
- The review marks files as viewed, remembers its analyses, shows a unified
  diff, and its columns can be resized and folded.
- The tabs of the side panel can be reordered and hidden.
- The chat mentions the files and folders dropped on the message box, and
  completes @ mentions outside the worktree, such as `../` and `~/`.
- The projects and branches switch shows icons.

### Changed

- A message or command sent in the chat shows at once, until the transcript
  holds it.

### Fixed

- The branch line of the source control stays on one row, and the pull
  request action has a row of its own.
- Dictation on Windows downloads whisper.cpp from the newest release that
  carries the build.

### Security

- The bindings of the application refuse calls that do not come from its own
  page, so that a plugin frame cannot reach them.
- A plugin frame may only load pages of the application, and one that
  navigates away is cut off, so plugin code cannot send data out without the
  network permission.

## [0.14.0] - 2026-12-09

### Added

- Ctrl+Tab and Ctrl+Shift+Tab go to the next and previous open tab, across
  the workspaces and the projects, in the order of the sidebar. On macOS too,
  Control rather than Command.
- The review shows every file one under the other with "All files"; each
  file is only read and drawn once it comes near the screen. Ctrl+F searches
  the file.
- A sound can be chosen for each kind of notification: passing and failing
  builds, changes on pull requests, automatic merges, failing scripts and SSH
  requests. Until one is chosen, each keeps the sound it played.
- Token usage, in the settings: every token Claude Code used on this
  computer, day by day or month by month, what it would cost at the API
  prices and the share of each model. Overdrive keeps the total of each day,
  so the history outlives the transcripts Claude Code deletes after a month.
- A scheduled task can run every 1, 2, 3, 4, 6, 8 or 12 hours, from a time
  of the day.
- The palette has tabs for the tasks, the commands, the scripts and the SSH
  connections; Tab goes from one to the next, and each tab counts its
  matches. Cmd/Ctrl+Shift+K opens it on the scripts.
- Cmd/Ctrl+J shows or hides the scripts panel.

### Changed

- A message written in the chat stays there when another tab or project
  shows, its images too.
- The comment box of the review was redesigned, the Review button has an
  icon, and showing another project closes the review.
- The free answer to a question of the agent, and the language list of
  dictation, follow the theme.
- The title bar keeps the pull requests, the side panel, shown only with a
  project open, and the settings. The scripts and the SSH sessions start from
  the palette, the appearance changes in the settings, and the bell of the
  notifications moved to the status bar, next to the cup.
- The scheduled tasks are managed in the settings, under Automation.
- The status bar no longer shows the model and the effort of the agent.
- A review comment is written under its line, in the code, rather than in
  the side panel; the analysis and the comments fold to a strip of icons
  while they are empty.
- In the chat, the context meter sits in the message box.
- The header of the changes has more room.

### Fixed

- Saving a file in the review marked the whole file as changed.
- The chat showed the tables of the agent's answers as raw text, and its
  nested lists flat.
- A command that opens a screen of the agent, such as /resume, /config or
  /model without a model, seemed to do nothing in the chat: the pane now
  shows the terminal for it.
- The cup of the status bar sat too low while the computer could sleep.

## [0.13.0] - 2026-12-09

### Added

- A review of the task's changes, from the Changes tab, the palette or
  Cmd/Ctrl+Shift+R: each file side by side, the base on the left and the
  worktree on the right, with syntax colours. Edit the right side and save
  with Cmd/Ctrl+S, or revert a block to the base. Click a line number, or a
  selection, to comment; "Send the review" gives every comment to the agent
  in one message, with the lines it is about.
- An AI analysis of the changes, on demand in the review: the default agent
  reads them without touching anything, sums them up, sorts the files from
  critical to trivial and points at the lines worth a look. Each point opens
  its line or becomes a comment in one click.
- A click on the context gauge compacts the agent's conversation, once
  confirmed.

### Changed

- The context gauge tells how much is left before Claude Code compacts the
  conversation, 400K tokens by default on models with a window of 1M, rather
  than the window of the model.
- The subagents of the chat show only while one is running.
- The stop button left the tab bar; the palette still stops the agent.

### Fixed

- Images pasted in a message showed as their path in the chat; they show as
  images.
- The summaries Claude Code writes when it compacts a conversation showed in
  the chat.
- The text of the chat could not be selected and copied.

## [0.12.1] - 2026-12-08

### Added

- A compact sidebar: the button at the top of the sidebar, Cmd/Ctrl+Shift+B
  or the palette folds it to a column of project avatars, with a tile and its
  status for each worktree. Hovering a project shows its workspaces on a card
  with their full rows.

## [0.12.0] - 2026-12-08

### Added

- Voice dictation in the chat: the microphone button records, and a Whisper
  model transcribes on this computer, nothing leaves it. Settings → General
  installs whisper.cpp (with Homebrew on macOS, the official build on
  Windows), downloads a model, from Tiny to Large turbo, and sets the language
  you speak.
- The chat answers Claude Code's questions, with their options or your own
  words, its permission requests, showing the command or the diff, and its
  plans to approve. "Answer in the terminal" hands any of them back to the
  terminal, which still asks when the chat is not shown.
- Paste an image in the chat's composer: it shows as a thumbnail, opens whole
  and is attached to the message. The images you sent show above your
  messages.
- Messages sent while the agent works show as queued until it takes them.

### Fixed

- Messages Claude Code took in the middle of a turn were missing from the
  chat.
- A paste in the chat's composer went to the hidden terminal when its pane
  took the focus.

## [0.11.1] - 2026-12-08

### Added

- The chat's composer completes what you type: a / at the start lists the
  agent's commands, with the custom commands and skills of the project and
  your own; an @ lists the files and folders of the worktree. The arrows move
  through the list, Enter or Tab picks, and a folder goes on with its files.

## [0.11.0] - 2026-12-08

### Added

- An experimental chat view, turned on in Settings → General: Claude Code
  and Codex show as a chat read from their transcript, with their replies,
  folded reasoning and each tool call with its diff or output. The agent
  keeps running in its terminal, one click away, and a banner says when it
  asks something there.
- The chat's composer mentions files with @, shows the model and the effort,
  and switches both for Claude Code. It stops the agent's turn while it works.
- A subagent explorer in the chat lists the subagents Claude Code started,
  running or done, with their prompt and their result.

### Changed

- Models show by the names people use, such as Opus 5.5 for claude-opus-5-5
  or GPT-5 Codex for gpt-5-codex, in the status bar and the chat.

## [0.10.0] - 2026-12-08

### Added

- Linear: connect a workspace with a personal API key in Settings → Linear,
  then start a task from a Linear issue, by its identifier, its link or a
  search of your open issues. The agent reads the issue, its description and
  its latest comments, as it does a Jira one. With both trackers connected,
  the keys of the Linear teams go to Linear and the others to Jira.
- Pi joins Claude Code, Codex and OpenCode as a built-in agent, with its own
  mark: it starts with the task context, reports when it works, waits or
  finishes, and resumes its session.
- Your own notification sounds: each sound menu imports an MP3, WAV, OGG,
  M4A, AAC or FLAC file, which can then be played or deleted.
- A switch for each kind of notification: questions, finished turns, agent
  failures, SSH requests, failed scripts, builds, pull requests and automatic
  merges. A kind turned off is neither shown, nor played, nor kept under the
  bell.
- Plugins change the interface: they add stylesheets, status bar items and
  command palette entries, which open a web page or run a command of the
  application. Plugins still run no code.
- Settings → Plugins installs a plugin from a git repository, with an
  optional branch or tag, updates it and uninstalls any plugin.

### Changed

- The issue field of a new task, its picker and the issue preview serve
  every connected tracker, and name the one an issue comes from.

## [0.9.0] - 2026-12-08

### Added

- A bell in the title bar keeps the history of the notifications, read or
  not, with the count of those unread: a click on one goes to its task, its
  script or its pull request. Looking at a task reads its notifications.
- Automatic merge: turned on from the review card of a task, it merges the
  pull request on GitHub or Gitea once it meets the rules of the settings:
  the number of approvals of the latest commit, passing checks, no change
  requested and no conflict, with the merge method and whether to delete the
  branch. The card tells what still holds the merge back.
- The sidebar shows when the run command of a workspace runs, and a
  notification tells when it fails.
- A notification tells when a CI build of a task ends, with a link to it.
- The sidebar counts the subagents at work in each task, from the hooks of
  Claude Code.
- The status bar shows icons next to the branch and the ports.

### Changed

- The time left on the prompt cache shows on each worktree in the sidebar,
  compact, rather than on the project.

### Fixed

- On Windows, the agents stopped when the application quit no longer come
  back failed at the next launch, nor raise notifications. An agent that
  failed before quitting starts again idle.
- Opening a panel from the title bar no longer shifts it.
- The status bar items line up in the middle of the bar under the sidebar.

## [0.8.1] - 2026-12-06

### Added

- The scripts menu lists the SSH connections after the scripts and opens a
  session on one, with a search field and filters to keep only one kind.
- The options of Claude Code, Codex and OpenCode list the files of the
  user's own configuration, such as `CLAUDE.md`, `settings.json` or
  `config.toml`, and open them in the chosen editor, creating a missing one
  first.
- The usage popover tells what the tokens of the window would have cost
  through the API, by model, cache and speed, and says when some models have
  no known price. The limit meters read their pace from the same projection.
- When the run command, a saved script or the worktree hooks fail, the pane
  offers to ask the default agent for a fix from the script, its exit code
  and the end of its output, ready to take and run again.

### Fixed

- On macOS, full screen no longer pushes the workspace off the screen, leaving
  only the title bar at the bottom.
- A project folder shows the status of an agent started by hand in one of its
  shells, where the sidebar showed no sign of it.
- The buttons drawn over a finished terminal can be clicked.

## [0.8.0] - 2026-12-05

### Added

- Getting started: on a first launch, a dialog chooses the theme, offers as
  projects the folders where Claude Code, Codex and OpenCode already worked,
  the recent git repositories ticked, then the default agent and the
  connection to GitHub or Gitea. Their sessions can come along, in the
  history of each project, ready to resume. The language follows the
  computer. The command palette opens it again.
- Stay awake: a steaming cup in the corner of the status bar keeps the
  computer awake while agents work, the screen free to turn off. It can put
  the computer to sleep two minutes after every agent is done, and in low
  power turn the screen off, lock the session and calm the interface. On
  macOS, Windows and Linux.
- The prompt of Review with Claude can be written in the settings: the brief
  of the review, with placeholders such as `{number}` or `{baseBranch}`, and
  the first instruction of the agent.
- An option of the general settings colors the five hour and seven day
  meters green, orange or red, by whether the limit holds at the pace so far.
- `OVERDRIVE_DATA_DIRECTORY` runs the application on the data of another
  folder, such as a fresh one to try a first launch.

### Changed

- The assistants of the run command and of the worktree hook are a single Ask
  button with a spinner, asking a request of their own; it unfolds to ask
  something specific.

### Fixed

- Programs asking the terminal for its colors, such as Wails or Task, no
  longer leave `^[]11;rgb:…` in the shell: the answer comes at once.

## [0.7.1] - 2026-12-05

### Changed

- Review with Claude, on the pull requests board, opens a dialog to choose
  the agent, edit the review context it reads, a brief describing the pull
  request, its checks, conflicts and comments and how to read its discussion
  and changes, and start the review at once, checked by default. A branch
  already open in a workspace is reviewed from its pushed state, on a
  `review/pr-<number>` branch, where the review used to fail.

### Fixed

- Saving an SSH connection works again: it failed every time with "could not
  parse argument #0".
- On Windows, a double click on a free part of the title bar maximises or
  restores the window.

## [0.7.0] - 2026-12-05

### Added

- A Run button next to the split and transfer buttons of each pane runs the
  project of the workspace, such as a Spring Boot, Node.js or Go server, in a
  Run tab of its worktree, and stops it while it runs. Each project keeps its
  own run command, in a login shell or an interpreter of the scripts. The
  first run asks for it, proposing one guessed from the project's files
  (Maven and Gradle with their wrappers, the package manager of a Node.js
  lock file, Go, Rust, Django, Rails, Docker Compose), and the default agent
  can write it after reading the repository. A right click on the button or
  the command palette changes it.
- The projects of the sidebar can be filtered by name or folder, shown all,
  active, with worktrees or pinned, and sorted in your order, by name, by
  recent activity or by number of worktrees. Pinned projects stay first and
  the choices are kept between sessions.
- SSH connections: saved in a new settings section with their host, user,
  port, key file and a description, agents may run commands on them, copy
  files to or from their worktree and forward ports. Each request waits in a
  card above the status bar until you deny it or allow it once, for the
  task or for every task of the project; grants are listed and revocable.
  Overdrive runs the system ssh, so your configuration, keys and agent
  apply, and tunnels listen on the loopback interface only, close with their
  task and are listed in the status bar.
- `overdrive ssh` commands and an `overdrive mcp` server give these SSH
  actions to agents; Claude Code, Codex and OpenCode start with the server
  once a connection exists.
- A Connect button opens a terminal connected to an SSH host, where you can
  type a password or a passphrase; the key file has a file picker, and
  pasting an `ssh` command fills the fields of a connection.
- The review panel previews a changed image before and after, against the
  base branch, instead of showing "Binary file".

### Fixed

- The items of the status bar line up with the panes above them and keep
  away from the window edges.
- Downloading a file over SSH into a folder that does not exist yet creates
  the folder.

## [0.6.1] - 2026-12-04

### Changed

- The sidebar shows a mark for each build server of a branch, GitHub checks
  and Jenkins apart, each with its own icon and coloured by its state, a
  running one pulsing; it used to merge them into one mark. The project
  folder row shows them too.

### Fixed

- Overdrive no longer keeps the processor busy, more so the longer it runs:
  each terminal pane asked for the state of its terminal over and over, about
  a thousand times a second with a few panes open, where it now asks once.
- The items of the status bar line up: the branch, the model, the effort and
  the plan usage meter sit centred at the height of its buttons.
- An agent no longer stays shown as working once it went silent for a
  minute, as after Claude Code compacts the conversation while idle, or
  after a restart in the middle of a turn: a working agent keeps redrawing
  its progress, so its silence means the turn ended unreported.

## [0.6.0] - 2026-12-04

### Added

- Linked tasks across projects: when a change needs another project, such as
  a library the API uses, the agent starts a task there through the command
  line, on the branch of its own task, and the sidebar shows both as one
  change. Agents are told how in the context of their task; a switch in the
  general settings turns it off.
- Pull request babysitting, for GitHub and Gitea: a switch in the review card
  of a task checks its pull request every few minutes, 5 by default, set in
  the Git servers settings. When the base branch moved, Overdrive rebases the
  branch and pushes it with a lease, only when the worktree holds no
  uncommitted work and sits at the commit pushed, so neither unpushed commits
  nor commits pushed from elsewhere are touched. It asks the task's agent to
  resolve the conflicts of a rebase that stops, to fix the checks failing on
  the latest commit and to weigh each new review comment, automated reviews
  included. Instructions are typed at the agent's prompt once it has been
  idle for a minute, never while it works, and a stopped agent is resumed
  first. Babysitting stops once the pull request is merged or closed.

### Changed

- A task whose title starts with a Jira key, or whose branch holds one, such
  as `feature/WEB-42-fix-login`, briefs its agent with the issue, its
  description and latest comments, whatever created it: the new task dialog,
  an opened branch, a pull request or the command line.
- An agent asking a question shows a filled badge with a question mark and a
  soft pulse, easier to spot than the thin outlined mark.

### Fixed

- A task created from a Jira issue right after picking it no longer gives its
  agent the bare issue key instead of the issue itself.
- The 5h and 7d shares of the status bar no longer flip back to an older
  value when an idle Claude Code session reports what it last read.
- In a narrow panel, the buttons of the pull request form go under the draft
  switch instead of running past its edge.
- In a narrow sidebar, the "no git" chip of a project stays on one line and
  the project name is cut short instead; it now has the shape and height of
  the prompt cache chip next to it.

## [0.5.15] - 2026-12-01

### Fixed

- The forecast of the Claude plan limits no longer warns of a limit reached
  in minutes when several Claude Code sessions run: an idle one keeps
  reporting the share it last read, which no longer counts as usage nor
  takes the shown share back.
- The reset time of the Claude plan no longer reads "Resets at" twice.

## [0.5.14] - 2026-12-01

### Added

- Clicking the Jira issue of a task, at the top right, previews it in place:
  its status, type, priority, assignee and labels, its description and all
  its comments, with a button to open it in Jira.

### Fixed

- A new task never gets the worktree folder of another task, even when that
  folder is gone for a while, and deleting a task whose worktree another
  task uses leaves the worktree to it.

## [0.5.13] - 2026-12-01

### Fixed

- On Windows, the terminals and agents keep running through an update
  instead of stopping with the application, and an agent whose program ends
  is seen as ended.
- Deleting a task on Windows stops its terminals first, so the worktree
  folder they work in can go, and a deletion that stopped halfway, leaving
  the folder behind, can be finished: the message tells what git refused
  instead of mentioning uncommitted changes.

## [0.5.12] - 2026-12-01

### Fixed

- A branch with an open pull request shows and restarts the Jenkins build of
  the pull request, such as PR-199, which Jenkins builds instead of the
  branch, rather than failing after too many redirects.

## [0.5.11] - 2026-12-01

### Added

- A task whose worktree was removed by another tool says so, and a button
  checks its branch out again at the same place, so its terminals and agents
  find their folder.

### Fixed

- The changes panel shows a readable message instead of raw JSON when the
  changes cannot be read.

## [0.5.10] - 2026-12-01

### Added

- The commit tab previews a changed image, before and after, side by side.

### Fixed

- The forecast of the Claude plan limits no longer takes a share that falls
  back a point, from rounding, for a reset that used the whole share at once.
- The forecast places the usage made while Overdrive saw no sample when it
  really happened: along the Claude Code sessions of this computer, run by
  Overdrive or not, or spread over the pause when it came from claude.ai or
  another computer, instead of a sudden burst that announced the limit too
  early.

## [0.5.9] - 2026-12-01

### Added

- The listening ports: every process listening on a TCP port, searchable by
  port or name, and a button to stop the one holding a port. It opens from
  the command palette or the status bar. On Windows, the processes it
  started stop with it.

## [0.5.8] - 2026-12-01

### Changed

- The scripts panel sits on its own rounded surface, like the other panels.

### Fixed

- Worktrees of repositories with deep paths, such as Java projects, are
  created on Windows: git no longer stops at 260 characters.
- A worktree that cannot be created tells why, with the message of git.

## [0.5.7] - 2026-11-30

### Added

- Jenkins finds the job of each project on its own: the one named like the
  repository, in a folder named like its owner when several are. A job typed
  by hand still wins.
- Jenkins can be turned off for a project, which then shows no build.
- A Jenkins server named by `JENKINS_URL`, `JENKINS_USER_ID` and
  `JENKINS_API_TOKEN` connects in one click.
- Updates can wait before they are offered: right away, a day, three days or
  a week. The newest release old enough is offered meanwhile.
- The branch menu of the Commit tab has a search field; the arrows and Enter
  choose a branch.

### Changed

- The usage forecast follows how you work: the recent pace, which fades into
  the usual pace of each hour of the day, learnt from the history. A pause
  slows it down, and nights count little. The chart draws the expected curve.
- The command palette and the scripts menu list the scripts run most recently
  first.
- The script editor is easier to read: the interpreter sits above the code,
  the assistant under it, and how the script runs is grouped in one card.
- The update settings have their own card, which tells where the check
  stands.
- New accent colors, the logo in the title bar, and a quieter splitter: a
  small grip shows on hover only.
- The script and worktree hook menus offer only the installed interpreters.

### Fixed

- A task no longer stays failed once seen when one of its agents failed while
  another kept working.
- The badges of the status bar are centered vertically.

## [0.5.6] - 2026-11-30

### Added

- Each worktree hook, for all projects or one, runs in the interpreter of
  your choice: Bash, Git Bash, PowerShell, Command Prompt, Python, Node.js…
  or the default shell as before. The assistant writes the hook for that
  interpreter. The setup script of `overdrive.yaml` keeps the default shell.

## [0.5.5] - 2026-11-30

### Added

- An image pasted in a terminal, such as a screenshot, is saved to a
  temporary file whose path is typed there, which Claude Code attaches.
- Ctrl+Shift+C and Ctrl+Shift+V copy and paste in the terminals of Windows
  and Linux.

### Fixed

- On Windows, Ctrl+V pastes in the terminals instead of typing ^V, and Ctrl+C
  copies the selection when there is one, else interrupts as before.
- The links an agent writes as hyperlinks open in the browser instead of the
  window of overdrive.

## [0.5.4] - 2026-11-30

### Added

- The tabs of the scripts panel can be dragged to another place, and pinned
  from their right-click menu: a pinned tab comes first and has no close
  button.

### Changed

- On Windows, the title bar of overdrive replaces the white one of the
  system, with its own minimise, maximise and close buttons.
- Running a script again keeps its tab in place.

### Fixed

- A click on the branch name of the Commit tab opens the list of branches.

## [0.5.3] - 2026-11-30

### Added

- A click on the branch name of the Commit tab lists the local and remote
  branches to switch to; a remote branch gets a local copy that follows it.
  A branch open in another worktree is greyed out.

### Changed

- The review card shows only when a connected forge hosts the repository or a
  Jenkins job follows it: a repository on GitHub, with GitHub not connected,
  no longer asks to connect it.

## [0.5.2] - 2026-11-30

### Added

- The new terminal menu lists the shells installed on the computer: Windows
  PowerShell, PowerShell, Command Prompt, Git Bash and WSL on Windows, Bash,
  Zsh and Fish elsewhere. A tab keeps its shell when overdrive restarts, and a
  split pane opens the shell of the pane it splits.
- Each tab of the scripts panel has a button to close it.
- The scripts panel can be resized by dragging its top edge; a double click
  restores its height.

## [0.5.1] - 2026-11-30

### Changed

- The script editor labels the folder a script runs in.

### Fixed

- On Windows, the Terminal tab opens a shell again.
- On Windows, console windows no longer flash over the interface while
  Claude Code refreshes its status line.

## [0.5.0] - 2026-11-29

### Added

- On macOS, terminals, agents and scripts keep running when overdrive
  restarts into an update, and the new version shows them again
  with their recent output. This applies to the updates that follow this
  version: updating to it still waits for the running sessions.

### Changed

- When the sessions can survive it, the restart into an update no longer
  waits for them, only for a task being created. On Windows it waits for them
  as before.
- The prompt cache badge turns from green to orange to red as the cache
  expires.

### Fixed

- Switching tabs no longer types text such as `]11;rgb:1818/1818/1b1b` into a
  terminal.

## [0.4.0] - 2026-11-29

### Added

- An assistant in the Scripts and Worktree hooks settings: describe what you
  need and the default agent (Claude Code, Codex or OpenCode) proposes the
  script, which you choose to use or not. For the hook of a project, it reads
  the repository.
- A finished turn shows a green check, and an agent that asks something a
  question mark: a question or a plan to approve in Claude Code, or a reply
  of Claude Code or Codex ending with a question.
- A sound of your choice for a question, a finished turn and a failure, in
  the notification settings: four bundled sounds, the system one or none.
- The notification settings tell when the system blocks notifications, open
  its settings and send a test.
- Files and images dropped on a terminal are typed there as paths, which
  Claude Code attaches.
- The status bar shows the model of the focused Claude Code agent and its
  reasoning effort.

### Changed

- The check of a finished task stays while you look at it, and is cleared
  once you move to another task.
- The status of a task and of an agent tab is on the right.

### Fixed

- The reminder Claude Code sends after a while no longer marks a finished
  task as waiting for you.
- Looking at a task that asks something or failed removes it from the count
  of tasks that need you.

## [0.3.1] - 2026-11-29

### Fixed

- The macOS window buttons no longer cover the name in the title bar of
  released versions.

## [0.3.0] - 2026-11-29

### Added

- Transfer the work of a session to another agent, from the header of an agent
  pane or the session history: the previous agent stops, and the new one gets
  your notes and, for Claude Code and Codex, the previous conversation.
- The README in French, Spanish, Chinese and Arabic.

### Changed

- New application icon, and a dot in the accent colour in the name of the
  title bar.
- Right-clicking the title bar no longer opens the macOS toolbar menu (macOS
  15 and later).
- The web view menu, with "Reload", only shows on text fields and selected
  text, in development builds too.
- Scrollbars are hidden throughout the application.
- The filters of the pull request board and the default agent use the
  drop-down lists of the application instead of those of the system.

## [0.2.0] - 2026-11-28

### Added

- Scheduled tasks, from the clock in the title bar or the command palette:
  once, every day or on chosen weekdays, overdrive creates a worktree from
  the base branch and gives the agent your prompt. It runs only while the
  application is open; a missed run happens once when it is back. Custom
  agents can be scheduled when their command has `{prompt}`.
- A command line for agents and scripts, `overdrive help`: add projects,
  create worktrees and tasks, start and stop agents, manage scheduled tasks
  and worktree hooks while the application runs.

### Changed

- A new application icon.
- A working agent shows a spinner instead of a flashing dot.
- The time left on a prompt cache shows only from 55 minutes down.
- A click beside a dialog no longer closes it; Escape and the close button
  do. Ctrl+S, or Command+S, saves dialogs and settings forms.

### Fixed

- Agents resume on launch, when the option is on, even after the application
  was killed or crashed, as when a development build restarts it.

## [0.1.0] - 2026-11-28

### Added

- The pull request board reads GitHub too, from a saved token or the login
  of the GitHub CLI, next to Gitea: each card shows its forge, and a filter
  keeps one forge when both are connected. The checks of each pull request
  name the failing ones and open their page, and a notification tells when
  the checks of your pull requests fail or pass again.

### Changed

- The agents of the "New agent" dialog show their icon.
- "Build again" has a play icon, no longer the one of "Read again".

### Fixed

- The warm prompt cache follows each agent Overdrive runs, by its Claude
  Code session, instead of the latest conversation in the folder, which
  could be a session started outside Overdrive. Each agent pane shows its
  own flame, and the project lists its warm agents in a tooltip. Errors
  Claude Code writes itself and subagent requests no longer count as
  requests.
- Jenkins: a job can be given as copied from its address, with its "job/"
  parts, or as the whole address. The status of a branch with a "/" is read
  from the list of its pipeline, which avoids a redirect loop on some
  servers. The link to create a token opens the security page of the user,
  and an unreachable server says why.
- Long branch names no longer wrap the entries of context menus.

## [0.0.1] - 2026-11-28

### Added

- Tasks that run Claude Code, Codex, OpenCode or any command line agent in
  its own git worktree and real terminal, with split panes and tabs to drag
  around.
- Review and commit from the side panel: the diff against the base branch,
  staging by file or hunk, the commit graph, pull, push and periodic fetches.
- Pull requests and builds of each branch, from GitHub, Gitea and Jenkins, and
  tasks started from a Jira issue, given in its own optional field.
- A Gitea pull request board: the pull requests you wrote and the ones you
  review, sorted by what they need, with their reviewers, checks, conflicts,
  latest feedback and a mark when Claude reviewed them. Open a branch or
  start a Claude review from a card.
- Background checks of the pull requests at a chosen interval, with desktop
  notifications for new review requests, new feedback, commits after your
  review, failing checks and conflicts. The board can be turned off.
- A flame on each project while a Claude Code prompt cache is still warm,
  with the minutes left before it goes cold.
- The default agent of new tasks, chosen in the settings.
- Context profiles, worktree hooks, scripts, "Open in" for the installed
  editors and a forecast of the Claude plan limits.
- Light and dark themes, plugins, and an interface in English, French,
  Spanish, Chinese and Arabic.
- Installers for macOS, Linux and Windows, and updates from within the
  application that never interrupt a running session.

[Unreleased]: https://github.com/on-overdrive/overdrive/compare/v0.29.0...HEAD
[0.29.0]: https://github.com/on-overdrive/overdrive/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/on-overdrive/overdrive/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/on-overdrive/overdrive/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/on-overdrive/overdrive/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/on-overdrive/overdrive/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/on-overdrive/overdrive/compare/v0.23.1...v0.24.0
[0.23.1]: https://github.com/on-overdrive/overdrive/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/on-overdrive/overdrive/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/on-overdrive/overdrive/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/on-overdrive/overdrive/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/on-overdrive/overdrive/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/on-overdrive/overdrive/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/on-overdrive/overdrive/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/on-overdrive/overdrive/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/on-overdrive/overdrive/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/on-overdrive/overdrive/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/on-overdrive/overdrive/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/on-overdrive/overdrive/compare/v0.12.1...v0.13.0
[0.12.1]: https://github.com/on-overdrive/overdrive/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/on-overdrive/overdrive/compare/v0.11.1...v0.12.0
[0.11.1]: https://github.com/on-overdrive/overdrive/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/on-overdrive/overdrive/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/on-overdrive/overdrive/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/on-overdrive/overdrive/compare/v0.8.1...v0.9.0
[0.8.1]: https://github.com/on-overdrive/overdrive/compare/v0.8.0...v0.8.1
[0.8.0]: https://github.com/on-overdrive/overdrive/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/on-overdrive/overdrive/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/on-overdrive/overdrive/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/on-overdrive/overdrive/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/on-overdrive/overdrive/compare/v0.5.15...v0.6.0
[0.5.15]: https://github.com/on-overdrive/overdrive/compare/v0.5.14...v0.5.15
[0.5.14]: https://github.com/on-overdrive/overdrive/compare/v0.5.13...v0.5.14
[0.5.13]: https://github.com/on-overdrive/overdrive/compare/v0.5.12...v0.5.13
[0.5.12]: https://github.com/on-overdrive/overdrive/compare/v0.5.11...v0.5.12
[0.5.11]: https://github.com/on-overdrive/overdrive/compare/v0.5.10...v0.5.11
[0.5.10]: https://github.com/on-overdrive/overdrive/compare/v0.5.9...v0.5.10
[0.5.9]: https://github.com/on-overdrive/overdrive/compare/v0.5.8...v0.5.9
[0.5.8]: https://github.com/on-overdrive/overdrive/compare/v0.5.7...v0.5.8
[0.5.7]: https://github.com/on-overdrive/overdrive/compare/v0.5.6...v0.5.7
[0.5.6]: https://github.com/on-overdrive/overdrive/compare/v0.5.5...v0.5.6
[0.5.5]: https://github.com/on-overdrive/overdrive/compare/v0.5.4...v0.5.5
[0.5.4]: https://github.com/on-overdrive/overdrive/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/on-overdrive/overdrive/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/on-overdrive/overdrive/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/on-overdrive/overdrive/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/on-overdrive/overdrive/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/on-overdrive/overdrive/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/on-overdrive/overdrive/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/on-overdrive/overdrive/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/on-overdrive/overdrive/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/on-overdrive/overdrive/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/on-overdrive/overdrive/releases/tag/v0.0.1
