import { useEffect, useState, useRef } from "react";
import { Link } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useSession } from "../auth/SessionProvider";
import { AppHeader } from "../layout/AppHeader";
import { ErrorNotice, Loading, message } from "../../shared/ui";
import type { Post } from "../../shared/types";
import {
  teamsApi,
  roleLabel,
  type Team,
  type Account,
  type Member,
  type Invitation,
} from "./api";
import { BillingPanel } from "./BillingPanel";
import { api } from "../../shared/api";
import { RoundsPanel } from "./RoundsPanel";
export function TeamsPage() {
  const { session, setSession } = useSession();
  const [teams, setTeams] = useState<Team[]>([]);
  const [account, setAccount] = useState<Account | null>(null);
  const [members, setMembers] = useState<Member[]>([]);
  const [invitations, setInvitations] = useState<Invitation[]>([]);
  const [posts, setPosts] = useState<Post[]>([]);
  const [postId, setPostId] = useState("");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("reviewer");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [loading, setLoading] = useState(true);
  const activeTeam = useRef(session?.workspace.id);
  activeTeam.current = session?.workspace.id;
  const selected = teams.find((t) => t.id === session?.workspace.id);
  async function refresh() {
    const expectedTeam = session?.workspace.id;
    const [t, a] = await Promise.all([teamsApi.teams(), teamsApi.account()]);
    if (activeTeam.current !== expectedTeam) return;
    setTeams(t.teams);
    setAccount(a);
    if (session?.workspace.id) {
      const [m, p] = await Promise.all([
        teamsApi.members(session.workspace.id),
        teamsApi.posts(),
      ]);
      const nextInvitations =
        session.workspace.role === "owner"
          ? (await teamsApi.invitations(session.workspace.id)).invitations
          : [];
      if (activeTeam.current !== expectedTeam) return;
      setMembers(m.members);
      setPosts(p.posts);
      setInvitations(nextInvitations);
    } else {
      setMembers([]);
      setPosts([]);
    }
  }
  useEffect(() => {
    let live = true;
    setLoading(true);
    setPostId("");
    setError("");
    refresh()
      .catch((e) => {
        if (live) setError(message(e));
      })
      .finally(() => {
        if (live) setLoading(false);
      });
    return () => {
      live = false;
    };
  }, [session?.workspace.id]);
  async function act(fn: () => Promise<unknown>) {
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await fn();
      await refresh();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  if (!session) return null;
  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppHeader session={session} onLogout={() => setSession(null)} />
      <main className="mx-auto max-w-6xl px-5 py-10 sm:px-10">
        <p className="font-mono text-xs uppercase tracking-widest text-primary">
          Seu espaço de colaboração
        </p>
        <h1 className="mt-3 text-4xl font-semibold">Meus times</h1>
        <p className="mt-3 text-muted-foreground">
          Clientes e criadores, juntos no mesmo processo. Escolha um time para
          acompanhar as entregas.
        </p>
        {error && (
          <div className="mt-5">
            <ErrorNotice>{error}</ErrorNotice>
          </div>
        )}
        {notice && (
          <p
            role="status"
            className="mt-5 rounded-lg border border-primary/30 p-4"
          >
            {notice}
          </p>
        )}
        <div className="mt-8 grid gap-5 md:grid-cols-[1.6fr_1fr]">
          <section className="grid content-start gap-3">
            {teams.map((t) => (
              <button
                disabled={busy}
                onClick={() =>
                  void act(async () => {
                    setSession(await teamsApi.select(t.id));
                  })
                }
                key={t.id}
                className={`flex items-center justify-between rounded-xl border p-5 text-left transition hover:border-primary ${selected?.id === t.id ? "border-primary bg-primary/5" : "border-border bg-card"}`}
              >
                <div>
                  <h2 className="font-semibold">{t.name}</h2>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {roleLabel[t.role]}
                  </p>
                </div>
                <span className="text-sm text-primary">
                  {selected?.id === t.id ? "Selecionado" : "Abrir →"}
                </span>
              </button>
            ))}
            {!loading && !teams.length && (
              <p className="rounded-xl border border-dashed border-border p-6">
                Você ainda não participa de nenhum time. Aceite um convite
                recebido por e-mail ou ative um plano para criar o seu.
              </p>
            )}
          </section>
          <section className="rounded-xl border border-border bg-card p-5">
            <h2 className="text-lg font-semibold">Seu plano</h2>
            {loading && !account ? (
              <p className="mt-3 text-sm text-muted-foreground">
                Carregando plano…
              </p>
            ) : account?.plan ? (
              <>
                <p className="mt-3">{account.plan.title}</p>
                <p className="mt-1 text-sm text-muted-foreground">
                  {account.ownedTeams}{" "}
                  {account.ownedTeams === 1 ? "time próprio" : "times próprios"}
                  . Você pode criar novos times sem limite de quantidade.
                </p>
                {account.endsAt && (
                  <p className="mt-2 text-sm">
                    Válido até{" "}
                    {new Date(account.endsAt).toLocaleDateString("pt-BR")}
                  </p>
                )}
              </>
            ) : account && account.ownedTeams > 0 ? (
              <p className="mt-3 text-sm text-muted-foreground">
                Seu plano não está ativo. Seus times continuam disponíveis para
                consulta.
              </p>
            ) : (
              <p className="mt-3 text-sm text-muted-foreground">
                Conta convidada gratuita. Você pode revisar e colaborar nos
                times que convidarem você. Assine um plano para criar seus
                próprios times.
              </p>
            )}
            <BillingPanel
              hasPlan={!!account?.plan}
              onChange={async () => {
                await refresh();
                setSession(await api.session());
              }}
            />
            {account?.canCreate && (
              <form
                className="mt-5 grid gap-3"
                onSubmit={(e) => {
                  e.preventDefault();
                  void act(async () => {
                    const team = await teamsApi.create(name);
                    setName("");
                    setSession(await teamsApi.select(team.id));
                  });
                }}
              >
                <label className="grid gap-2 text-sm">
                  Nome do novo time
                  <Input
                    value={name}
                    minLength={2}
                    maxLength={100}
                    required
                    placeholder="Ex.: Marca da Ana"
                    onChange={(e) => setName(e.target.value)}
                  />
                </label>
                <Button disabled={busy}>Criar time</Button>
              </form>
            )}
          </section>
        </div>
        {loading && <Loading label="Abrindo seus times" />}
        {selected && !loading && (
          <>
            <section className="mt-9 rounded-xl border border-border bg-card p-5">
              <div className="flex flex-wrap justify-between gap-3">
                <h2 className="text-xl font-semibold">
                  Pessoas em {selected.name}
                </h2>
                {selected.role !== "reviewer" && (
                  <Link to="/" className="text-sm text-primary underline">
                    {session.workspace.canWrite
                      ? "Gerenciar entregas →"
                      : "Consultar entregas →"}
                  </Link>
                )}
              </div>
              <ul className="mt-4 divide-y divide-border">
                {members.map((m) => (
                  <li
                    key={m.id}
                    className="flex flex-wrap items-center justify-between gap-3 py-3"
                  >
                    <div>
                      <p className="font-medium">
                        {m.name}{" "}
                        <span className="ml-2 text-xs text-muted-foreground">
                          {roleLabel[m.role]}
                        </span>
                      </p>
                      <p className="text-sm text-muted-foreground">{m.email}</p>
                    </div>
                    {selected.role === "owner" &&
                      session.workspace.canWrite &&
                      m.role !== "owner" && (
                        <Button
                          variant="outline"
                          disabled={busy}
                          onClick={() => {
                            if (window.confirm(`Remover ${m.name} deste time?`))
                              void act(() =>
                                teamsApi.remove(selected.id, m.id),
                              );
                          }}
                        >
                          Remover
                        </Button>
                      )}
                  </li>
                ))}
              </ul>
              {selected.role === "owner" && session.workspace.canWrite && (
                <>
                  <form
                    className="mt-5 grid items-end gap-3 rounded-lg border border-border p-4 sm:grid-cols-[1fr_auto_auto]"
                    onSubmit={(e) => {
                      e.preventDefault();
                      void act(async () => {
                        await teamsApi.invite(selected.id, email, role);
                        setEmail("");
                        setNotice(
                          "Convite criado. O e-mail será enviado e você pode acompanhar o status abaixo.",
                        );
                      });
                    }}
                  >
                    <label className="grid gap-2 text-sm">
                      Convidar por e-mail
                      <Input
                        type="email"
                        value={email}
                        maxLength={254}
                        required
                        placeholder="cliente@exemplo.com"
                        onChange={(e) => setEmail(e.target.value)}
                      />
                    </label>
                    <label className="grid gap-2 text-sm">
                      Papel
                      <select
                        value={role}
                        onChange={(e) => setRole(e.target.value)}
                        className="h-10 rounded-md border border-border bg-background px-3"
                      >
                        <option value="reviewer">Revisor</option>
                        <option value="creator">Criador</option>
                      </select>
                    </label>
                    <Button disabled={busy}>Enviar convite</Button>
                  </form>
                  <p className="mt-2 text-xs text-muted-foreground">
                    Revisores veem as entregas liberadas. Criadores também podem
                    preparar entregas e iniciar rodadas.
                  </p>
                  {invitations.length > 0 && (
                    <details className="mt-5">
                      <summary className="cursor-pointer text-sm font-medium">
                        Convites enviados
                      </summary>
                      <ul className="mt-3 grid gap-3">
                        {invitations.map((i) => (
                          <li
                            key={i.id}
                            className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border p-3 text-sm"
                          >
                            <div>
                              <p>{i.email}</p>
                              <p className="text-xs text-muted-foreground">
                                {i.status === "pending"
                                  ? i.sentAt
                                    ? "E-mail enviado · aguardando aceite"
                                    : "Na fila de envio"
                                  : i.status === "accepted"
                                    ? "Aceito"
                                    : i.status === "expired"
                                      ? "Expirado"
                                      : "Revogado"}
                              </p>
                            </div>
                            {i.status === "pending" && (
                              <div className="flex gap-2">
                                <Button
                                  variant="outline"
                                  disabled={busy}
                                  onClick={() =>
                                    void act(async () => {
                                      await teamsApi.invite(
                                        selected.id,
                                        i.email,
                                        i.role,
                                      );
                                      setNotice(
                                        "Novo convite criado. O link anterior foi invalidado.",
                                      );
                                    })
                                  }
                                >
                                  Reenviar
                                </Button>
                                <Button
                                  variant="outline"
                                  disabled={busy}
                                  onClick={() =>
                                    void act(() =>
                                      teamsApi.revoke(selected.id, i.id),
                                    )
                                  }
                                >
                                  Revogar
                                </Button>
                              </div>
                            )}
                          </li>
                        ))}
                      </ul>
                    </details>
                  )}
                </>
              )}
            </section>
            <section className="mt-9">
              <h2 className="text-2xl font-semibold">Entregas do time</h2>
              <p className="mt-2 text-sm text-muted-foreground">
                Aqui aparecem somente as entregas que você pode acompanhar.
              </p>
              <div className="mt-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {posts.map((p) => (
                  <button
                    key={p.id}
                    onClick={() => setPostId(p.id)}
                    className={`rounded-xl border bg-card p-5 text-left ${postId === p.id ? "border-primary" : "border-border"}`}
                  >
                    <h3 className="font-semibold">{p.title}</h3>
                    <p className="mt-2 text-sm text-muted-foreground">
                      {p.categoryName} · {p.pieces.length}{" "}
                      {p.pieces.length === 1 ? "peça" : "peças"} ·{" "}
                      {p.cycle === "closed" ? "Fechada · " : ""}
                      {p.status === "approved"
                        ? "Aprovada"
                        : p.status === "changes_requested"
                          ? "Alterações solicitadas"
                          : p.status === "draft"
                            ? "Rascunho"
                            : "Em revisão"}
                    </p>
                    <p className="mt-3 text-sm text-primary">
                      Acompanhar revisão →
                    </p>
                  </button>
                ))}
              </div>
              {!posts.length && (
                <p className="mt-5 text-muted-foreground">
                  Nenhuma entrega disponível ainda.
                </p>
              )}
              {postId && (
                <RoundsPanel
                  key={postId}
                  postId={postId}
                  session={session}
                  onChanged={() => {
                    void teamsApi
                      .posts()
                      .then((p) => setPosts(p.posts))
                      .catch((e) => setError(message(e)));
                  }}
                />
              )}
            </section>
          </>
        )}
      </main>
    </div>
  );
}
