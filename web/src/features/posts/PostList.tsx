import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Pencil, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button, buttonVariants } from "@/components/ui/button";
import { api } from "../../shared/api";
import { DeleteConfirmationDialog } from "../../shared/DeleteConfirmationDialog";
import type { Post } from "../../shared/types";
import {
  formatDate,
  message,
  relativeDate,
  statusClasses,
  statusText,
} from "../../shared/ui";

export function PostList({
  posts,
  onDeleted,
  canEdit = true,
}: {
  posts: Post[];
  canEdit?: boolean;
  onDeleted?: (post: Post) => void;
}) {
  const [selected, setSelected] = useState<Post | null>(null);
  const [busy, setBusy] = useState(false);

  async function removePost() {
    if (!selected) return;
    setBusy(true);
    try {
      await api.deletePost(selected.id);
      onDeleted?.(selected);
      toast.success("Entrega excluída definitivamente.");
      setSelected(null);
    } catch (error) {
      toast.error(message(error));
    } finally {
      setBusy(false);
    }
  }

  if (!posts.length)
    return (
      <div className="flex min-h-72 flex-col items-center justify-center text-center text-muted-foreground">
        <span className="text-3xl text-primary">✦</span>
        <h2 className="mt-3 text-2xl font-bold text-foreground">
          Nenhuma entrega neste período.
        </h2>
        <p className="mt-1 text-sm">
          Ajuste os filtros ou cadastre uma nova entrega.
        </p>
      </div>
    );
  return (
    <section className="divide-y divide-border border-y border-border">
      {posts.map((post, index) => (
        <article
          className="grid grid-cols-[2.5rem_4rem_minmax(0,1fr)] items-center gap-3 py-5 transition hover:bg-card/50 sm:grid-cols-[3rem_5.5rem_minmax(14rem,1fr)_11rem_14rem] sm:gap-4 sm:px-1"
          key={post.id}
        >
          <span className="font-mono text-2xl font-light text-muted-foreground">
            {String(index + 1).padStart(2, "0")}
          </span>
          <div className="aspect-square w-16 overflow-hidden rounded-md bg-secondary sm:w-20">
            {post.pieces[0]?.mediaPath &&
              (post.pieces[0].mediaType.startsWith("video/") ? (
                <video
                  className="size-full object-cover"
                  src={post.pieces[0].mediaPath}
                  muted
                  playsInline
                  preload="metadata"
                />
              ) : (
                <img
                  className="size-full object-cover"
                  src={post.pieces[0].mediaPath}
                  alt=""
                />
              ))}
          </div>
          <div className="min-w-0">
            <span
              className={`inline-flex items-center gap-2 rounded-full border px-2 py-1 font-mono text-caption uppercase tracking-wider ${statusClasses[post.status]}`}
            >
              <i className="size-1.5 rounded-full bg-current" />
              {post.cycle === "closed" ? "Fechada · " : ""}
              {statusText[post.status]}
            </span>
            <p className="mt-3 font-mono text-caption uppercase tracking-wider text-primary">
              {post.clientName}
            </p>
            <h2 className="mt-1 truncate text-lg font-bold sm:text-xl">
              {post.title}
            </h2>
            <div className="mt-2 flex flex-wrap gap-2 font-mono text-caption uppercase text-muted-foreground">
              <span className="border-r border-border pr-2">
                {post.categoryName}
              </span>
              <span>
                {post.pieces.length}{" "}
                {post.pieces.length === 1 ? "peça" : "peças"}
              </span>
            </div>
          </div>
          <div className="col-start-3 row-start-2 flex gap-5 border-t border-border pt-3 font-mono text-caption uppercase text-muted-foreground sm:col-auto sm:row-auto sm:grid sm:grid-cols-2 sm:border-0 sm:pt-0">
            <span className="flex flex-col gap-1">
              CRIADO EM
              <b className="font-normal text-foreground/90">
                {formatDate(post.createdAt)}
              </b>
            </span>
            <span className="flex flex-col gap-1">
              ENTREGA
              <b className="font-normal text-foreground/90">
                {formatDate(post.deliveryAt)}
              </b>
            </span>
            <small className="hidden text-muted-foreground/60 sm:col-span-2 sm:block">
              Atualizado {relativeDate(post.updatedAt)}
            </small>
          </div>
          <div className="col-start-3 row-start-3 flex flex-wrap gap-2 sm:col-auto sm:row-auto sm:justify-end">
            <Link
              className={buttonVariants({ variant: "outline", size: "sm" })}
              to="/posts/$postId"
              params={{ postId: post.id }}
            >
              <Pencil className="size-3.5" />
              {canEdit && post.status === "draft"
                ? "Editar entrega"
                : "Ver entrega"}
            </Link>
            <Button
              disabled={!canEdit}
              variant="ghost"
              size="sm"
              className="text-destructive-foreground hover:bg-destructive"
              onClick={() => setSelected(post)}
            >
              <Trash2 className="size-3.5" /> Excluir
            </Button>
          </div>
        </article>
      ))}
      <DeleteConfirmationDialog
        open={selected !== null}
        title="Excluir esta entrega?"
        description={`“${selected?.title ?? ""}” será excluída com todas as peças, comentários e aprovações. Esta ação não pode ser desfeita.`}
        confirmLabel="Excluir entrega"
        busy={busy}
        onOpenChange={(open) => !open && setSelected(null)}
        onConfirm={() => void removePost()}
      />
    </section>
  );
}
