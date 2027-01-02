# Sharing the workflows of the factory

A workflow, with its stages, the instructions and agents of these stages and
the links between them and where its tasks come from, can leave the computer it was made on.

## As a file

Right click the tab of a workflow to export it to a JSON file. A colleague imports it from the *New workflow*
screen, behind the **+** beside the tabs. The file holds no task, project or
account.

## From a git repository

Commit these files to a git repository, under any name and in any folder, then
connect the repository from the *New workflow* screen: its workflows show
beside the templates. Its other files are ignored.

- git uses your own credentials and SSH keys, so a private repository works.
- Overdrive reads the default branch each time the screen opens, and never
  writes to the repository: a change goes through your usual review.
- Adding a workflow makes a copy. Later changes in the repository do not reach
  the copies: add the workflow again to get them.

## Trust

The agents of a workflow follow its instructions by themselves. Add only
workflows whose author you trust. Overdrive warns before adding one with a
stage whose agent asks no permission; read the instructions of the others in
the settings of their stages, which open once the workflow is added.

## The format

```json
{
  "overdriveWorkflow": 1,
  "name": "Simple",
  "icon": "code",
  "stages": [
    {
      "id": "build",
      "name": "Implementation",
      "icon": "code",
      "owner": "agent",
      "entry": "created",
      "final": false,
      "instruction": "Do what was asked, then open the pull request.",
      "agent": { "providerIdentifier": "", "model": "", "effort": "", "mode": "" },
      "x": 30,
      "y": 40
    }
  ],
  "links": [],
  "input": { "source": "manual", "x": 30, "y": -140 }
}
```

`overdriveWorkflow` is the version of the format: 2 when a stage has a guard,
which older versions of Overdrive refuse rather than ignore. The guards of a
stage are `checks` and `freshSession`, `true` or left out, and `maximumRounds`, a
number. It is 3 when a stage has `latestBase`, `true` or left out. A file never holds the command of the checks. `owner` is `agent` or
`human`, and `entry` is `manual`, `created`, `pullRequestOpened` or
`pullRequestMerged`. `input`, which may be left out, tells where the tasks come
from: `manual`, `jira` or `linear`, the last two with the connection of each user.

## Starting from your issues

With Jira or Linear as its input, a workflow offers the issues assigned to you
that nobody started: the *To Do* category of Jira, and the *unstarted* states of
Linear, without its backlog and triage. A click creates the task on its own
branch, with the agent of the first stage. The project is on *Auto*: the default
agent picks it from the issue, the README of the projects and their last tasks,
and asks you to choose when it cannot tell. Another choice is kept for the workflow. Search to start
any other issue. An issue already in the factory shows its task instead.

## Asking for a change

The message field under the graph changes the workflow: ask for a stage, for
clearer instructions, or just to improve it. Mention tasks with `@` to write to
their agents instead; the details of a task have a field for its own. The default agent, Claude Code, Codex or OpenCode,
gets the workflow, not your code. The change applies at once and *Undo* puts the
workflow back. A stage that would work without asking for permission needs your
agreement first.

Under the message, choose the model and the effort of the agent for these
requests, and the mode: *Auto* changes the workflow at once, *Plan* proposes the
change for you to apply, discard or discuss further. The microphone dictates.

## Reading the conversations

*Graph*, *Chat*, *Stats* and *History*, at the top, switch what shows. The chat holds the
conversation with the agent of the chosen task, and without one what was said of
the workflow, kept on this computer. A menu goes from one to another. After a
message sent from the graph, *See the conversation* leads to the answer.

## The tasks of the factory

The factory shows the tasks created from it: from the input of the graph, from
the menu of a stage or from an issue. Other tasks, those an agent starts with
`task_create` included, follow no workflow: their agent is told of no stage, and
their pull request moves nothing.

*Add to the factory*, in the menu of a task in the sidebar, puts it in a
workflow, in the stage its pull request leads to. *Remove from the factory*, in
the menu of a task there or in the sidebar, takes it out. Neither changes its
worktree, its branch or its conversation.

## Before a task moves on

A stage of an agent has four guards, in its settings. All are off until you
turn them on; the templates come with them.

- **The checks must pass** holds a task in its stage until the checks of its
  project pass. Their command belongs to the project, not to the workflow: set
  it under the switch, such as `npm test`, for each project with tasks in the
  workflow. *Another project…* adds one whose tasks are still to come, and a
  project without a command says *None: nothing is checked*. It is the command
  under *Checks* in the run settings of the project, which *Run settings* opens:
  every workflow uses it, it is saved at once, and *Cancel* in the editing of the
  workflow does not undo it. It runs in your login shell, or in PowerShell on
  Windows, whose older versions do not know `&&`. Only you can change it, not the agents. When the agent finishes
  the stage, Overdrive runs the command in the worktree: the task moves on once
  it succeeds, else the agent gets the end of the output and the task stays.
  Checks stop after 15 minutes. When the files change while they run, their
  result does not count: have git ignore what they write. Without a command,
  tasks move on and their history says *Not checked*. When you delete the next
  stage while they run, the task stays and its agent chooses another one.

  A stage that returns work, such as a review that finds failing tests, has to
  let it go without the checks: mark the stage it returns to with *Sends the
  work back, without the checks*, under *Next stages*. A task you move yourself
  is not checked either.
