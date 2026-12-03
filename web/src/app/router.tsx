import {
  Navigate,
  Outlet,
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/react-router";
import { lazy, Suspense } from "react";
import { TeamsPage } from "../features/teams/TeamsPage";
import { InvitationPage } from "../features/teams/InvitationPage";
import { LoginPage } from "../features/auth/LoginPage";
import { useSession } from "../features/auth/SessionProvider";
import { EmptyState, Loading } from "../shared/ui";

const ClientsPage = lazy(async () => ({
  default: (await import("../features/clients/ClientsPage")).ClientsPage,
}));
const DashboardPage = lazy(async () => ({
  default: (await import("../features/dashboard/DashboardPage")).DashboardPage,
}));
const ClientPostsPage = lazy(async () => ({
  default: (await import("../features/posts/ClientPostsPage")).ClientPostsPage,
}));
const ReviewPage = lazy(async () => ({
  default: (await import("../features/review/ReviewPage")).ReviewPage,
}));
const PostEditorPage = lazy(async () => ({
  default: (await import("../features/posts/PostEditorPage")).PostEditorPage,
}));
const ClientAreaPage = lazy(async () => ({
  default: (await import("../features/clients/ClientAreaPage")).ClientAreaPage,
}));

const rootRoute = createRootRoute({
  component: Outlet,
  notFoundComponent: () => (
    <EmptyState
      title="Página não encontrada"
      text="Confira o endereço e tente novamente."
    />
  ),
});

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: HomeRoute,
});

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/entrar",
  component: LoginRoute,
});

const teamsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/times",
  component: TeamsRoute,
});
const invitationRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/convite",
  component: InvitationPage,
});
function TeamsRoute() {
  const { session, loading } = useSession();
  if (loading) return <Loading label="Abrindo seus times" />;
  if (!session) return <Navigate to="/entrar" replace />;
  return <TeamsPage />;
}

const clientsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/clientes",
  component: ClientsRoute,
});

export const clientPostsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/clientes/$clientId",
  component: ClientRoute,
});

export const postRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/posts/$postId",
  component: PostRoute,
});

export const clientAreaRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/cliente/$token",
  component: ClientAreaRoute,
});

export const canonicalClientAreaRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/client/$token",
  component: CanonicalClientAreaRoute,
});

export const canonicalClientReviewRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/client/$token/posts/$postId",
  component: CanonicalClientReviewRoute,
});

function HomeRoute() {
  const { session, loading, setSession } = useSession();
  if (loading) return <Loading label="Organizando seu estúdio" />;
  if (!session) return <Navigate to="/entrar" replace />;
  if (!session.workspace.id || session.workspace.role === "reviewer")
    return <Navigate to="/times" replace />;
  return (
    <Suspense fallback={<Loading label="Abrindo o calendário" />}>
      <DashboardPage session={session} onLogout={() => setSession(null)} />
    </Suspense>
  );
}

function ClientsRoute() {
  const { session, loading, setSession } = useSession();
  if (loading) return <Loading label="Organizando seu estúdio" />;
  if (!session) return <Navigate to="/entrar" replace />;
  if (!session.workspace.id || session.workspace.role === "reviewer")
    return <Navigate to="/times" replace />;
  return (
    <Suspense fallback={<Loading label="Abrindo seus clientes" />}>
      <ClientsPage session={session} onLogout={() => setSession(null)} />
    </Suspense>
  );
}

function ClientRoute() {
  const { session, loading, setSession } = useSession();
  const { clientId } = clientPostsRoute.useParams();
  if (loading) return <Loading label="Organizando seu estúdio" />;
  if (!session) return <Navigate to="/entrar" replace />;
  if (!session.workspace.id || session.workspace.role === "reviewer")
    return <Navigate to="/times" replace />;
  return (
    <Suspense fallback={<Loading label="Abrindo as entregas do cliente" />}>
      <ClientPostsPage
        clientId={clientId}
        session={session}
        onLogout={() => setSession(null)}
      />
    </Suspense>
  );
}

function LoginRoute() {
  const { session, loading, setSession } = useSession();
  if (loading) return <Loading label="Organizando seu estúdio" />;
  if (session) return <Navigate to="/" replace />;
  return <LoginPage onLogin={setSession} />;
}

function PostRoute() {
  const { session, loading, setSession } = useSession();
  const { postId } = postRoute.useParams();
  if (loading) return <Loading label="Organizando seu estúdio" />;
  if (!session) return <Navigate to="/entrar" replace />;
  if (!session.workspace.id || session.workspace.role === "reviewer")
    return <Navigate to="/times" replace />;
  return (
    <Suspense fallback={<Loading label="Abrindo a entrega" />}>
      <PostEditorPage
        postId={postId}
        session={session}
        onLogout={() => setSession(null)}
      />
    </Suspense>
  );
}

function ClientAreaRoute() {
  const { token } = clientAreaRoute.useParams();
  return (
    <Suspense fallback={<Loading label="Abrindo a área do cliente" />}>
      <ClientAreaPage token={token} />
    </Suspense>
  );
}

function CanonicalClientAreaRoute() {
  const { token } = canonicalClientAreaRoute.useParams();
  return (
    <Suspense fallback={<Loading label="Abrindo a área do cliente" />}>
      <ClientAreaPage token={token} />
    </Suspense>
  );
}

function CanonicalClientReviewRoute() {
  const { token, postId } = canonicalClientReviewRoute.useParams();
  return (
    <Suspense fallback={<Loading label="Abrindo a revisão" />}>
      <ReviewPage areaToken={token} postId={postId} />
    </Suspense>
  );
}

const routeTree = rootRoute.addChildren([
  teamsRoute,
  invitationRoute,
  homeRoute,
  loginRoute,
  clientsRoute,
  clientPostsRoute,
  postRoute,
  clientAreaRoute,
  canonicalClientAreaRoute,
  canonicalClientReviewRoute,
]);

export const router = createRouter({ routeTree, defaultPreload: "intent" });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
