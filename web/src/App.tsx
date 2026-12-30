import { Link, Navigate, Outlet, Route, Routes, useLocation } from "react-router";
import { AuthLayout } from "./components/AuthLayout";
import { Layout } from "./components/Layout";
import { PageHead } from "./components/PageHead";
import { ContentPage, NewContentPage } from "./pages/ContentPage";
import { ContentsPage } from "./pages/ContentsPage";
import { FlagMetricsTab, FlagOverview, FlagPage } from "./pages/FlagPage";
import { FlagsPage } from "./pages/FlagsPage";
import { LoginPage } from "./pages/LoginPage";
import { NewProjectPage } from "./pages/NewProjectPage";
import { PasswordPage } from "./pages/PasswordPage";
import { ProjectsPage } from "./pages/ProjectsPage";
import { UsersPage } from "./pages/UsersPage";
import { FlagListsProvider } from "./flagLists";
import { ProjectsProvider } from "./projects";
import { SessionProvider, useSession } from "./session";

const HOME = "/projects";

export function App() {
  return (
    <SessionProvider>
      <Pages />
    </SessionProvider>
  );
}

function Pages() {
  const { session } = useSession();
  if (session.status === "loading") {
    return (
      <p className="loading-page" role="status">
        Carregando o painel.
      </p>
    );
  }
  if (session.status === "failed") return <LoadFailure />;

  return (
    <Routes>
      <Route path="login" element={<LoginRoute />} />
      <Route path="password" element={<PasswordRoute />} />
      <Route element={<PanelRoute />}>
        <Route index element={<Navigate to={HOME} replace />} />
        <Route path="projects" element={<ProjectsPage />} />
        <Route path="projects/new" element={<NewProjectPage />} />
        <Route path="flags" element={<Navigate to={HOME} replace />} />
        <Route path="flags/:project" element={<FlagsPage />} />
        <Route path="flags/:project/:flag" element={<FlagPage />}>
          <Route index element={<FlagOverview />} />
          <Route path="metrics" element={<FlagMetricsTab />} />
        </Route>
        <Route path="contents" element={<ContentsPage />} />
        <Route path="contents/new" element={<NewContentPage />} />
        <Route path="contents/:key" element={<ContentPage />} />
        <Route path="users" element={<UsersPage />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  );
}

function LoginRoute() {
  const { session } = useSession();
  const requested = useRequestedPath();
  if (session.status === "signed-in") return <Navigate to={requested} replace />;
  return (
    <AuthLayout>
      <LoginPage />
    </AuthLayout>
  );
}

function PasswordRoute() {
  const { session } = useSession();
  const requested = useRequestedPath();
  if (session.status !== "signed-in") return <GoTo path="/login" />;
  if (!session.me.must_change_password) return <Navigate to={requested} replace />;
  return (
    <AuthLayout>
      <PasswordPage />
    </AuthLayout>
  );
}

function PanelRoute() {
  const { session } = useSession();
  if (session.status !== "signed-in") return <GoTo path="/login" />;
  if (session.me.must_change_password) return <GoTo path="/password" />;
  return (
    <ProjectsProvider>
      <FlagListsProvider>
        <Layout>
          <Outlet />
        </Layout>
      </FlagListsProvider>
    </ProjectsProvider>
  );
}

/** Desvia e guarda no histórico a rota pedida, para voltar a ela depois. */
function GoTo({ path }: { path: string }) {
  const { session } = useSession();
  const { pathname } = useLocation();
  // Quem saiu por vontade própria começa do início no próximo login.
  const loggedOut = session.status === "signed-out" && session.reason === "logout";
  return <Navigate to={path} replace state={loggedOut ? null : { from: pathname }} />;
}

function useRequestedPath(): string {
  const from = (useLocation().state as { from?: unknown } | null)?.from;
  return typeof from === "string" ? from : HOME;
}

function LoadFailure() {
  const { reload } = useSession();
  return (
    <AuthLayout>
      <p className="alert" role="alert">
        Não foi possível carregar o painel.
      </p>
      <button className="btn btn--primary" type="button" onClick={() => void reload()}>
        Tentar de novo
      </button>
    </AuthLayout>
  );
}

function NotFound() {
  return (
    <>
      <PageHead title="Página não encontrada" text="O endereço não existe no painel." />
      <Link className="btn btn--ghost" to={HOME}>
        Ir para os projects
      </Link>
    </>
  );
}
