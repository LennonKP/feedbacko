import { useEffect, useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { api } from "../../shared/api";
import type { Review } from "../../shared/types";
import {
  Artwork,
  Brand,
  EmptyState,
  Loading,
  message,
  MiniArtwork,
  statusText,
  statusClasses,
} from "../../shared/ui";
import { FeedbackPanel } from "./FeedbackPanel";
import { useSession } from "../auth/SessionProvider";
export function ReviewPage({ areaToken, postId }: { areaToken: string; postId: string }) {
  const { session } = useSession();
  const [review, setReview] = useState<Review | null>(null),
    [selected, setSelected] = useState(0),
    [error, setError] = useState(""),
    [actionError, setActionError] = useState(""),
    [busy, setBusy] = useState(false);
  useEffect(() => {
    api.clientAreaReview(areaToken, postId)
      .then(setReview)
      .catch((err) => setError(message(err)));
  }, [areaToken, postId]);
  useEffect(() => {
    function navigatePieces(event: KeyboardEvent) {
      const target = event.target as HTMLElement | null;
      if (target?.matches("input, textarea, select, [contenteditable='true']"))
        return;
      if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
      const total = review?.pieces.length ?? 0;
      if (total < 2) return;
      event.preventDefault();
      setSelected((current) =>
        event.key === "ArrowRight"
          ? (current + 1) % total
          : (current - 1 + total) % total,
      );
    }
    window.addEventListener("keydown", navigatePieces);
    return () => window.removeEventListener("keydown", navigatePieces);
  }, [review?.pieces.length]);
  if (error)
    return <EmptyState title="Não foi possível abrir a revisão" text={error} />;
  if (!review) return <Loading label="Abrindo a prova" />;
  const piece = review.pieces[selected];
  async function decide(decision: "approved" | "changes_requested") {
    setBusy(true);
    setActionError("");
    try {
      setReview(
        await api.clientAreaDecide(areaToken, postId, piece.id, decision),
      );
    } catch (err) {
      setActionError(message(err));
    } finally {
      setBusy(false);
    }
  }
  async function comment(author: string, text: string, parentId?: string) {
    setBusy(true);
    setActionError("");
    try {
      setReview(
        await api.clientAreaComment(areaToken, postId, piece.id, author, text, parentId),
      );
    } catch (err) {
      setActionError(message(err));
      throw err;
    } finally {
      setBusy(false);
    }
  }
  async function resolveComment(commentId: string, resolved: boolean) {
    setBusy(true);
    setActionError("");
    try {
      setReview(
        await api.clientAreaResolveComment(areaToken, postId, piece.id, commentId, resolved),
      );
    } catch (err) {
      setActionError(message(err));
      throw err;
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="flex h-20 items-center justify-between border-b border-border px-5 sm:px-10">
        <Brand />
        <span
          className={`inline-flex items-center gap-2 rounded-full border px-3 py-1.5 font-mono text-label uppercase tracking-wider ${statusClasses[review.status]}`}
        >
          <i className="size-1.5 rounded-full bg-current" />
          {statusText[review.status]}
        </span>
      </header>
      <main className="mx-auto w-[min(1380px,92vw)] py-10 sm:py-12">
        <section className="border-b border-border pb-8">
          <div>
            <span className="font-mono text-label tracking-label text-primary">
              REVISÃO DA ENTREGA · {review.categoryName.toUpperCase()}
            </span>
            <h1 className="mt-4 max-w-4xl text-5xl font-black uppercase leading-[0.95] tracking-display sm:text-6xl lg:text-7xl">
              {review.title}
            </h1>
            <p className="mt-3 text-sm text-muted-foreground">
              {review.pieces.length}{" "}
              {review.pieces.length === 1 ? "peça" : "peças"} · cliente{" "}
              {review.clientName}
            </p>
            {review.description && (
              <p className="mt-5 max-w-3xl whitespace-pre-wrap text-muted-foreground">
                {review.description}
              </p>
            )}
          </div>
        </section>
        <div className="grid items-start gap-10 pt-10 lg:grid-cols-[minmax(0,1.5fr)_minmax(21rem,0.75fr)] lg:gap-[5vw]">
          <section className="min-w-0">
            <Artwork piece={piece} total={review.pieces.length} />
            <div className="mt-5 flex items-center justify-center gap-3">
              <Button
                variant="outline"
                size="icon"
                disabled={review.pieces.length < 2}
                onClick={() =>
                  setSelected(
                    (selected - 1 + review.pieces.length) % review.pieces.length,
                  )
                }
                aria-label="Peça anterior"
              >
                <ChevronLeft className="size-4" />
              </Button>
              <div
                className="flex flex-wrap justify-center gap-2"
                aria-label="Selecionar peça"
              >
                {review.pieces.map((item, index) => (
                  <button
                    key={item.id}
                    className={`relative size-20 rounded-lg border p-1 transition hover:-translate-y-1 ${index === selected ? "border-primary" : "border-transparent"}`}
                    onClick={() => setSelected(index)}
                    aria-label={`Abrir peça ${index + 1}`}
                  >
                    <MiniArtwork piece={item} />
                    {item.decision !== "pending" && (
                      <i
                        className={`absolute -right-0.5 -top-0.5 size-3 rounded-full border-2 border-background ${item.decision === "approved" ? "bg-success" : "bg-warning"}`}
                      />
                    )}
                  </button>
                ))}
              </div>
              <Button
                variant="outline"
                size="icon"
                disabled={review.pieces.length < 2}
                onClick={() =>
                  setSelected((selected + 1) % review.pieces.length)
                }
                aria-label="Próxima peça"
              >
                <ChevronRight className="size-4" />
              </Button>
            </div>
            {review.pieces.length > 1 && (
              <p className="mt-3 text-center font-mono text-caption uppercase tracking-wider text-muted-foreground">
                Use ← e → para navegar
              </p>
            )}
          </section>
          <FeedbackPanel
            piece={piece}
            reviewStatus={review.status}
            session={session}
            busy={busy}
            error={actionError}
            onComment={comment}
            onDecision={decide}
            onResolve={resolveComment}
          />
        </div>
      </main>
    </div>
  );
}
