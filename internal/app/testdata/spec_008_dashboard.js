const fs = require("fs");

const baseUrl = process.env.BASE_URL;
const cookie = process.env.COOKIE;
const serviceToken = process.env.SERVICE_TOKEN;
const scenario = process.env.SCENARIO;
const appJs = fs.readFileSync(process.env.APP_JS, "utf8");
const html = fs.readFileSync(process.env.INDEX_HTML, "utf8");

const requests = [];
const originalFetch = globalThis.fetch;

class ClassList {
  constructor(el) {
    this.el = el;
  }
  values() {
    return new Set(String(this.el.className || "").split(/\s+/).filter(Boolean));
  }
  write(set) {
    this.el.className = Array.from(set).join(" ");
  }
  add(name) {
    const set = this.values();
    set.add(name);
    this.write(set);
  }
  remove(name) {
    const set = this.values();
    set.delete(name);
    this.write(set);
  }
  contains(name) {
    return this.values().has(name);
  }
  toggle(name, force) {
    const on = force === undefined ? !this.contains(name) : !!force;
    if (on) this.add(name);
    else this.remove(name);
    return on;
  }
}

class Element {
  constructor(tag) {
    this.tagName = String(tag || "div").toUpperCase();
    this.children = [];
    this.attributes = {};
    this.listeners = {};
    this.className = "";
    this.classList = new ClassList(this);
    this.style = {};
    this.value = "";
    this.checked = false;
    this.disabled = false;
    this.required = false;
    this.type = "";
    this.id = "";
    this.textContent = "";
    this.parent = null;
  }
  setAttribute(name, value) {
    this.attributes[name] = String(value);
    if (name === "id") this.id = String(value);
    if (name === "class") this.className = String(value);
  }
  getAttribute(name) {
    return this.attributes[name];
  }
  removeAttribute(name) {
    delete this.attributes[name];
  }
  appendChild(child) {
    child.parent = this;
    this.children.push(child);
    return child;
  }
  addEventListener(type, handler) {
    (this.listeners[type] ||= []).push(handler);
  }
  dispatch(type, event) {
    for (const handler of this.listeners[type] || []) handler(event);
  }
  click() {
    this.dispatch("click", { target: this, preventDefault() {} });
  }
  focus() {}
  querySelectorAll(selector) {
    const found = [];
    const visit = (node) => {
      if (selector === "input[type=checkbox]:checked" && node.tagName === "INPUT" && node.type === "checkbox" && node.checked) {
        found.push(node);
      }
      for (const child of node.children) visit(child);
    };
    visit(this);
    return found;
  }
  set innerHTML(value) {
    this.children = [];
    this.textContent = value === "" ? "" : String(value);
  }
  get innerHTML() {
    return this.textContent;
  }
}

const elements = new Map();
for (const match of html.matchAll(/id="([^"]+)"/g)) {
  const el = new Element("div");
  el.id = match[1];
  elements.set(el.id, el);
}
elements.get("flag-form").tagName = "FORM";
elements.get("flag-active").tagName = "INPUT";
elements.get("flag-active").type = "checkbox";
elements.get("flag-name").tagName = "INPUT";
elements.get("flag-percent").tagName = "INPUT";
elements.get("flag-sessions").tagName = "INPUT";
elements.get("project-input").tagName = "INPUT";

const documentElement = new Element("html");
globalThis.document = {
  documentElement,
  getElementById(id) {
    return elements.get(id) || null;
  },
  createElement(tag) {
    return new Element(tag);
  },
  createTextNode(text) {
    const node = new Element("span");
    node.textContent = text;
    return node;
  },
};
globalThis.window = globalThis;
globalThis.localStorage = {
  store: { ff_dashboard_last_project: "checkout" },
  getItem(key) {
    return this.store[key] ?? null;
  },
  setItem(key, value) {
    this.store[key] = String(value);
  },
};
globalThis.matchMedia = () => ({ matches: false });
globalThis.alert = () => {};
globalThis.confirm = () => true;
globalThis.location = { href: "" };

globalThis.fetch = async (url, options = {}) => {
  const abs = String(url).startsWith("http") ? String(url) : baseUrl + url;
  const headers = new Headers(options.headers || {});
  if (!headers.has("Cookie")) headers.set("Cookie", cookie);
  const response = await originalFetch(abs, { ...options, headers });
  let body = {};
  if (options.body) {
    try {
      body = JSON.parse(options.body);
    } catch (_) {}
  }
  requests.push({
    method: (options.method || "GET").toUpperCase(),
    url: abs,
    id: body.id || "",
    version: body.version || 0,
    status: response.status,
  });
  return response;
};

function flagRow() {
  return elements.get("flags-tbody").children.find((row) =>
    row.children.some((cell) => cell.textContent === "checkout_v2")
  );
}

function rowStatus(row) {
  return row.children[1].children[0].textContent;
}

