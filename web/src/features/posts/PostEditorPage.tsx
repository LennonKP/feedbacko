import { useEffect, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useForm } from "@tanstack/react-form";
import { FileImage, Send, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api } from "../../shared/api";
import { FieldError } from "../../shared/form";
import { postDetailsSchema } from "../../shared/schemas";
import type { Category, Piece, Post, Session } from "../../shared/types";
import {
  ErrorNotice,
  Loading,
  message,
  statusClasses,
  statusText,
} from "../../shared/ui";
import { AppHeader } from "../layout/AppHeader";

export function PostEditorPage({
  postId,
  session,
  onLogout,
}: {
  postId: string;
  session: Session;
  onLogout: () => void;
}) {
  const [post, setPost] = useState<Post | null>(null);
  const [newFiles, setNewFiles] = useState<File[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .post(postId)
      .then(setPost)
      .catch((err) => setError(message(err)));
  }, [postId]);
  useEffect(() => {
    api
      .categories()
      .then((response) => setCategories(response.categories))
      .catch((err) => setError(message(err)));
  }, []);

  async function act(label: string, action: () => Promise<Post>) {
    setBusy(label);
    setError("");
    try {
      const updated = await action();
      setPost(updated);
      return true;
    } catch (err) {
      setError(message(err));
      return false;
    } finally {
      setBusy("");
    }
  }

  if (!post && !error) return <Loading label="Abrindo a entrega" />;
  if (!post)
    return (
      <div className="min-h-screen bg-background p-8 text-foreground">
        <ErrorNotice>{error}</ErrorNotice>
      </div>
    );

  const draft = post.status === "draft";
  const sharedReview = post.status === "in_review" || post.status === "changes_requested";
  const pending =
    post.pieces.length === 0 ? ["Adicione pelo menos uma peça."] : [];

  return (
    <div className="min-h-screen bg-background text-foreground">
      <AppHeader session={session} onLogout={onLogout} />
      <main className="mx-auto w-[min(1180px,92vw)] py-10 sm:py-14">
        <Link
          className="font-mono text-label uppercase tracking-widest text-muted-foreground hover:text-primary"
          to="/clientes/$clientId"
          params={{ clientId: post.clientId }}
        >
          ← Entregas de {post.clientName}
        </Link>
        <header className="mt-8 flex flex-col gap-6 border-b border-border pb-8 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <span
              className={`inline-flex items-center gap-2 rounded-full border px-3 py-1 font-mono text-caption uppercase tracking-wider ${statusClasses[post.status]}`}
            >
              <i className="size-1.5 rounded-full bg-current" />
              {statusText[post.status]}
            </span>
            <h1 className="mt-4 text-4xl font-bold tracking-tight sm:text-5xl">
              {post.title}
            </h1>
            <p className="mt-2 text-sm text-muted-foreground">
              {post.categoryName} · {post.pieces.length}{" "}
              {post.pieces.length === 1 ? "peça" : "peças"}
            </p>
          </div>
        </header>

        {error && (
          <div className="mt-6">
            <ErrorNotice>{error}</ErrorNotice>
          </div>
        )}

        <PostDetailsForm
          key={post.updatedAt}
          post={post}
          categories={categories}
          editable={draft}
          busy={!!busy}
          onSave={(values) =>
            act("dados", () => api.updatePost(post.id, values))
          }
        />

        <section className="mt-8">
          <div className="flex items-end justify-between gap-4">
            <div>
              <h2 className="text-2xl font-bold">Peças da entrega</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Adicione, substitua ou remova anexos enquanto a entrega estiver
                em rascunho.
              </p>
            </div>
          </div>
          <div className="mt-5 grid gap-5">
            {post.pieces.map((piece) => (
              <PieceEditor
                key={`${piece.id}-${piece.description ?? ""}-${piece.mediaPath}`}
                piece={piece}
                postId={post.id}
                editable={draft}
                busy={!!busy}
                onAction={act}
              />
            ))}
            {post.pieces.length === 0 && (
              <div className="grid min-h-44 place-items-center rounded-lg border border-dashed border-border text-center text-muted-foreground">
                <div>
                  <FileImage className="mx-auto mb-3 size-8" />
                  <p className="font-medium text-foreground">
                    Este rascunho ainda não tem peças.
                  </p>
                  <p className="mt-1 text-sm">
                    Ele permanece invisível para o cliente.
                  </p>
                </div>
              </div>
            )}
          </div>
        </section>

        {draft && post.pieces.length < 10 && (
          <section className="mt-8 rounded-lg border border-border p-5 sm:p-7">
            <h2 className="text-xl font-semibold">Adicionar peça</h2>
            <div className="mt-4 grid gap-4 sm:grid-cols-2">
              <Input
                type="file"
                accept="image/*,video/mp4,video/webm,video/quicktime"
                multiple
                disabled={!!busy}
                onChange={(event) => {
                  setNewFiles((current) => [
                    ...current,
                    ...Array.from(event.target.files ?? []),
                  ]);
                  event.target.value = "";
                }}
              />
              <div className="rounded-md border border-border p-3 text-sm text-muted-foreground">
                {newFiles.length
                  ? `${newFiles.length} ${newFiles.length === 1 ? "arquivo selecionado" : "arquivos selecionados"}.`
                  : "Selecione até 10 imagens ou vídeos. As descrições podem ser preenchidas depois."}
              </div>
            </div>
            <Button
              className="mt-4"
              disabled={
                !newFiles.length ||
                post.pieces.length + newFiles.length > 10 ||
                !!busy
              }
              onClick={() => {
                if (!newFiles.length) return;
                void act("adicionar", () =>
                  api.addPieces(post.id, newFiles),
                ).then((ok) => {
                  if (ok) {
                    setNewFiles([]);
                  }
                });
              }}
            >
              {busy === "adicionar"
                ? "Enviando…"
                : `Adicionar ${newFiles.length > 1 ? "peças" : "peça"}`}
            </Button>
            {post.pieces.length + newFiles.length > 10 && (
              <p className="mt-3 text-sm text-destructive">
                A entrega pode ter no máximo 10 peças.
              </p>
            )}
          </section>
        )}

        {draft && (
          <section className="mt-8 flex flex-col gap-5 rounded-lg border border-border bg-card p-5 sm:flex-row sm:items-center sm:justify-between sm:p-7">
            <div>
              <h2 className="text-xl font-semibold">Enviar para revisão</h2>
              {pending.length ? (
                <p className="mt-1 text-sm text-warning">
                  Falta uma informação: {pending[0]}
                </p>
              ) : (
                <p className="mt-1 text-sm text-muted-foreground">
                  Ao enviar, o link do cliente será criado e este rascunho
                  ficará bloqueado para edição.
                </p>
              )}
            </div>
            <Button
              disabled={pending.length > 0 || !!busy}
              onClick={() =>
                void act("publicar", () => api.submitReview(post.id))
              }
            >
              {busy === "publicar" ? "Enviando…" : "Enviar para revisão"}
              <Send className="size-4" />
            </Button>
          </section>
        )}
        {sharedReview && (
          <section className="mt-8 flex flex-col gap-5 rounded-lg border border-warning/40 bg-card p-5 sm:flex-row sm:items-center sm:justify-between sm:p-7">
            <div>
              <h2 className="text-xl font-semibold">Retirar da revisão</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                A entrega deixará de aparecer na área do cliente e voltará a ser editável.
              </p>
            </div>
            <Button
              variant="outline"
              disabled={!!busy}
              onClick={() => {
                if (window.confirm("Retirar esta entrega da revisão?"))
                  void act("retirar", () => api.withdrawReview(post.id));
              }}
            >
              {busy === "retirar" ? "Retirando…" : "Retirar revisão"}
            </Button>
          </section>
        )}
      </main>
    </div>
  );
}

