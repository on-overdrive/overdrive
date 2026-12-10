// The panel of Task pulse: the tasks with the state of their agent, and the
// changes of the selected one, counted with git, which the user allows.

const list = document.getElementById("tasks");
const selectedSection = document.getElementById("selected");
const output = document.getElementById("output");
let selected = null;

async function showTasks() {
  const tasks = (await overdrive.tasks.list()) ?? [];
  list.replaceChildren(
    ...tasks.map((task) => {
      const item = document.createElement("li");
      const title = document.createElement("span");
      title.textContent = task.title;
      const status = document.createElement("span");
      status.className = `status ${task.status}`;
      status.textContent = task.status;
      item.append(title, status);
      return item;
    }),
  );
}

function showSelected(task) {
  selected = task;
  selectedSection.hidden = !task || !task.worktreePath;
  document.getElementById("selected-title").textContent = task
    ? task.title
    : "";
  output.textContent = "";
}

async function countChanges() {
  output.textContent = "Waiting for your permission…";
  try {
    const result = await overdrive.process.run(
      "git",
      ["diff", "--shortstat", "HEAD"],
      {
        directory: selected.worktreePath,
        timeoutSeconds: 20,
      },
    );
    output.textContent =
      result.standardOutput.trim() ||
      result.standardError.trim() ||
      "No change.";
  } catch (error) {
    output.textContent = error.message;
  }
}

document.getElementById("refresh").addEventListener("click", showTasks);
document.getElementById("changes").addEventListener("click", countChanges);
overdrive.on("task.statusChanged", showTasks);
overdrive.on("task.selected", showSelected);

overdrive.ready().then(async () => {
  await showTasks();
  showSelected(await overdrive.tasks.selected());
});
