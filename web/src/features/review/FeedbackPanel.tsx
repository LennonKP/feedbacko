import { useEffect, useState } from "react";
import { useForm } from "@tanstack/react-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { commentSchema, firstError } from "../../shared/schemas";
import type { Comment, Piece, Session } from "../../shared/types";
import {
  ChatIcon,
  Check,
  ErrorNotice,
  initials,
  relativeDate,
} from "../../shared/ui";

export function FeedbackPanel({
  piece,
  reviewStatus,
  session,
  busy,
  error,
  onComment,
  onDecision,
  onResolve,
}: {
  piece: Piece;
  reviewStatus: "draft" | "in_review" | "approved" | "changes_requested";
  session: Session | null;
  busy: boolean;
  error: string;
  onComment: (author: string, text: string, parentId?: string) => Promise<void>;
  onDecision: (decision: "approved" | "changes_requested") => void;
  onResolve: (commentId: string, resolved: boolean) => Promise<void>;
}) {
  const approved = reviewStatus === "approved";
  const [submitError, setSubmitError] = useState("");
  const [replyTo, setReplyTo] = useState<Comment | null>(null);
  const form = useForm({
    defaultValues: { author: "", text: "" },
    validators: { onSubmit: commentSchema },
    onSubmit: async ({ value }) => {
      setSubmitError("");
      try {
        await onComment(value.author, value.text, replyTo?.id);
        form.reset();
        setReplyTo(null);
      } catch {
        setSubmitError("Não foi possível adicionar o comentário.");
      }
    },
  });
  useEffect(() => {
    form.reset();
    setReplyTo(null);
    setSubmitError("");
  }, [piece.id]);

  const roots = piece.comments.filter((comment) => !comment.parentId);
  const replies = (id: string) =>
    piece.comments.filter((comment) => comment.parentId === id);
  const renderComment = (comment: Comment, reply = false) => (
    <div
      className={`${reply ? "ml-10 border-l border-border pl-3" : ""} mb-4 grid grid-cols-[2rem_1fr] gap-3`}
      key={comment.id}
    >
      <span className="grid size-8 place-items-center rounded-full bg-muted font-mono text-caption">
        {initials(comment.author)}
      </span>
      <div className={comment.resolved ? "opacity-60" : ""}>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="flex items-center gap-2">
            <b className="text-xs">{comment.author}</b>
            <small className="rounded-full border border-border px-2 py-0.5 font-mono text-micro uppercase text-muted-foreground">
              {comment.authorRole === "client" ? "cliente" : "designer"}
            </small>
            {comment.resolved && (
              <small className="font-mono text-micro uppercase text-success">
                Resolvido
              </small>
            )}
          </span>
          <time className="font-mono text-caption text-muted-foreground/80">
            {relativeDate(comment.createdAt)}
          </time>
        </div>
        <p className="mt-1 text-sm leading-5 text-muted-foreground">
          {comment.text}
        </p>
        {session && !reply && !approved && (
          <div className="mt-2 flex gap-3">
            <button
              type="button"
              className="text-xs text-muted-foreground hover:text-primary"
              onClick={() => setReplyTo(comment)}
            >
              Responder
            </button>
            <button
              type="button"
              className="text-xs text-muted-foreground hover:text-success"
              disabled={busy}
              onClick={() => void onResolve(comment.id, !comment.resolved)}
            >
              {comment.resolved ? "Reabrir" : "Marcar como resolvido"}
            </button>
          </div>
        )}
      </div>
    </div>
  );

  return (
    <aside className="min-h-[38rem] rounded-xl border border-border bg-card/50 p-5 sm:p-7">
      <section className="mb-6 rounded-lg border border-primary/40 bg-primary/10 p-4">
        <span className="font-mono text-caption uppercase tracking-label text-primary">
          DESCRIÇÃO DA PEÇA
        </span>
        <p className="mt-3 whitespace-pre-wrap text-base font-medium leading-7 text-foreground">
          {piece.description || "Esta peça não possui descrição."}
        </p>
      </section>
      <div className="flex items-center justify-between border-b border-border pb-5">
        <h2 className="text-base font-bold uppercase">Comentários</h2>
        <span className="font-mono text-caption uppercase text-muted-foreground">
          {piece.comments.length}{" "}
          {piece.comments.length === 1 ? "comentário" : "comentários"}
        </span>
      </div>
      <div className="max-h-72 min-h-40 overflow-auto py-5">
        {roots.length ? (
          roots.map((comment) => (
            <div key={comment.id}>
              {renderComment(comment)}
              {replies(comment.id).map((answer) => renderComment(answer, true))}
            </div>
          ))
        ) : (
          <div className="flex flex-col items-center justify-center p-5 text-center text-xs leading-5 text-muted-foreground">
            <ChatIcon />
            <p>
              Ainda sem comentários.
              <br />
              Conte o que você achou desta peça.
            </p>
          </div>
        )}
      </div>
      <form
        className="flex flex-col gap-3 border-b border-border pb-6"
        onSubmit={(event) => {
          event.preventDefault();
          void form.handleSubmit();
        }}
      >
        <div className="flex items-center justify-between gap-3">
          <span className="font-mono text-caption tracking-label text-muted-foreground">
            {replyTo
              ? `RESPONDENDO A ${replyTo.author.toUpperCase()}`
              : "COMENTAR NESTA PEÇA"}
          </span>
          {replyTo && (
            <button
              type="button"
              className="text-xs text-muted-foreground hover:text-foreground"
              onClick={() => setReplyTo(null)}
            >
              Cancelar
            </button>
          )}
        </div>
        {session ? (
          <p className="text-xs text-muted-foreground">
            Comentando como{" "}
            <b className="text-foreground/90">{session.user.name}</b>
          </p>
        ) : (
          <form.Field name="author">
            {(field) => (
              <Input
                value={field.state.value}
                onChange={(event) => field.handleChange(event.target.value)}
                placeholder="Seu nome (opcional)"
                disabled={approved}
              />
            )}
          </form.Field>
        )}
        <form.Field name="text">
          {(field) => (
            <>
              <Textarea
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                placeholder="Ex.: O título pode subir um pouco…"
                rows={3}
                disabled={approved}
              />
              {field.state.meta.isTouched && (
                <small className="text-xs text-destructive">
                  {firstError(field.state.meta.errors)}
                </small>
              )}
            </>
          )}
        </form.Field>
        <form.Subscribe
          selector={(state) =>
            [state.canSubmit, state.isSubmitting, state.values.text] as const
          }
        >
          {([canSubmit, submitting, text]) => (
            <Button
              variant="secondary"
              className="w-full"
              disabled={approved || busy || submitting || !canSubmit || !text.trim()}
            >
              {replyTo ? "Enviar resposta" : "Adicionar comentário"}
            </Button>
          )}
        </form.Subscribe>
      </form>
      <div className="pt-6">
        <span className="font-mono text-caption tracking-label text-muted-foreground">
          DECISÃO SOBRE A ENTREGA
        </span>
        <div className="my-3 grid grid-cols-2 gap-3">
          <Button
            type="button"
            variant="approve"
            disabled={busy || approved}
            className={
              piece.decision === "approved"
                ? "bg-success text-primary-foreground"
                : ""
            }
            onClick={() => {
              if (
                window.confirm("Aprovar esta entrega? A decisão será definitiva.") &&
                window.confirm("Confirme novamente: a entrega não poderá ser reaberta.")
              ) onDecision("approved");
            }}
          >
            <Check /> Aprovar
          </Button>
          <Button
            type="button"
            variant="changes"
            disabled={busy || approved}
            className={
              piece.decision === "changes_requested"
                ? "bg-warning text-primary-foreground"
                : ""
            }
            onClick={() => onDecision("changes_requested")}
          >
            Pedir ajustes
          </Button>
        </div>
        <p className="text-xs leading-5 text-muted-foreground">
          {approved
            ? "Esta entrega foi aprovada. Essa decisão é definitiva."
            : piece.decision === "changes_requested"
              ? "A designer será avisada sobre os ajustes pedidos."
              : "A aprovação conclui a entrega. Os ajustes se aplicam à peça atual."}
        </p>
        {(error || submitError) && (
          <div className="mt-4">
            <ErrorNotice>{error || submitError}</ErrorNotice>
          </div>
        )}
      </div>
    </aside>
  );
}
