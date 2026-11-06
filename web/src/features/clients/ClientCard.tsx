import { Link } from "@tanstack/react-router";
import type { Client } from "../../shared/types";
import { Arrow, initials } from "../../shared/ui";

export function ClientCard({
  client,
  index,
}: {
  client: Client;
  index: number;
}) {
  return (
    <Link
      className="grid min-h-72 grid-cols-[1fr_auto] grid-rows-[auto_1fr_auto] gap-6 rounded-xl border border-border bg-background/60 p-6 transition hover:-translate-y-1 hover:border-primary hover:shadow-2xl"
      to="/clientes/$clientId"
      params={{ clientId: client.id }}
    >
      <span className="font-mono text-2xl font-light text-muted-foreground">
        {String(index + 1).padStart(2, "0")}
      </span>
      <span className="grid size-14 place-items-center rounded-xl bg-primary font-mono text-sm font-bold text-primary-foreground">
        {initials(client.name)}
      </span>
      <div className="col-span-2 self-end">
        <span className="font-mono text-label font-medium tracking-label text-primary">
          CLIENTE
        </span>
        <h2 className="mt-2 text-3xl font-bold tracking-tight">
          {client.name}
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          {client.contact || "Contato não informado"}
        </p>
      </div>
      <footer className="col-span-2 flex items-center justify-between border-t border-border pt-4 font-mono text-label uppercase tracking-wider text-muted-foreground">
        <span>
          {client.postCount}{" "}
          {client.postCount === 1 ? "entrega" : "entregas"}
        </span>
        <span className="flex items-center gap-2 text-foreground">
          Acessar <Arrow />
        </span>
      </footer>
    </Link>
  );
}
