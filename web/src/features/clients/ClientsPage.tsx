import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { api } from "../../shared/api";
import type { Client, Session } from "../../shared/types";
import { ErrorNotice, Loading, message, Plus } from "../../shared/ui";
import { AppHeader } from "../layout/AppHeader";
import { ClientCard } from "./ClientCard";
import { ClientDialog } from "./ClientDialog";

export function ClientsPage({
  session,
  onLogout,
}: {
  session: Session;
  onLogout: () => void;
}) {
  const [clients, setClients] = useState<Client[]>([]);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .clients()
      .then((response) => setClients(response.clients))
      .catch((err) => setError(message(err)))
      .finally(() => setLoading(false));
  }, []);

  function clientCreated(client: Client) {
    setClients((current) =>
      [...current, client].sort((a, b) => a.name.localeCompare(b.name)),
    );
    setDialogOpen(false);
  }

  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppHeader session={session} onLogout={onLogout} />
      <main className="mx-auto w-[min(1320px,92vw)] py-12 sm:py-16">
        <header className="flex flex-col items-start justify-between gap-8 border-b border-border pb-10 sm:flex-row sm:items-end">
          <div>
            <span className="font-mono text-label font-medium tracking-label text-primary">
              CARTEIRA DE CLIENTES
            </span>
            <h1 className="mt-4 max-w-3xl text-5xl font-bold tracking-display sm:text-6xl lg:text-7xl">
              Para quem vamos criar?
            </h1>
            <p className="mt-3 text-muted-foreground">
              Escolha um cliente para acessar suas entregas e revisões.
            </p>
          </div>
          <Button
            disabled={!session.workspace.canWrite}
            className="w-full sm:w-auto"
            onClick={() => setDialogOpen(true)}
          >
            Novo cliente <Plus />
          </Button>
        </header>
        {error && (
          <div className="mt-6">
            <ErrorNotice>{error}</ErrorNotice>
          </div>
        )}
        {loading ? (
          <Loading label="Buscando clientes" compact />
        ) : clients.length ? (
          <section
            className="grid gap-5 pt-8 md:grid-cols-2 xl:grid-cols-3"
            aria-label="Clientes"
          >
            {clients.map((client, index) => (
              <ClientCard key={client.id} client={client} index={index} />
            ))}
          </section>
        ) : (
          <section className="flex min-h-96 flex-col items-center justify-center text-center">
            <span className="text-3xl text-primary">✦</span>
            <h2 className="mt-3 text-3xl font-bold">
              Sua carteira ainda está vazia.
            </h2>
            <p className="mb-6 mt-2 text-muted-foreground">
              Cadastre o primeiro cliente para começar a organizar as entregas.
            </p>
            <Button
              disabled={!session.workspace.canWrite}
              onClick={() => setDialogOpen(true)}
            >
              Cadastrar cliente
            </Button>
          </section>
        )}
      </main>
      {dialogOpen && (
        <ClientDialog
          onClose={() => setDialogOpen(false)}
          onSaved={clientCreated}
        />
      )}
    </div>
  );
}