async function waitFor(predicate, label) {
  const deadline = Date.now() + 4000;
  while (Date.now() < deadline) {
    if (predicate()) return;
    await new Promise((resolve) => setTimeout(resolve, 20));
  }
  throw new Error("timeout waiting for " + label);
}

async function writeFromSomeoneElse() {
  const listed = await originalFetch(baseUrl + "/featureflag/checkout/all", {
    headers: { Authorization: serviceToken },
  });
  const flag = (await listed.json()).find((item) => item.flag_name === "checkout_v2");
  const response = await originalFetch(baseUrl + "/featureflag/checkout", {
    method: "PATCH",
    headers: {
      Authorization: serviceToken,
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      flag_name: "checkout_v2",
      active: false,
      strategy: { percent: 20 },
      id: flag.id,
      version: flag.version,
    }),
  });
  if (response.status !== 200) {
    throw new Error("setup write status " + response.status);
  }
}

async function saveFromDashboard(active, sessions = "") {
  const row = flagRow();
  const edit = row.children[3].children.find((button) => button.textContent === "Edit");
  edit.click();
  elements.get("flag-active").checked = active;
  elements.get("flag-sessions").value = sessions;
  elements.get("flag-form").dispatch("submit", { preventDefault() {}, target: elements.get("flag-form") });
}

async function deleteFromDashboard() {
  const row = flagRow();
  const del = row.children[3].children.find((button) => button.textContent === "Delete");
  del.click();
}

(async () => {
  eval(appJs);
  await waitFor(() => flagRow(), "dashboard list");

  if (scenario === "008-23") {
    await saveFromDashboard(false);
    await waitFor(() => requests.some((req) => req.method === "PATCH"), "dashboard PATCH");
    await waitFor(() => flagRow() && rowStatus(flagRow()) === "Inactive", "reloaded inactive flag");
  } else if (scenario === "008-24") {
    await writeFromSomeoneElse();
    await saveFromDashboard(true, "ana, bia, caio");
    await waitFor(() => requests.some((req) => req.method === "PATCH" && req.status === 409), "dashboard 409");
    await waitFor(
      () => requests.filter((req) => req.method === "GET" && req.url.endsWith("/featureflag/checkout/all")).length >= 2,
      "dashboard reload"
    );
    await waitFor(() => flagRow() && rowStatus(flagRow()) === "Inactive", "list after 409");
    await waitFor(() => !elements.get("form-error").classList.contains("hidden"), "conflict message");
    const afterConflictForm = {
      formError: elements.get("form-error").textContent,
      formSessions: elements.get("flag-sessions").value,
      formActive: elements.get("flag-active").checked,
      statusText: rowStatus(flagRow()),
    };
    const afterConflict = await originalFetch(baseUrl + "/featureflag/checkout/all", {
      headers: { Authorization: serviceToken },
    });
    const listAfterConflict = await afterConflict.json();
    elements.get("flag-form").dispatch("submit", { preventDefault() {}, target: elements.get("flag-form") });
    await waitFor(() => requests.filter((req) => req.method === "PATCH").length >= 2, "dashboard retry");
    const afterRetry = await originalFetch(baseUrl + "/featureflag/checkout/all", {
      headers: { Authorization: serviceToken },
    });
    process.stdout.write(JSON.stringify({
      requests,
      list: listAfterConflict,
      retryList: await afterRetry.json(),
      ...afterConflictForm,
    }));
    return;
  } else if (scenario === "008-38") {
    const removed = await originalFetch(baseUrl + "/featureflag/checkout/checkout_v2?force=true", {
      method: "DELETE",
      headers: { Authorization: serviceToken },
    });
    if (removed.status !== 204) {
      throw new Error("setup delete status " + removed.status);
    }
    await saveFromDashboard(false);
    await waitFor(() => !elements.get("form-error").classList.contains("hidden"), "deleted message");
    await waitFor(() => !flagRow(), "flag removed from list");
  } else if (scenario === "008-31") {
    await deleteFromDashboard();
    await waitFor(() => requests.some((req) => req.method === "DELETE"), "dashboard DELETE");
    await waitFor(() => !flagRow(), "flag removed from list");
  } else if (scenario === "008-32") {
    await writeFromSomeoneElse();
    await deleteFromDashboard();
    await waitFor(() => requests.some((req) => req.method === "DELETE" && req.status === 409), "dashboard DELETE 409");
    await waitFor(
      () => requests.filter((req) => req.method === "GET" && req.url.endsWith("/featureflag/checkout/all")).length >= 2,
      "dashboard reload"
    );
    await waitFor(() => flagRow() && rowStatus(flagRow()) === "Inactive", "list after delete 409");
  } else {
    throw new Error("unknown scenario " + scenario);
  }

  const listed = await originalFetch(baseUrl + "/featureflag/checkout/all", {
    headers: { Authorization: serviceToken },
  });
  process.stdout.write(JSON.stringify({
    requests,
    list: await listed.json(),
    statusText: flagRow() ? rowStatus(flagRow()) : "",
    formError: elements.get("form-error").textContent,
  }));
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