- **Bring in the latest base first** merges the base of the branch into it when
  the agent finishes the stage, before the checks: two tasks can each pass theirs
  and still break the base together. The base is where the pull request goes, else
  the branch chosen under *Against* in the changes, else the one the task started
  from, else that of the project. Overdrive fetches it, or uses the last copy it
  has when the remote cannot be reached, and the history says so. A merge that
  meets conflicts is undone, and the agent gets the files to resolve; it is also
  asked to commit first when it left changes. When the pull request is known to be
  open but its target cannot be read, nothing is merged. Once the checks pass, the
  merge is pushed if the branch was wholly pushed before, and never by force;
  checks that fail first only put that off. It works without a command for the
  checks too.
- **Start with a new conversation** gives the stage an agent that has not seen
  the work being done, for a review that judges it afresh. It knows the report
  of the stage before, which the agent then has to give. The stages without this
  option share one conversation: work sent back resumes where it was done.
- **Your turn after** stops agents that go round in circles. Once a task came to
  the stage, or failed its checks there, more times than that, it stays there and
  waits for you. Moving it or giving it back to its agent starts the count again.

When the agent of the task runs in a sandbox set by Overdrive, the checks run in
one too, since they run what the agent wrote:

- They write only to the worktree, its git repository, the package caches and a
  temporary folder of their own. They cannot change the hooks or the
  configuration of git, nor the settings of agents in the worktree.
- On macOS and Linux, they read neither your credentials nor the data of
  Overdrive, and reach local ports only: no other network, and no Docker. Linux
  needs `bubblewrap`, as the sandbox of Claude Code does. On Windows, as for the
  agent, the sandbox limits neither what they read nor the network.
- The git steps around them, which bring in the latest base and push it, run no
  git hook.
