export type Role = "admin" | "member";

export type FakeUser = {
  email: string;
  password: string;
  role: Role;
  projects: string[];
  must_change_password: boolean;
};

export type FakeContent = {
  id: string;
  key: string;
  value: string;
  description: string;
  active: boolean;
  created_at: string;
  session_strategy: { session_id: string; response: unknown }[] | null;
  balancer_strategy: { weight: number; response: unknown }[] | null;
};

export type FakeFlag = {
  id: string;
  flag_name: string;
  active: boolean;
  strategy: { percent: number; session_id: Record<string, boolean> | null };
  version: number;
  created_at: string;
};

export type RecordedCall = {
  method: string;
  path: string;
  search: string;
  body: unknown;
  status: number;
};

type Override = {
  method: string;
  path: string;
  status: number;
  body: string;
  times: number;
  network?: boolean;
};

const createdAt = "2026-12-28T12:00:00Z";

/** API em memória com as regras de id e version da spec 008. */
export class FakeApi {
  users: FakeUser[] = [];
  flags = new Map<string, FakeFlag[]>();
  contents = new Map<string, FakeContent>();
  session: string | null = null;
  calls: RecordedCall[] = [];
  metrics = new Map<string, { true: number; false: number; total: number; at: string }[]>();
  private overrides: Override[] = [];
  private nextId = 1;

  constructor() {
    this.reset();
  }

  reset() {
    this.users = [
      user("admin@example.com", "Str0ng!pass", "admin", [], false),
      user("member@example.com", "Str0ng!pass", "member", ["checkout"], false),
    ];
    this.flags = new Map([
      ["checkout", [flag("checkout_v2", true, 10, ["ana"])]],
      ["billing", [flag("invoice", false, 0, [])]],
    ]);
    this.contents = new Map([["homepage_banner", content("homepage_banner", true)]]);
    this.session = null;
    this.calls = [];
    this.metrics = new Map();
    this.overrides = [];
    this.nextId = 10;
  }

  signIn(email: string) {
    this.session = email;
  }

  fail(method: string, path: string, status: number, body = "", times = 1) {
    this.overrides.push({ method, path, status, body, times });
  }

  failNetwork(method: string, path: string) {
    this.overrides.push({ method, path, status: 0, body: "", times: 1, network: true });
  }

  install() {
    globalThis.fetch = (input, init) => this.handle(input, init);
  }

  callsTo(method: string, path: string) {
    return this.calls.filter((call) => call.method === method && call.path === path);
  }

  private async handle(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
    const url = new URL(String(input), "http://painel.test");
    const method = (init?.method ?? "GET").toUpperCase();
    const path = url.pathname.replace(/^\/v1/, "");
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    const override = this.takeOverride(method, path);
    if (override?.network) {
      this.calls.push({ method, path, search: url.search, body, status: 0 });
      throw new TypeError("Failed to fetch");
    }
    const response = override
      ? text(override.status, override.body)
      : this.route(method, path, body);
    this.calls.push({ method, path, search: url.search, body, status: response.status });
    return response;
  }

  private takeOverride(method: string, path: string) {
    const index = this.overrides.findIndex((item) => item.method === method && item.path === path);
    if (index < 0) return null;
    const override = this.overrides[index];
    override.times -= 1;
    if (override.times <= 0) this.overrides.splice(index, 1);
    return override;
  }

