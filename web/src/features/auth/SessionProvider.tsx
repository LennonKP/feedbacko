import { createContext, useContext, useEffect, useState } from "react";
import { api, setRequestTeam } from "../../shared/api";
import type { Session } from "../../shared/types";

type SessionState = {
  session: Session | null;
  loading: boolean;
  setSession: (session: Session | null) => void;
};

const SessionContext = createContext<SessionState | null>(null);

export function SessionProvider({ children }: { children: React.ReactNode }) {
  const [session, updateSession] = useState<Session | null>(null);
  const setSession = (next: Session | null) => {
    setRequestTeam(next?.workspace.id ?? "");
    updateSession(next);
  };
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api
      .session()
      .then(setSession)
      .catch(() => setSession(null))
      .finally(() => setLoading(false));
  }, []);

  return (
    <SessionContext.Provider value={{ session, loading, setSession }}>
      {children}
    </SessionContext.Provider>
  );
}

export function useSession() {
  const context = useContext(SessionContext);
  if (!context)
    throw new Error("useSession deve ser usado dentro de SessionProvider");
  return context;
}