- Links do not widen the sandbox: the checks do not run when the worktree itself
  has become one. A package cache that is a link, such as an `~/.npm` moved to
  another disk, stays read only for them, as [for their
  agent](command-line.md#links-and-the-sandbox-of-an-agent).
- Their temporary folder is in one of Overdrive, where agents in a sandbox cannot
  write: `~/Library/overdrive/temporary` on macOS, and `temporary` in the folder
  of its data on the other systems or when `OVERDRIVE_DATA_DIRECTORY` names
  another one. Do not put that one where your agents may write.

Two things are left open. On Linux, the sandbox follows a link put in the instant
between the moment Overdrive looks at a folder and the one the sandbox opens it,
by a program that may replace that folder. On Windows, the same holds, and every
sandboxed agent may write to the temporary folder of the checks once it is open:
there, the sandbox guards against mistakes, not against a hostile program.

When that sandbox cannot start, the checks do not run, the task stays and its
agent is told why. Checks that need the network or Docker fail in the sandbox,
and their output names the way out: the agent asks to run that exact command
outside, from the root of the worktree, and you answer *Always for this project*.
The checks then run outside the sandbox too, and the history of the task says so,
until you revoke it in the settings of the agent or change the command. The
checks of an agent that runs without a sandbox run as before. So do those of a
Codex agent for now, whose sandbox is its own: they are not confined yet.

The end has a guard of its own. A final stage entered *When the pull request is
merged*, as *Done* in the templates, takes from an agent only the tasks whose
pull request Overdrive knows to be merged. When an agent finishes the stage
before it sooner, the task stays there and becomes yours: merge the pull request,
and the task moves to the end by itself, or ask for changes, which takes it back
to its agent. You can still move it to the end yourself, as you need to when its
project has no pull requests. Final stages entered another way ask for no merge.
Overdrive reads the pull requests every two minutes while its window shows.

The details of a task tell where it is, then what its agent last said, with a
field to answer it. An agent that stopped gets the message when it starts again.
What you write stays with its task until the agent has it. Enter sends, and
Shift and Enter start a new line. When a stage waits for you, the cases to test or the report of the agent show
there. A permission and a question with choices have their own buttons.

What to do next stays at the bottom while the rest scrolls: a sentence tells why,
over a button such as *Have the agent go on*, *Open pull request #12 on GitHub*
or *Send the failing cases to Implementation*. Under it, *Open the conversation*
leaves the factory for the agent of the task, in its worktree.

A branch without a change has nothing to review nor to merge: the sentence says
so, and the button, no longer the main one, moves the task on all the same. *Review
the changes* is greyed in the menu until there is something to see.

Overdrive reads the messages of Claude Code and Codex. For the others, the
details tell the state of the task, and *Open the conversation* leads to their
terminal. Kimi Code only takes messages there, as do custom commands while they run.

Click the title to rename the task. The rest is behind the `…` button: the
description, the review, the branch and the folder of the worktree, the other
stages and workflows, giving the task to its agent or taking it, and removing it.

## The cases you test

**List the cases to test**, in the settings of a stage of yours, has an agent
write what to try by hand when a task arrives there. It is off in the workflows
you had; the templates come with it where you look at the work before the end.

- The writer is the default agent, or that of the task when the default one
  cannot answer alone. It did not do the work: it runs apart, in the worktree, and
  changes nothing. It gets what you first asked, the report of the agent, as a
  claim, and the changes of the branch. It waits for the agent at work to end its
  turn. A change with nothing to try by hand gets no case, and it says why.
- A branch without a change has nothing to test yet, and the list says so. The
  cases are written once it has one: at the end of a turn of its agent, or when
  you come back to the task or to Overdrive after changing it yourself.
- When the cases cannot be written, the list tells why and when. *Write the cases
  again* tries again.
- Tick a case that passes. For one that fails, press the flag at the end of its
  line, tell what happens instead and paste or add screenshots, up to 10 MB each.
  The flag turns red: click it again to take the failure back. Add, change
  and remove cases: yours are never changed by an agent, and one you remove does
  not come back. No agent can tick a case.
- *Send the failing cases* gives the task back to the stage of its agent, with
  those cases, your notes and the files of the screenshots, which it can open. A
  message that sends the work back from elsewhere takes them along too.
- When the work comes back changed, every case is to check again, but those that
  passed and that the writer says the changes leave alone: they stay ticked,
  marked *Checked before the last changes*. Without its answer, all are to check
  again.
- The graph shows how many cases you checked on the mark of the task, in red when
  one fails. Moving on with cases left stays possible: the menu tells how many.

The list stays when the view or Overdrive closes, and goes with the task, as do
its screenshots. They are kept in the data folder of Overdrive, not in the
worktree.

## When a task stalls

A task in a stage of an agent shows as *Stalled*, and counts among those waiting
for you, when its agent:

- stopped, or ended its turn without finishing the stage, for a minute, or 20
  minutes while commands it started still run in the background;
- could not get the instruction of the stage;
- waited for checks that Overdrive cut short when it closed.

Its details tell why, over a button that gives the agent what it was not told, or
reminds it of its stage. A message you write to the agent from the factory takes
it along too. An agent that leads other tasks at work, or that asks
you something, does not stall.

While automatic work is held back because your usage is high, the task shows as
*Paused until usage drops*. It goes on by itself then, if its agent still runs:
Overdrive never starts again an agent you stopped, or that ended with Overdrive.

## The stats of a workflow

*Stats*, at the top, tells how the workflow on screen did over 7 days, 30 days
or since the start:

- the tasks that reached the end, how many never came back to a stage nor failed
  a check, and the median time they took;
- for each stage, the tasks there now and how long the oldest has been there, how
  long the others stayed, the rounds of a task, and how often the checks passed
  the first time. The stage that took the most time in all is marked.

The times count the waits too, such as those for you. Under five tasks, a count
shows rather than a share. The average cost is that of Claude Code alone, at the
API prices, for the finished tasks whose cost is known. Deleted tasks still
count: their stages and times are kept, not their reports nor the output of their
checks.

## The history of the tasks

*History*, at the top, tells what happened to the tasks of every workflow, the
last things first: when, to which task, what, by whom, and the agent the task had.
What repeats in a row is one line, with a count. Two changes of hands that undo
each other do not show.

- Filter it by task, by agent or by result: checks that passed, failures, and
  checks cut short. A failure is a check that fails or changes files, a
  base branch that cannot be merged in, or a task that came back too often.
- Unfold a line for the exact time of each event, the report of the agent, the
  files in conflict and the output of the checks.
- Search for a task, a project, an event, a stage, an agent or a text of the
  reports. What shows is found as it shows, in your language, without regard to
  case and accents; `%`, `_` and quotes are plain characters. The times, the
  output of the checks and the files in conflict are not searched. A line found by
  what its agent said is marked *Found in the report*. Escape clears the search.
- The filters and the search go together, and apply to the whole history. Past 50
  lines, it comes in pages. What repeats counts once, on a page that holds it
  whole. What happens while you read shows on the first page; the others stay as
  they were when you opened it.
- Click a task to show it beside. *History*, in its menu, keeps only its events.

The message field waits under the other pages, with what you wrote in it.

Each event records its agent since this page exists. An older one tells it only
when it kept the conversation of that agent, and says *Not known* otherwise. The
events of a deleted task stay, without its title, its reports nor the output of its
checks, and go when its workflow is deleted too.

## Finding a workflow again

The *New workflow* screen shows your favorites, then the workflows you changed
lately. Closing a workflow, with the cross of its tab, the middle click or its
right click menu, takes it out of the factory with its tasks but keeps it there,
to open it again as you left it, tasks included. One you neither changed nor
marked as a favorite, and that has no task, is forgotten: start again from its
template.