  private route(method: string, path: string, body: any): Response {
    if (method === "POST" && path === "/auth/login") return this.login(body);
    if (method === "POST" && path === "/auth/logout") {
      this.session = null;
      return empty(204);
    }
    if (method === "GET" && path === "/me") return this.me();
    if (method === "PATCH" && path === "/me/password") return this.changePassword(body);

    const current = this.currentUser();
    if (!current) return text(401, "unauthorized");
    if (current.must_change_password && path !== "/me") return text(403, "password change required");

    if (method === "GET" && path === "/featureflag/projects") return json(200, this.projectsFor(current));
    const all = path.match(/^\/featureflag\/([^/]+)\/all$/);
    if (method === "GET" && all) return this.listFlags(current, decodeURIComponent(all[1]));
    const write = path.match(/^\/featureflag\/([^/]+)$/);
    if (method === "PATCH" && write) return this.saveFlag(current, decodeURIComponent(write[1]), body);
    const remove = path.match(/^\/featureflag\/([^/]+)\/([^/]+)$/);
    if (method === "DELETE" && remove) {
      return this.deleteFlag(current, decodeURIComponent(remove[1]), decodeURIComponent(remove[2]), body);
    }
    const metrics = path.match(/^\/featureflag\/([^/]+)\/metrics\/([^/]+)$/);
    if (method === "GET" && metrics) return this.histogram(decodeURIComponent(metrics[1]), decodeURIComponent(metrics[2]));

    if (method === "GET" && path === "/contenthubs") return json(200, [...this.contents.values()]);
    if (method === "PATCH" && path === "/contenthub") return this.saveContent(current, body);
    const oneContent = path.match(/^\/contenthub\/([^/]+)$/);
    if (method === "GET" && oneContent) return this.getContent(decodeURIComponent(oneContent[1]));
    if (method === "DELETE" && oneContent) return this.deleteContent(current, decodeURIComponent(oneContent[1]));

    if (current.role !== "admin" && path.startsWith("/users")) return text(403, "admin role required");
    if (method === "GET" && path === "/users") return json(200, this.users.map(publicUser));
    if (method === "POST" && path === "/users") return this.createUser(body);
    const access = path.match(/^\/users\/([^/]+)$/);
    if (method === "PATCH" && access) return this.updateUser(decodeURIComponent(access[1]), body);
    if (method === "DELETE" && access) return this.removeUser(decodeURIComponent(access[1]));
    const requireChange = path.match(/^\/users\/([^/]+)\/require-password-change$/);
    if (method === "POST" && requireChange) return this.requirePasswordChange(decodeURIComponent(requireChange[1]));

    return text(404, "not found");
  }

  private login(body: { email: string; password: string }) {
    const found = this.users.find((item) => item.email === body.email && item.password === body.password);
    if (!found) return text(401, "invalid email or password");
    this.session = found.email;
    return empty(204);
  }

  private me() {
    if (!this.session) return text(401, "unauthorized");
    const found = this.users.find((item) => item.email === this.session);
    if (!found) return text(404, "user not found");
    return json(200, publicUser(found));
  }

  private changePassword(body: { current_password: string; new_password: string }) {
    const found = this.currentUser();
    if (!found) return text(401, "unauthorized");
    if (found.password !== body.current_password) return text(400, "current password is incorrect");
    if (found.password === body.new_password) {
      return text(400, "new password must be different from the current password");
    }
    found.password = body.new_password;
    found.must_change_password = false;
    return empty(204);
  }

  private listFlags(current: FakeUser, project: string) {
    if (!this.canAccess(current, project)) return text(403, "no access to this project");
    return json(200, this.flags.get(project) ?? []);
  }

  private saveFlag(current: FakeUser, project: string, body: any) {
    if (!this.canAccess(current, project)) return text(403, "no access to this project");
    const list = this.flags.get(project) ?? [];
    const existing = list.find((item) => item.flag_name === body.flag_name);
    if (!body.id) {
      if (existing) return json(409, existing);
      const created = flag(body.flag_name, body.active, body.strategy?.percent ?? 0, body.strategy?.session_id ?? []);
      created.id = `id-${this.nextId++}`;
      this.flags.set(project, [...list, created]);
      return json(200, created);
    }
    if (!existing) return text(404, "featureflag not found");
    if (existing.id !== body.id || existing.version !== body.version) return json(409, existing);
    existing.active = body.active;
    existing.strategy = {
      percent: body.strategy?.percent ?? 0,
      session_id: sessionsMap(body.strategy?.session_id ?? []),
    };
    existing.version += 1;
    return json(200, existing);
  }

  private deleteFlag(current: FakeUser, project: string, name: string, body: any) {
    if (!this.canAccess(current, project)) return text(403, "no access to this project");
    const list = this.flags.get(project) ?? [];
    const existing = list.find((item) => item.flag_name === name);
    if (!existing) return text(404, "featureflag not found");
    if (existing.id !== body.id || existing.version !== body.version) return json(409, existing);
    this.flags.set(
      project,
      list.filter((item) => item.flag_name !== name),
    );
    return empty(204);
  }

  private histogram(project: string, name: string) {
    const buckets = this.metrics.get(`${project}/${name}`) ?? [];
    return json(200, { buckets });
  }

  private getContent(key: string) {
    const found = this.contents.get(key);
    if (!found) return text(404, "contenthub not found");
    return json(200, found);
  }

