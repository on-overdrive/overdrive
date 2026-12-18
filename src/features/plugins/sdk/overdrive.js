// The API of overdrive plugins. A plugin page loads it with
// <script src="/plugin-sdk/overdrive.js"></script>; the background script of
// a plugin gets it already. The page runs in a sandbox: everything it does in
// the application goes through window.overdrive, which sends messages to the
// application, and the application checks the permissions of the plugin
// before answering.
(function () {
  "use strict";

  var PLUGIN_SOURCE = "overdrive-plugin";
  var HOST_SOURCE = "overdrive-host";
  var pendingCalls = new Map();
  var listeners = new Map();
  var commandHandlers = new Map();
  var statusBarHandlers = new Map();
  var nextCallIdentifier = 1;
  var context = { pluginIdentifier: "", panelIdentifier: "" };
  var readyResolvers = [];
  var isReady = false;

  function post(message) {
    message.source = PLUGIN_SOURCE;
    window.parent.postMessage(message, "*");
  }

  function call(method, parameters) {
    return new Promise(function (resolve, reject) {
      var identifier = nextCallIdentifier++;
      pendingCalls.set(identifier, { resolve: resolve, reject: reject });
      post({
        type: "call",
        identifier: identifier,
        method: method,
        parameters: parameters || {},
      });
    });
  }

  function on(name, handler) {
    if (!listeners.has(name)) {
      listeners.set(name, new Set());
    }
    listeners.get(name).add(handler);
    return function () {
      listeners.get(name).delete(handler);
    };
  }

  function emit(name, payload) {
    var handlers = listeners.get(name);
    if (!handlers) {
      return;
    }
    handlers.forEach(function (handler) {
      try {
        handler(payload);
      } catch (error) {
        console.error("overdrive: a handler of " + name + " failed", error);
      }
    });
  }

  function applyTheme(theme) {
    var root = document.documentElement;
    Object.keys(theme.tokens || {}).forEach(function (name) {
      root.style.setProperty(name, theme.tokens[name]);
    });
    root.dataset.appearance = theme.appearance;
    root.style.colorScheme = theme.appearance;
  }

  function failure(error) {
    var result = new Error(error.message || "The call failed.");
    result.kind = error.kind || "";
    return result;
  }

  window.addEventListener("message", function (event) {
    var message = event.data;
    if (
      event.source !== window.parent ||
      !message ||
      message.source !== HOST_SOURCE
    ) {
      return;
    }
    if (message.type === "result") {
      var pending = pendingCalls.get(message.identifier);
      if (!pending) {
        return;
      }
      pendingCalls.delete(message.identifier);
      if (message.error) {
        pending.reject(failure(message.error));
      } else {
        pending.resolve(message.result);
      }
    } else if (message.type === "event") {
      if (message.name === "ready") {
        context = message.payload.context;
        isReady = true;
        readyResolvers.splice(0).forEach(function (resolve) {
          resolve(context);
        });
      } else if (message.name === "theme") {
        applyTheme(message.payload);
      } else if (message.name === "command") {
        var commandHandler = commandHandlers.get(message.payload.identifier);
        if (commandHandler) {
          commandHandler(message.payload);
        }
      } else if (message.name === "statusBar.clicked") {
        var statusBarHandler = statusBarHandlers.get(
          message.payload.identifier,
        );
        if (statusBarHandler) {
          statusBarHandler(message.payload);
        }
      }
      emit(message.name, message.payload);
    }
  });

  window.overdrive = Object.freeze({
    /** Calls a method of the plugin API; prefer the helpers below. */
    call: call,
    /** Listens to an event, such as 'task.statusChanged'; returns a function that stops. */
    on: on,
    /** Resolves with the plugin and panel identifiers once the application answered. */
    ready: function () {
      return isReady
        ? Promise.resolve(context)
        : new Promise(function (resolve) {
            readyResolvers.push(resolve);
          });
    },
    storage: Object.freeze({
      get: function (key) {
        return call("storage.get", { key: key });
      },
      set: function (key, value) {
        return call("storage.set", { key: key, value: value });
      },
      delete: function (key) {
        return call("storage.delete", { key: key });
      },
      keys: function () {
        return call("storage.keys");
      },
    }),
    projects: Object.freeze({
      list: function () {
        return call("projects.list");
      },
    }),
    tasks: Object.freeze({
      list: function () {
        return call("tasks.list");
      },
      selected: function () {
        return call("tasks.selected");
      },
      create: function (task) {
        return call("tasks.create", task);
      },
      startAgent: function (agent) {
        return call("tasks.startAgent", agent);
      },
    }),
    process: Object.freeze({
      run: function (command, commandArguments, options) {
        var request = Object.assign({}, options || {}, {
          command: command,
          arguments: commandArguments || [],
        });
        return call("process.run", request);
      },
    }),
    network: Object.freeze({
      fetch: function (url, options) {
        return call(
          "network.fetch",
          Object.assign({}, options || {}, { url: url }),
        );
      },
    }),
    settings: Object.freeze({
      get: function () {
        return call("settings.get");
      },
    }),
    issues: Object.freeze({
      get: function (key) {
        return call("issues.get", { key: key });
      },
    }),
    sessions: Object.freeze({
      connect: function (url, options) {
        return call(
          "sessions.connect",
          Object.assign({}, options || {}, { url: url }),
        );
      },
      fetch: function (url, options) {
        return call(
          "sessions.fetch",
          Object.assign({}, options || {}, { url: url }),
        );
      },
      status: function (url) {
        return call("sessions.status", { url: url });
      },
      disconnect: function (url) {
        return call("sessions.disconnect", { url: url });
      },
    }),
    notifications: Object.freeze({
      show: function (message, options) {
        return call(
          "notifications.show",
          Object.assign({}, options || {}, { message: message }),
        );
      },
    }),
    statusBar: Object.freeze({
      set: function (identifier, item) {
        var options = Object.assign({}, item || {});
        if (typeof options.onClick === "function") {
          statusBarHandlers.set(identifier, options.onClick);
        }
        delete options.onClick;
        return call(
          "statusBar.set",
          Object.assign(options, { identifier: identifier }),
        );
      },
      remove: function (identifier) {
        statusBarHandlers.delete(identifier);
        return call("statusBar.remove", { identifier: identifier });
      },
    }),
    commands: Object.freeze({
      /**
       * Runs handler when the command is chosen: a command of the manifest
       * without url nor command, or a new one when options give a title.
       */
      register: function (identifier, handler, options) {
        commandHandlers.set(identifier, handler);
        if (options && options.title) {
          return call(
            "commands.register",
            Object.assign({}, options, { identifier: identifier }),
          );
        }
        return Promise.resolve(null);
      },
      unregister: function (identifier) {
        commandHandlers.delete(identifier);
        return call("commands.unregister", { identifier: identifier });
      },
    }),
    panels: Object.freeze({
      open: function (identifier) {
        return call("panels.open", { identifier: identifier });
      },
    }),
  });

  post({ type: "ready" });
})();
