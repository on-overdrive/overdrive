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

`overdriveWorkflow` is the version of the format. `owner` is `agent` or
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

With no task chosen, the message field under the graph changes the workflow: ask
for a stage, for clearer instructions, or just to improve it. Write `@factory` to
do so while a task is chosen. The default agent, Claude Code, Codex or OpenCode,
gets the workflow, not your code. The change applies at once and *Undo* puts the
workflow back. A stage that would work without asking for permission needs your
agreement first.

Under the message, choose the model and the effort of the agent for these
requests, and the mode: *Auto* changes the workflow at once, *Plan* proposes the
change for you to apply, discard or discuss further. The microphone dictates.

## Reading the conversations

*Graph* and *Chat*, at the top, switch what shows. The chat holds the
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

## Finding a workflow again

The *New workflow* screen shows your favorites, then the workflows you changed
lately. Closing a workflow, from the menu of its tab, takes it out of the
factory with its tasks but keeps it there, to open it again as you left it, tasks
included. One you neither
changed nor marked as a favorite is forgotten: start again from its template.