function PostDetailsForm({
  post,
  categories,
  editable,
  busy,
  onSave,
}: {
  post: Post;
  categories: Category[];
  editable: boolean;
  busy: boolean;
  onSave: (values: {
    title: string;
    description: string;
    categoryId: string;
    deliveryAt: string;
  }) => Promise<boolean>;
}) {
  const form = useForm({
    defaultValues: {
      title: post.title,
      description: post.description ?? "",
      categoryId: post.categoryId,
      deliveryAt: post.deliveryAt.slice(0, 10),
    },
    validators: { onSubmit: postDetailsSchema },
    onSubmit: async ({ value }) => {
      await onSave(value);
    },
  });
  return (
    <section className="mt-8 rounded-lg border border-border bg-card p-5 sm:p-7">
      <h2 className="text-xl font-semibold">Dados da entrega</h2>
      <p className="mb-4 mt-1 text-sm text-muted-foreground">
        Edite as informações do rascunho antes de enviá-lo para revisão.
      </p>
      <form
        onSubmit={(event) => {
          event.preventDefault();
          void form.handleSubmit();
        }}
      >
        <div className="mb-4 grid gap-4 sm:grid-cols-2">
          <form.Field name="title">
            {(field) => (
              <label className="grid gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                Título
                <Input
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={(event) => field.handleChange(event.target.value)}
                  disabled={!editable || busy}
                />
                <FieldError
                  touched={field.state.meta.isTouched}
                  errors={field.state.meta.errors}
                />
              </label>
            )}
          </form.Field>
          <form.Field name="categoryId">
            {(field) => (
              <label className="grid gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                Categoria
                <select
                  className="h-11 rounded-md border border-border bg-background px-3 text-sm normal-case text-foreground"
                  value={field.state.value}
                  onChange={(event) => field.handleChange(event.target.value)}
                  disabled={!editable || busy}
                >
                  {categories.map((category) => (
                    <option key={category.id} value={category.id}>
                      {category.name}
                    </option>
                  ))}
                </select>
              </label>
            )}
          </form.Field>
          <form.Field name="deliveryAt">
            {(field) => (
              <label className="grid gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                Data de entrega
                <Input
                  type="date"
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={(event) => field.handleChange(event.target.value)}
                  disabled={!editable || busy}
                />
                <FieldError
                  touched={field.state.meta.isTouched}
                  errors={field.state.meta.errors}
                />
              </label>
            )}
          </form.Field>
        </div>
        <form.Field name="description">
          {(field) => (
            <label className="grid gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              Descrição
              <Textarea
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                disabled={!editable || busy}
                placeholder="Adicione o contexto, objetivo ou orientações desta entrega."
              />
              <FieldError
                touched={field.state.meta.isTouched}
                errors={field.state.meta.errors}
              />
            </label>
          )}
        </form.Field>
        {editable && (
          <form.Subscribe
            selector={(state) =>
              [state.canSubmit, state.isSubmitting, state.isDirty] as const
            }
          >
            {([canSubmit, submitting, dirty]) => (
              <Button
                className="mt-4"
                variant="outline"
                type="submit"
                disabled={busy || submitting || !canSubmit || !dirty}
              >
                {busy || submitting ? "Salvando…" : "Salvar alterações"}
              </Button>
            )}
          </form.Subscribe>
        )}
      </form>
    </section>
  );
}

