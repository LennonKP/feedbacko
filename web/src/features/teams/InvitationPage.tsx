import { useEffect, useState } from "react";
import { Navigate } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api } from "../../shared/api";
import { Brand, ErrorNotice, Loading, message } from "../../shared/ui";
import { useSession } from "../auth/SessionProvider";
import { teamsApi, roleLabel, type Invitation } from "./api";
export function InvitationPage() {
  const { session, loading, setSession } = useSession();
  const [token] = useState(() => window.location.hash.slice(1));
  const [invitation, setInvitation] = useState<Invitation | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [existing, setExisting] = useState(false);
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [done, setDone] = useState(false);
  useEffect(() => {
    teamsApi
      .preview(token)
      .then(setInvitation)
      .catch((e) => setError(message(e)));
  }, [token]);
  if (done) return <Navigate to="/times" replace />;
  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      if (!session && existing) {
        setSession(await api.login(invitation!.email, password));
        setPassword("");
        return;
      }
      setSession(await teamsApi.accept(token, name, password));
      window.history.replaceState(null, "", "/convite");
      setDone(true);
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <main className="grid min-h-screen place-items-center bg-background p-6 text-foreground">
      <section className="w-full max-w-lg rounded-2xl border border-border bg-card p-7 sm:p-10">
        <Brand />
        <p className="mt-8 font-mono text-xs uppercase tracking-widest text-primary">
          Você foi convidado
        </p>
        <h1 className="mt-3 text-3xl font-semibold">
          Um espaço para criar juntos.
        </h1>
        {error && (
          <div className="mt-5">
            <ErrorNotice>{error}</ErrorNotice>
          </div>
        )}
        {!invitation && !error && <Loading label="Conferindo convite" />}
        {invitation && (
          <>
            <p className="mt-4 text-muted-foreground">
              <strong className="text-foreground">{invitation.inviter}</strong>{" "}
              convidou você para{" "}
              <strong className="text-foreground">{invitation.teamName}</strong>{" "}
              como {roleLabel[invitation.role].toLowerCase()}.
            </p>
            <p className="mt-2 text-sm text-muted-foreground">
              Sua participação é gratuita. Não precisa contratar um plano.
            </p>
            {invitation.status !== "pending" &&
            invitation.status !== "accepted" ? (
              <p role="status" className="mt-6">
                Este convite{" "}
                {invitation.status === "expired" ? "expirou" : "foi revogado"}.
                Peça ao dono do time um novo convite.
              </p>
            ) : loading ? (
              <Loading label="Conferindo sua conta" />
            ) : (
              <form onSubmit={submit} className="mt-6 grid gap-4">
                <label className="grid gap-2 text-sm">
                  E-mail convidado
                  <Input value={invitation.email} readOnly type="email" />
                </label>
                {session ? (
                  <>
                    <p className="text-sm">
                      Você está conectado como {session.user.email}.
                    </p>
                    {session.user.email.toLowerCase() !==
                    invitation.email.toLowerCase() ? (
                      <Button
                        type="button"
                        variant="outline"
                        onClick={async () => {
                          await api.logout();
                          setSession(null);
                        }}
                      >
                        Entrar com o e-mail convidado
                      </Button>
                    ) : (
                      <Button disabled={busy}>
                        {busy
                          ? "Aceitando…"
                          : "Aceitar convite e entrar no time"}
                      </Button>
                    )}
                  </>
                ) : (
                  <>
                    {!existing && (
                      <label className="grid gap-2 text-sm">
                        Como podemos chamar você?
                        <Input
                          autoComplete="name"
                          value={name}
                          onChange={(e) => setName(e.target.value)}
                          minLength={2}
                          maxLength={120}
                          required
                        />
                      </label>
                    )}
                    <label className="grid gap-2 text-sm">
                      {existing ? "Sua senha" : "Crie uma senha"}
                      <Input
                        type="password"
                        autoComplete={
                          existing ? "current-password" : "new-password"
                        }
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        minLength={existing ? 1 : 12}
                        maxLength={256}
                        required
                      />
                    </label>
                    {!existing && (
                      <p className="text-xs text-muted-foreground">
                        Use pelo menos 12 caracteres. Só precisamos do seu nome
                        e senha.
                      </p>
                    )}
                    <Button disabled={busy}>
                      {busy
                        ? "Aguarde…"
                        : existing
                          ? "Entrar para aceitar"
                          : "Criar conta gratuita e aceitar"}
                    </Button>
                    <button
                      type="button"
                      className="text-sm text-primary underline"
                      onClick={() => {
                        setExisting(!existing);
                        setError("");
                        setPassword("");
                      }}
                    >
                      {existing
                        ? "Ainda não tenho conta"
                        : "Já tenho uma conta"}
                    </button>
                  </>
                )}
              </form>
            )}
          </>
        )}
      </section>
    </main>
  );
}
