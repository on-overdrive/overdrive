// The background script of Task pulse. It runs in a sandbox with
// window.overdrive as its only way into the application.

const ATTENTION_STATUSES = new Set(["waitingForInput", "completed", "failed"]);

let tasks = [];

function countByStatus() {
  const counts = { running: 0, waiting: 0 };
  for (const task of tasks) {
    if (task.status === "running") counts.running++;
    if (task.status === "waitingForInput") counts.waiting++;
  }
  return counts;
}

function summary() {
  const counts = countByStatus();
  return `${counts.running} running, ${counts.waiting} waiting, ${tasks.length} in all`;
}

async function showPulse() {
  const counts = countByStatus();
  await overdrive.statusBar.set("pulse", {
    title:
      counts.waiting > 0
        ? `${counts.running} at work · ${counts.waiting} waiting`
        : `${counts.running} at work`,
    tooltip: summary(),
    icon: "gauge",
    onClick: () => overdrive.panels.open("overview").catch(() => undefined),
  });
}

async function load() {
  tasks = (await overdrive.tasks.list()) ?? [];
  await showPulse();
}

overdrive.on("task.statusChanged", async (event) => {
  await load();
  if (ATTENTION_STATUSES.has(event.status) && event.previous === "running") {
    const verb =
      event.status === "waitingForInput" ? "waits for you" : event.status;
    await overdrive.notifications.show(`${event.title} ${verb}.`);
  }
});

overdrive.commands.register("summary", () => {
  overdrive.notifications.show(summary());
});

overdrive
  .ready()
  .then(load)
  .catch((error) => console.error("Task pulse:", error.message));