  private saveContent(current: FakeUser, body: FakeContent) {
    if (current.role !== "admin") return text(403, "admin role required");
    if (!body.key?.trim()) return text(400, "key is required");
    const weights = body.balancer_strategy ?? [];
    const total = weights.reduce((sum, item) => sum + item.weight, 0);
    if (total !== 100) return text(400, "invalid weight");
    const existing = this.contents.get(body.key);
    const saved: FakeContent = {
      id: existing?.id ?? `content-${this.nextId++}`,
      key: body.key,
      value: body.value ?? "",
      description: body.description ?? "",
      active: Boolean(body.active),
      created_at: existing?.created_at ?? createdAt,
      session_strategy: body.session_strategy ?? [],
      balancer_strategy: weights,
    };
    this.contents.set(saved.key, saved);
    return empty(201);
  }

  private deleteContent(current: FakeUser, key: string) {
    if (current.role !== "admin") return text(403, "admin role required");
    if (!this.contents.has(key)) return text(404, "contenthub not found");
    this.contents.delete(key);
    return empty(200);
  }

  private createUser(body: FakeUser) {
    if (this.users.some((item) => item.email === body.email)) return text(409, "email already exists");
    this.users.push(user(body.email, body.password, body.role, body.projects ?? [], true));
    return empty(201);
  }

  private updateUser(email: string, body: { role: Role; projects: string[] }) {
    const found = this.users.find((item) => item.email === email);
    if (!found) return text(404, "user not found");
    if (body.role === "member" && this.isLastAdmin(email)) return text(409, "cannot demote the last remaining admin");
    found.role = body.role;
    found.projects = body.role === "admin" ? [] : (body.projects ?? []);
    return empty(204);
  }

  private removeUser(email: string) {
    const found = this.users.find((item) => item.email === email);
    if (!found) return text(404, "user not found");
    if (this.isLastAdmin(email)) return text(409, "cannot remove the last remaining admin");
    this.users = this.users.filter((item) => item.email !== email);
    if (this.session === email) this.session = null;
    return empty(204);
  }

  private requirePasswordChange(email: string) {
    const found = this.users.find((item) => item.email === email);
    if (!found) return text(404, "user not found");
    found.must_change_password = true;
    return empty(204);
  }

  private currentUser() {
    return this.users.find((item) => item.email === this.session) ?? null;
  }

  private canAccess(current: FakeUser, project: string) {
    return current.role === "admin" || current.projects.includes(project);
  }

  private projectsFor(current: FakeUser) {
    const names = [...this.flags.entries()].filter(([, list]) => list.length > 0).map(([name]) => name);
    if (current.role === "admin") return names.sort();
    return names.filter((name) => current.projects.includes(name)).sort();
  }

  private isLastAdmin(email: string) {
    const admins = this.users.filter((item) => item.role === "admin");
    return admins.length === 1 && admins[0].email === email;
  }
}

export function content(key: string, active: boolean): FakeContent {
  return {
    id: `content-${key}`,
    key,
    value: '{"title":"Bem-vindo"}',
    description: "Banner principal",
    active,
    created_at: createdAt,
    session_strategy: [{ session_id: "default", response: { title: "Bem-vindo" } }],
    balancer_strategy: [
      { weight: 70, response: { title: "Oferta" } },
      { weight: 30, response: { title: "Bem-vindo" } },
    ],
  };
}

export function flag(name: string, active: boolean, percent: number, sessions: string[]): FakeFlag {
  return {
    id: `id-${name}`,
    flag_name: name,
    active,
    strategy: { percent, session_id: sessionsMap(sessions) },
    version: 1,
    created_at: createdAt,
  };
}

function user(email: string, password: string, role: Role, projects: string[], mustChange: boolean): FakeUser {
  return { email, password, role, projects, must_change_password: mustChange };
}

function publicUser(item: FakeUser) {
  return {
    email: item.email,
    role: item.role,
    projects: item.role === "admin" ? null : item.projects,
    must_change_password: item.must_change_password,
  };
}

function sessionsMap(sessions: string[]) {
  if (sessions.length === 0) return null;
  return Object.fromEntries(sessions.map((session) => [session, true]));
}

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

function text(status: number, body: string) {
  return new Response(body, { status, headers: { "Content-Type": "text/plain" } });
}

function empty(status: number) {
  return new Response(null, { status });
}
