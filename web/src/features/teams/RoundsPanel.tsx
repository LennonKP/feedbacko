import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import type { Session } from "../../shared/types";
import { ErrorNotice, message } from "../../shared/ui";
import { teamsApi, type Member, type Round, type RoundInput } from "./api";
const resultLabel = {
  pending: "Aguardando aprovações",
  approved: "Aprovada",
  changes_requested: "Alterações solicitadas",
};
export function RoundsPanel({
  postId,
  session,
  canEdit = false,
  onChanged,
  cycle,
}: {
  postId: string;
  session: Session;
  canEdit?: boolean;
  cycle?: "draft" | "sent" | "closed";
  onChanged?: () => void;
}) {
  const [rounds, setRounds] = useState<Round[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [selected, setSelected] = useState("");
  const [reason, setReason] = useState("");
  const [text, setText] = useState("");
  const [piece, setPiece] = useState("");
  const [settings, setSettings] = useState<RoundInput>({
    policy: "all",
    approvers: [],
    visibility: "team",
    viewers: [],
  });
  async function refresh() {
    const { rounds: next } = await teamsApi.rounds(postId);
    setRounds(next);
  }
  useEffect(() => {
    let live = true;
    Promise.all([
      teamsApi.rounds(postId),
      teamsApi.members(session.workspace.id),
    ])
      .then(([r, m]) => {
        if (live) {
          setRounds(r.rounds);
          setMembers(m.members);
          setSelected("");
          setPiece("");
        }
      })
      .catch((e) => {
        if (live) setError(message(e));
      });
    return () => {
      live = false;
    };
  }, [postId, session.workspace.id]);
  async function act(fn: () => Promise<unknown>) {
    setBusy(true);
    setError("");
    try {
      await fn();
      await refresh();
      setSelected("");
      setReason("");
      setText("");
      onChanged?.();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  const current = rounds.find((r) => r.id === selected) ?? rounds[0];
  const active = !!current && !current.closedAt && session.workspace.canWrite;
  const required = current?.participants.some(
    (p) => p.id === session.user.id && p.required && p.active,
  );
  const toggle = (key: "approvers" | "viewers", id: string) =>
    setSettings((s) => ({
      ...s,
      [key]: s[key].includes(id)
        ? s[key].filter((x) => x !== id)
        : [...s[key], id],
    }));
  return (
    <section className="mt-8 rounded-xl border border-border bg-card p-5 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold">Revisões e aprovações</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            Cada rodada preserva as peças, as regras e as decisões de quem
            revisou.
          </p>
        </div>
        {current && (
          <select
            aria-label="Rodada de revisão"
            value={current.id}
            onChange={(e) => {
              setSelected(e.target.value);
              setPiece("");
            }}
            className="rounded-md border border-border bg-background p-2"
          >
            {rounds.map((r) => (
              <option key={r.id} value={r.id}>
                Rodada {r.number}
                {r.closedAt ? " · encerrada" : ""}
              </option>
            ))}
          </select>
        )}
      </div>
      <button
        type="button"
        className="mt-4 text-sm text-primary underline"
        disabled={busy}
        onClick={() => void act(async () => undefined)}
      >
        Atualizar revisão
      </button>
      {error && (
        <div className="mt-4">
          <ErrorNotice>{error}</ErrorNotice>
        </div>
      )}
      {canEdit && (
        <details className="mt-5 rounded-lg border border-border p-4">
          <summary className="cursor-pointer font-medium">
            Enviar uma nova rodada
          </summary>
          <p className="mt-2 text-sm text-muted-foreground">
            Uma nova rodada encerra a anterior e começa sem aprovações. Salve
            suas alterações antes de enviar.
          </p>
          <label className="mt-4 grid gap-2 text-sm">
            Quem precisa aprovar?
            <select
              value={settings.policy}
              onChange={(e) =>
                setSettings({
                  ...settings,
                  policy: e.target.value as RoundInput["policy"],
                })
              }
              className="rounded-md border bg-background p-2"
            >
              <option value="all">Todos os membros atuais</option>
              <option value="specific">Pessoas específicas</option>
            </select>
          </label>
          {settings.policy === "specific" && (
            <div className="mt-3 grid gap-2">
              {members.map((m) => (
                <label key={m.id} className="flex gap-2 text-sm">
                  <input
                    type="checkbox"
                    checked={settings.approvers.includes(m.id)}
                    onChange={() => toggle("approvers", m.id)}
                  />
                  {m.name}
                </label>
              ))}
            </div>
          )}
          <label className="mt-4 grid gap-2 text-sm">
            Quem pode acompanhar?
            <select
              value={settings.visibility}
              onChange={(e) =>
                setSettings({
                  ...settings,
                  visibility: e.target.value as RoundInput["visibility"],
                })
              }
              className="rounded-md border bg-background p-2"
            >
              <option value="team">Todo o time</option>
              <option value="specific">Pessoas específicas</option>
            </select>
          </label>
          {settings.visibility === "specific" && (
            <>
              <p className="mt-2 text-xs text-muted-foreground">
                O dono, quem envia e os aprovadores sempre terão acesso.
              </p>
              <div className="mt-3 grid gap-2">
                {members.map((m) => (
                  <label key={m.id} className="flex gap-2 text-sm">
                    <input
                      type="checkbox"
                      checked={settings.viewers.includes(m.id)}
                      onChange={() => toggle("viewers", m.id)}
                    />
                    {m.name}
                  </label>
                ))}
              </div>
            </>
          )}
          <Button
            className="mt-4"
            disabled={
              busy ||
              cycle === "closed" ||
              (settings.policy === "specific" && !settings.approvers.length)
            }
            onClick={() => void act(() => teamsApi.start(postId, settings))}
          >
            Enviar rodada para revisão
          </Button>
        </details>
      )}
      {!current ? (
        <p className="mt-6 text-muted-foreground">
          Ainda não há rodadas de revisão.
        </p>
      ) : (
        <>
          <p role="status" className="mt-6 text-lg font-semibold text-primary">
            {resultLabel[current.result]}
            {current.closedAt ? " · rodada encerrada" : ""}
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Enviada em {new Date(current.createdAt).toLocaleString("pt-BR")} ·{" "}
            {current.policy === "all"
              ? "Aprovação de todos os membros na data do envio"
              : "Aprovação de pessoas específicas"}
          </p>
          <div className="mt-4 flex flex-wrap gap-2">
            {current.participants
              .filter((p) => p.required)
              .map((p) => {
                const latest = current.decisions
                  .filter((d) => d.userId === p.id)
                  .at(-1);
                return (
                  <span
                    className="rounded-full border border-border px-3 py-1 text-xs"
                    key={p.id}
                  >
                    {p.name}:{" "}
                    {latest
                      ? latest.decision === "approved"
                        ? "aprovou"
                        : "pediu alterações"
                      : "pendente"}
                    {!p.active ? " · removido do time" : ""}
                  </span>
                );
              })}
          </div>
          <div className="mt-6 grid gap-5 sm:grid-cols-2">
            {current.post.pieces.map((p) => (
              <div
                key={p.id}
                className="overflow-hidden rounded-lg border border-border"
              >
                {p.mediaType.startsWith("video/") ? (
                  <video
                    controls
                    src={p.mediaPath}
                    className="max-h-80 w-full bg-background"
                  />
                ) : (
                  <img
                    src={p.mediaPath}
                    alt={p.description || `Peça ${p.position}`}
                    className="max-h-80 w-full object-contain"
                  />
                )}
                <p className="p-3 text-sm">
                  {p.description || `Peça ${p.position}`}
                </p>
              </div>
            ))}
          </div>
          {active && required && (
            <div className="mt-6 rounded-lg border border-primary/30 p-4">
              <label className="grid gap-2 text-sm">
                Sua avaliação
                <Textarea
                  value={reason}
                  maxLength={5000}
                  onChange={(e) => setReason(e.target.value)}
                  placeholder="Observação ou motivo (opcional)"
                />
              </label>
              <div className="mt-3 flex flex-wrap gap-3">
                <Button
                  disabled={busy}
                  onClick={() =>
                    void act(() =>
                      teamsApi.decide(current.id, "approved", reason),
                    )
                  }
                >
                  Aprovar
                </Button>
                <Button
                  variant="outline"
                  disabled={busy}
                  onClick={() =>
                    void act(() =>
                      teamsApi.decide(current.id, "changes_requested", reason),
                    )
                  }
                >
                  Solicitar alterações
                </Button>
              </div>
              <p className="mt-3 text-xs text-muted-foreground">
                Você pode mudar de opinião enquanto a rodada estiver aberta.
                Suas decisões anteriores permanecem no histórico.
              </p>
            </div>
          )}
          <h3 className="mt-7 font-semibold">Conversa sobre as peças</h3>
          <div className="mt-3 grid gap-3">
            {current.comments.map((c) => (
              <div
                key={c.id}
                className="rounded-md border border-border p-3 text-sm"
              >
                <strong>{c.author}</strong>
                <span className="ml-2 text-xs text-muted-foreground">
                  Peça{" "}
                  {
                    current.post.pieces.find((p) => p.id === c.pieceId)
                      ?.position
                  }{" "}
                  · {new Date(c.createdAt).toLocaleString("pt-BR")}
                </span>
                <p className="mt-2 whitespace-pre-wrap">{c.text}</p>
              </div>
            ))}
          </div>
          {active && (
            <form
              className="mt-4 grid gap-3"
              onSubmit={(e) => {
                e.preventDefault();
                void act(() =>
                  teamsApi.comment(
                    current.id,
                    piece || current.post.pieces[0].id,
                    text,
                  ),
                );
              }}
            >
              <label className="grid gap-2 text-sm">
                Peça
                <select
                  className="rounded-md border bg-background p-2"
                  value={piece || current.post.pieces[0]?.id}
                  onChange={(e) => setPiece(e.target.value)}
                >
                  {current.post.pieces.map((p) => (
                    <option value={p.id} key={p.id}>
                      Peça {p.position}
                    </option>
                  ))}
                </select>
              </label>
              <label className="grid gap-2 text-sm">
                Comentário
                <Textarea
                  value={text}
                  minLength={2}
                  maxLength={5000}
                  required
                  onChange={(e) => setText(e.target.value)}
                />
              </label>
              <Button disabled={busy || text.trim().length < 2}>
                Comentar
              </Button>
            </form>
          )}
          <h3 className="mt-7 font-semibold">Histórico de decisões</h3>
          {!current.decisions.length && (
            <p className="mt-2 text-sm text-muted-foreground">
              Ninguém decidiu ainda.
            </p>
          )}
          <ol className="mt-3 grid gap-3">
            {[...current.decisions].reverse().map((d) => (
              <li
                key={d.sequence}
                className="border-l-2 border-primary/40 pl-4 text-sm"
              >
                <p>
                  <strong>{d.author}</strong>{" "}
                  {d.decision === "approved"
                    ? "aprovou"
                    : "solicitou alterações"}{" "}
                  · {new Date(d.createdAt).toLocaleString("pt-BR")}
                </p>
                {d.reason && (
                  <p className="mt-1 whitespace-pre-wrap text-muted-foreground">
                    {d.reason}
                  </p>
                )}
              </li>
            ))}
          </ol>
          {canEdit && current.id === rounds[0]?.id && (
            <div className="mt-6 flex flex-wrap gap-3">
              <Button
                disabled={busy || cycle === "draft"}
                variant="outline"
                onClick={() => void act(() => teamsApi.cycle(postId, "draft"))}
              >
                Voltar ao rascunho para editar
              </Button>
              <Button
                disabled={busy || (!active && cycle !== "closed")}
                variant="outline"
                onClick={() =>
                  void act(() =>
                    teamsApi.cycle(postId, active ? "closed" : "sent"),
                  )
                }
              >
                {active ? "Fechar entrega" : "Reabrir última rodada"}
              </Button>
            </div>
          )}
        </>
      )}
    </section>
  );
}
