import { useEffect, useState } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Pencil, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { api } from "../../shared/api";
import { DeleteConfirmationDialog } from "../../shared/DeleteConfirmationDialog";
import type { Client, Post, Session } from "../../shared/types";
import { Arrow, ErrorNotice, Loading, message, Plus } from "../../shared/ui";
import { AppHeader } from "../layout/AppHeader";

import { ClientDialog } from "../clients/ClientDialog";
import { PostDialog } from "./PostDialog";
import { PostList } from "./PostList";

export function ClientPostsPage({
  clientId,
  session,
  onLogout,
}: {
  clientId: string;
  session: Session;
  onLogout: () => void;
}) {
  const navigate = useNavigate();
  const [client, setClient] = useState<Client | null>(null);
  const [posts, setPosts] = useState<Post[]>([]);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editClientOpen, setEditClientOpen] = useState(false);
  const [deleteClientOpen, setDeleteClientOpen] = useState(false);
  const [deletingClient, setDeletingClient] = useState(false);
  const [loadingClient, setLoadingClient] = useState(true);
  const [loadingPosts, setLoadingPosts] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    setLoadingClient(true);
    api
      .client(clientId)
      .then(setClient)
      .catch((err) => setError(message(err)))
      .finally(() => setLoadingClient(false));
  }, [clientId]);

  useEffect(() => {
    setLoadingPosts(true);
    const timer = window.setTimeout(() => {
      api
        .posts({ clientId })
        .then((response) => setPosts(response.posts))
        .catch((err) => setError(message(err)))
        .finally(() => setLoadingPosts(false));
    }, 180);
    return () => window.clearTimeout(timer);
  }, [clientId]);

  function postCreated(post: Post) {
    setPosts((current) =>
      [...current, post].sort((a, b) =>
        a.deliveryAt.localeCompare(b.deliveryAt),
      ),
    );
    setClient((current) =>
      current ? { ...current, postCount: current.postCount + 1 } : current,
    );
    setDialogOpen(false);
  }

  async function deleteClient() {
    if (!client) return;
    setDeletingClient(true);
    setError("");
    try {
      await api.deleteClient(client.id);
      toast.success("Cliente excluído definitivamente.");
      await navigate({ to: "/clientes" });
    } catch (err) {
      setError(message(err));
      setDeleteClientOpen(false);
    } finally {
      setDeletingClient(false);
    }
  }

  if (loadingClient) return <Loading label="Abrindo o cliente" />;

  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppHeader session={session} onLogout={onLogout} />
      <main className="mx-auto w-[min(1320px,92vw)] py-10 sm:py-8">
        <Link
          className="mb-10 inline-flex items-center gap-2 font-mono text-label uppercase tracking-widest text-muted-foreground hover:text-primary"
          to="/clientes"
        >
          <span aria-hidden="true">←</span> Todos os clientes
        </Link>
        {error && !client ? (
          <section className="flex min-h-96 flex-col items-center justify-center gap-5 text-center">
            <ErrorNotice>{error}</ErrorNotice>
            <h1 className="text-3xl font-bold">
              Não foi possível abrir este cliente.
            </h1>
            <Link
              className="inline-flex h-11 items-center gap-2 rounded-md bg-primary px-5 text-sm font-semibold text-primary-foreground hover:bg-primary/90"
              to="/clientes"
            >
              Voltar para a carteira <Arrow />
            </Link>
          </section>
        ) : client ? (
          <>
            <header className="flex flex-col items-start align-middle justify-between gap-8 sm:flex-row sm:items-end">
              <h1 className="mt-3 text-5xl font-bold tracking-display sm:text-6xl">
                {client.name}
              </h1>
              <div className="flex w-full flex-col gap-3 sm:w-auto">
                <Button
                  disabled={!session.workspace.canWrite}
                  onClick={() => setDialogOpen(true)}
                >
                  Nova entrega <Plus />
                </Button>
                <Link to="/times" className="text-sm text-primary underline">
                  Convidar para o time
                </Link>
                <div className="grid grid-cols-2 gap-3">
                  <Button
                    disabled={!session.workspace.canWrite}
                    variant="outline"
                    onClick={() => setEditClientOpen(true)}
                  >
                    <Pencil className="size-4" /> Editar
                  </Button>
                  <Button
                    disabled={
                      !session.workspace.canWrite ||
                      session.workspace.role !== "owner"
                    }
                    variant="outline"
                    className="border-destructive/60 text-destructive-foreground hover:bg-destructive"
                    onClick={() => setDeleteClientOpen(true)}
                  >
                    <Trash2 className="size-4" /> Excluir
                  </Button>
                </div>
              </div>
            </header>
            {error && (
              <div className="mb-5">
                <ErrorNotice>{error}</ErrorNotice>
              </div>
            )}
            {loadingPosts ? (
              <Loading label="Buscando posts" compact />
            ) : (
              <PostList
                canEdit={session.workspace.canWrite}
                posts={posts}
                onDeleted={(post) => {
                  setPosts((current) =>
                    current.filter((item) => item.id !== post.id),
                  );
                  setClient((current) =>
                    current
                      ? {
                          ...current,
                          postCount: Math.max(0, current.postCount - 1),
                        }
                      : current,
                  );
                }}
              />
            )}
            {dialogOpen && (
              <PostDialog
                client={client}
                onClose={() => setDialogOpen(false)}
                onCreated={postCreated}
              />
            )}
            {editClientOpen && (
              <ClientDialog
                client={client}
                onClose={() => setEditClientOpen(false)}
                onSaved={(updated) => {
                  setClient(updated);
                  setEditClientOpen(false);
                  toast.success("Cliente atualizado.");
                }}
              />
            )}
            <DeleteConfirmationDialog
              open={deleteClientOpen}
              title={`Excluir ${client.name}?`}
              description={`Esta ação é permanente e também excluirá ${client.postCount} ${client.postCount === 1 ? "entrega" : "entregas"}, comentários, aprovações, links compartilhados e arquivos deste cliente.`}
              confirmLabel="Excluir cliente"
              busy={deletingClient}
              onOpenChange={setDeleteClientOpen}
              onConfirm={() => void deleteClient()}
            />
          </>
        ) : null}
      </main>
    </div>
  );
}
