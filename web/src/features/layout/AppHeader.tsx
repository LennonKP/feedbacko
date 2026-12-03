import { Link, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { toast } from "sonner";
import { api } from "../../shared/api";
import type { Session } from "../../shared/types";
import { Brand, ExitIcon } from "../../shared/ui";

export function AppHeader({
  session,
  onLogout,
}: {
  session: Session;
  onLogout: () => void;
}) {
  const navigate = useNavigate();

  const [leaving, setLeaving] = useState(false);

  async function logout() {
    setLeaving(true);
    try {
      await api.logout();
    } catch {
      toast.error("Não foi possível sair. Tente novamente.");
      setLeaving(false);
      return;
    }
    onLogout();
    void navigate({ to: "/entrar", replace: true });
  }

  return (
    <header className="flex h-20 items-center justify-between border-b border-border bg-background px-5 text-foreground sm:px-10 lg:px-16">
      <Brand />
      <div className="flex items-center gap-3">
        <Link
          to="/times"
          className="hidden h-10 items-center gap-2 rounded-full border border-border px-4 font-mono text-xs uppercase tracking-widest sm:flex"
        >
          <span className="size-2 rounded-full bg-success shadow-glow" />
          {session.workspace.name || "Meus times"}
        </Link>
        <Link to="/times" className="text-sm text-primary sm:hidden">
          Times
        </Link>
        <button
          className="grid size-10 place-items-center rounded-full border border-border text-muted-foreground transition hover:border-primary hover:text-primary disabled:opacity-50"
          type="button"
          onClick={logout}
          disabled={leaving}
          aria-busy={leaving}
          aria-label="Sair"
        >
          <ExitIcon />
        </button>
      </div>
    </header>
  );
}