function PieceEditor({
  piece,
  postId,
  editable,
  busy,
  onAction,
}: {
  piece: Piece;
  postId: string;
  editable: boolean;
  busy: boolean;
  onAction: (label: string, action: () => Promise<Post>) => Promise<boolean>;
}) {
  const [description, setDescription] = useState(piece.description ?? "");
  const [replacement, setReplacement] = useState<File | null>(null);
  return (
    <article className="grid gap-5 rounded-lg border border-border bg-card p-4 sm:grid-cols-[12rem_1fr] sm:p-5">
      {piece.mediaType.startsWith("video/") ? (
        <video
          className="aspect-square w-full rounded-md bg-black object-contain"
          src={piece.mediaPath}
          controls
          playsInline
          preload="metadata"
        />
      ) : (
        <img
          className="aspect-square w-full rounded-md bg-secondary object-cover"
          src={piece.mediaPath}
          alt={`Peça ${piece.position}`}
        />
      )}
      <div>
        <span className="font-mono text-caption uppercase tracking-widest text-primary">
          Peça {piece.position}
        </span>
        <Textarea
          className="mt-3"
          value={description}
          onChange={(event) => setDescription(event.target.value)}
          disabled={!editable || busy}
          placeholder="Descreva o conteúdo ou a intenção desta peça."
        />
        {editable && (
          <div className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-center">
            <Input
              className="sm:max-w-xs"
              type="file"
              accept="image/*,video/mp4,video/webm,video/quicktime"
              disabled={busy}
              onChange={(event) =>
                setReplacement(event.target.files?.[0] ?? null)
              }
            />
            <Button
              variant="outline"
              disabled={
                busy ||
                (!replacement && description === (piece.description ?? ""))
              }
              onClick={() =>
                void onAction(`peca-${piece.id}`, () =>
                  api.updatePiece(
                    postId,
                    piece.id,
                    description,
                    replacement ?? undefined,
                  ),
                ).then((ok) => {
                  if (ok) setReplacement(null);
                })
              }
            >
              Salvar peça
            </Button>
            <Button
              variant="ghost"
              className="text-destructive hover:text-destructive"
              disabled={busy}
              onClick={() => {
                if (window.confirm("Remover esta peça do rascunho?"))
                  void onAction(`remover-${piece.id}`, () =>
                    api.removePiece(postId, piece.id),
                  );
              }}
            >
              <Trash2 className="size-4" /> Remover
            </Button>
          </div>
        )}
      </div>
    </article>
  );
}
