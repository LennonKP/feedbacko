import { useEffect, useState } from "react";
import { Link } from "@tanstack/react-router";
import { api } from "../../shared/api";
import type { Client, Post, Session, View } from "../../shared/types";
import { ErrorNotice, Loading, message } from "../../shared/ui";
import { AppHeader } from "../layout/AppHeader";
import { PostList } from "../posts/PostList";

const views: { value: View; label: string }[] = [
  { value: "all", label: "Tudo" },
  { value: "needs_action", label: "Precisa de ação" },
  { value: "waiting_client", label: "Aguardando cliente" },
  { value: "upcoming", label: "Próximas entregas" },
  { value: "overdue", label: "Atrasadas" },
  { value: "approved", label: "Aprovadas" },
];

export function DashboardPage({
  session,
  onLogout,
}: {
  session: Session;
  onLogout: () => void;
}) {
  const [clients, setClients] = useState<Client[]>([]);
  const [posts, setPosts] = useState<Post[]>([]);
  const [clientId, setClientId] = useState("");
  const [view, setView] = useState<View>("all");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .clients()
      .then((response) => setClients(response.clients))
      .catch((err) => setError(message(err)));
  }, []);

  useEffect(() => {
    setLoading(true);
    setError("");
    api
      .posts({ clientId, view })
      .then((response) => setPosts(response.posts))
      .catch((err) => setError(message(err)))
      .finally(() => setLoading(false));
  }, [clientId, view]);

  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppHeader session={session} onLogout={onLogout} />
      <main className="mx-auto w-[min(1320px,92vw)] py-10 sm:py-14">
        <Link
          className="inline-flex h-11 items-center rounded-md border border-border px-4 text-sm font-semibold hover:bg-secondary"
          to="/clientes"
        >
          Gerenciar clientes
        </Link>
        <section className="my-8 space-y-4" aria-label="Filas do painel">
          <div
            className="flex flex-wrap gap-2"
            role="tablist"
            aria-label="Visões"
          >
            {views.map((item) => (
              <button
                key={item.value}
                type="button"
                role="tab"
                aria-selected={view === item.value}
                className={`rounded-full border px-4 py-2 text-sm font-semibold transition ${view === item.value ? "border-primary bg-primary text-primary-foreground" : "border-border text-muted-foreground hover:bg-secondary"}`}
                onClick={() => setView(item.value)}
              >
                {item.label}
              </button>
            ))}
          </div>
          <label className="flex max-w-sm flex-col gap-2 font-mono text-label uppercase tracking-wider text-muted-foreground">
            Cliente
            <select
              className="h-11 rounded-md border border-border bg-background px-3 text-sm normal-case text-foreground"
              value={clientId}
              onChange={(event) => setClientId(event.target.value)}
            >
              <option value="">Todos os clientes</option>
              {clients.map((client) => (
                <option value={client.id} key={client.id}>
                  {client.name}
                </option>
              ))}
            </select>
          </label>
        </section>
        {error && (
          <div className="mb-5">
            <ErrorNotice>{error}</ErrorNotice>
          </div>
        )}
        {loading ? (
          <Loading label="Buscando entregas" compact />
        ) : (
          <PostList
            canEdit={session.workspace.canWrite}
            posts={posts}
            onDeleted={(deleted) =>
              setPosts((current) =>
                current.filter((post) => post.id !== deleted.id),
              )
            }
          />
        )}
      </main>
    </div>
  );
}
