export type GrantRole = "viewer" | "writer" | "admin";

export type Grant = { project: string; role: GrantRole };

export type FakeUser = {
  email: string;
  password: string;
  owner?: boolean;
  grants?: Grant[];
  must_change_password: boolean;
  /** Fixtures antigas e a spec 013 ainda empurram role/projects. */
  role?: string;
  projects?: string[];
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
      account("admin@example.com", "Str0ng!pass", true, [], false),
      account("member@example.com", "Str0ng!pass", false, [{ project: "checkout", role: "writer" }], false),
    ];
    this.flags = new Map([
      ["checkout", [flag("checkout_v2", true, 10, ["ana"])]],
      ["billing", [flag("invoice", false, 0, [])]],
    ]);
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
    const response = override ? text(override.status, override.body) : this.route(method, path, body);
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
    if (method === "GET" && metrics) return this.histogram(current, decodeURIComponent(metrics[1]), decodeURIComponent(metrics[2]));

    if (path.startsWith("/users")) return this.usersRoute(current, method, path, body);
    return text(404, "not found");
  }

  private usersRoute(current: FakeUser, method: string, path: string, body: any): Response {
    const access = normalize(current);
    if (!access.owner && !access.grants.some((grant) => grant.role === "admin")) {
      return text(403, "no permission for this action");
    }
    if (method === "GET" && path === "/users") return json(200, this.visibleUsers(access).map(publicUser));
    if (method === "POST" && path === "/users") return this.createUser(access, body);
    const item = path.match(/^\/users\/([^/]+)$/);
    if (method === "PATCH" && item) return this.updateUser(access, decodeURIComponent(item[1]), body);
    if (method === "DELETE" && item) return this.removeUser(access, decodeURIComponent(item[1]));
    const requireChange = path.match(/^\/users\/([^/]+)\/require-password-change$/);
    if (method === "POST" && requireChange) return this.requirePasswordChange(access, decodeURIComponent(requireChange[1]));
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
    if (!this.canRead(current, project)) return text(403, "no access to this project");
    return json(200, this.flags.get(project) ?? []);
  }

  private saveFlag(current: FakeUser, project: string, body: any) {
    const access = normalize(current);
    const exists = (this.flags.get(project) ?? []).length > 0 || this.flags.has(project);
    if (!exists) {
      if (!access.owner && !access.grants.some((grant) => grant.role === "writer" || grant.role === "admin")) {
        return text(403, "no permission for this action");
      }
    } else {
      const role = roleOn(access, project);
      if (!role) return text(403, "no access to this project");
      if (role === "viewer") return text(403, "no permission for this action");
    }
    const list = this.flags.get(project) ?? [];
    const existing = list.find((item) => item.flag_name === body.flag_name);
    if (!body.id) {
      if (existing) return json(409, existing);
      const created = flag(body.flag_name, body.active, body.strategy?.percent ?? 0, body.strategy?.session_id ?? []);
      created.id = `id-${this.nextId++}`;
      this.flags.set(project, [...list, created]);
      if (!exists && !access.owner) this.grantAdmin(current, project);
      return json(200, created);
    }
    if (!existing) return text(404, "featureflag not found");
    if (roleOn(access, project) === "writer" && body.strategy !== undefined) {
      return text(403, "no permission for this action");
    }
    if (existing.id !== body.id || existing.version !== body.version) return json(409, existing);
    existing.active = body.active;
    if (body.strategy !== undefined) {
      existing.strategy = {
        percent: body.strategy?.percent ?? 0,
        session_id: sessionsMap(body.strategy?.session_id ?? []),
      };
    }
    existing.version += 1;
    return json(200, existing);
  }

  private deleteFlag(current: FakeUser, project: string, name: string, body: any) {
    const role = roleOn(normalize(current), project);
    if (!role) return text(403, "no access to this project");
    if (role !== "admin") return text(403, "no permission for this action");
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

  private histogram(current: FakeUser, project: string, name: string) {
    if (!this.canRead(current, project)) return text(403, "no access to this project");
    const buckets = this.metrics.get(`${project}/${name}`) ?? [];
    return json(200, { buckets });
  }

  private createUser(caller: ReturnType<typeof normalize>, body: { email: string; password: string; owner?: boolean; grants?: Grant[] }) {
    if (this.users.some((item) => item.email === body.email)) return text(409, "email already exists");
    const owner = Boolean(body.owner);
    const grants = body.grants ?? [];
    if (!caller.owner && (owner || grants.some((grant) => grant.role === "admin" || !caller.grants.some((item) => item.project === grant.project && item.role === "admin")))) {
      return text(403, "no permission for this action");
    }
    this.users.push(account(body.email, body.password, owner, grants, true));
    return empty(201);
  }

  private updateUser(caller: ReturnType<typeof normalize>, email: string, body: { owner?: boolean; grants?: Grant[] }) {
    const found = this.users.find((item) => item.email === email);
    if (!found) return text(404, "user not found");
    const current = normalize(found);
    if (!caller.owner) {
      if (body.owner || current.owner) return text(403, "no permission for this action");
    }
    if (current.owner && !body.owner && this.ownerCount() <= 1) return text(409, "cannot remove the last remaining owner");
    found.owner = Boolean(body.owner);
    found.grants = body.owner ? [] : (body.grants ?? []);
    found.role = undefined;
    found.projects = undefined;
    return empty(204);
  }

  private removeUser(caller: ReturnType<typeof normalize>, email: string) {
    if (!caller.owner) return text(403, "no permission for this action");
    const found = this.users.find((item) => item.email === email);
    if (!found) return text(404, "user not found");
    if (normalize(found).owner && this.ownerCount() <= 1) return text(409, "cannot remove the last remaining owner");
    this.users = this.users.filter((item) => item.email !== email);
    if (this.session === email) this.session = null;
    return empty(204);
  }

  private requirePasswordChange(caller: ReturnType<typeof normalize>, email: string) {
    if (!caller.owner) return text(403, "no permission for this action");
    const found = this.users.find((item) => item.email === email);
    if (!found) return text(404, "user not found");
    found.must_change_password = true;
    return empty(204);
  }

  private currentUser() {
    return this.users.find((item) => item.email === this.session) ?? null;
  }

  private canRead(current: FakeUser, project: string) {
    return roleOn(normalize(current), project) !== "";
  }

  private projectsFor(current: FakeUser) {
    const names = [...this.flags.entries()].filter(([, list]) => list.length > 0).map(([name]) => name);
    const access = normalize(current);
    if (access.owner) return names.sort();
    return names.filter((name) => access.grants.some((grant) => grant.project === name)).sort();
  }

  private visibleUsers(caller: ReturnType<typeof normalize>) {
    if (caller.owner) return this.users;
    const projects = caller.grants.filter((grant) => grant.role === "admin").map((grant) => grant.project);
    return this.users.filter((item) => {
      const access = normalize(item);
      return !access.owner && access.grants.some((grant) => projects.includes(grant.project));
    });
  }

  private ownerCount() {
    return this.users.filter((item) => normalize(item).owner).length;
  }

  private grantAdmin(user: FakeUser, project: string) {
    const access = normalize(user);
    user.owner = false;
    user.grants = [...access.grants.filter((grant) => grant.project !== project), { project, role: "admin" }];
    user.role = undefined;
    user.projects = undefined;
  }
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

function account(email: string, password: string, owner: boolean, grants: Grant[], mustChange: boolean): FakeUser {
  return { email, password, owner, grants, must_change_password: mustChange };
}

function normalize(item: FakeUser): { owner: boolean; grants: Grant[] } {
  if (item.owner || (item.grants && item.grants.length > 0 && !item.role)) {
    return { owner: Boolean(item.owner), grants: item.grants ?? [] };
  }
  if (item.role === "admin" && !(item.projects?.length)) return { owner: true, grants: [] };
  if (!item.role) return { owner: Boolean(item.owner), grants: item.grants ?? [] };
  const role: GrantRole = item.role === "member" ? "writer" : (item.role as GrantRole);
  return { owner: false, grants: (item.projects ?? []).map((project) => ({ project, role })) };
}

function roleOn(access: { owner: boolean; grants: Grant[] }, project: string) {
  if (access.owner) return "admin";
  return access.grants.find((grant) => grant.project === project)?.role ?? "";
}

function publicUser(item: FakeUser) {
  const access = normalize(item);
  return {
    email: item.email,
    owner: access.owner,
    grants: access.grants,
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
