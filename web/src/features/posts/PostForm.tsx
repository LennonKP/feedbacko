import { useEffect, useState } from "react";
import { useForm } from "@tanstack/react-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { api } from "../../shared/api";
import { FieldError } from "../../shared/form";
import { categorySchema, postSchema } from "../../shared/schemas";
import type { Category, Client, Post } from "../../shared/types";
import { Arrow, ErrorNotice, message } from "../../shared/ui";

export function PostForm({
  client,
  onCreated,
}: {
  client: Client;
  onCreated: (post: Post) => void;
}) {
  const [serverError, setServerError] = useState("");
  const [uploadProgress, setUploadProgress] = useState("");
  const [categories, setCategories] = useState<Category[]>([]);
  const form = useForm({
    defaultValues: {
      clientId: client.id,
      title: "",
      categoryId: "",
      deliveryAt: "",
      description: "",
      pieces: [] as { file: File; description: string }[],
    },
    validators: { onSubmit: postSchema },
    onSubmit: async ({ value }) => {
      setServerError("");
      setUploadProgress(
        value.pieces.length ? "Preparando arquivos…" : "Salvando rascunho…",
      );
      try {
        onCreated(
          await api.createPost(value, (sent, total) =>
            setUploadProgress(`Enviando arquivos: ${sent} de ${total}`),
          ),
        );
      } catch (error) {
        setServerError(message(error));
      } finally {
        setUploadProgress("");
      }
    },
  });
  const categoryForm = useForm({
    defaultValues: { name: "" },
    validators: { onSubmit: categorySchema },
    onSubmit: async ({ value }) => {
      setServerError("");
      try {
        const category = await api.createCategory(value.name);
        setCategories((current) =>
          [...current, category].sort((a, b) => a.name.localeCompare(b.name)),
        );
        form.setFieldValue("categoryId", category.id);
        categoryForm.reset();
      } catch (error) {
        setServerError(message(error));
      }
    },
  });
  useEffect(() => {
    api
      .categories()
      .then((response) => setCategories(response.categories))
      .catch((error) => setServerError(message(error)));
  }, []);

  return (
    <>
      <span className="font-mono text-label tracking-label text-primary">
        {client.name.toUpperCase()}
      </span>
      <h2 className="mt-3 text-3xl font-bold tracking-tight">Criar entrega</h2>
      <p className="mb-7 mt-2 text-sm text-muted-foreground">
        Comece pelas informações da entrega. As mídias podem ser adicionadas
        agora ou depois, antes de enviar para revisão.
      </p>
      <form
        className="flex flex-col gap-5"
        onSubmit={(event) => {
          event.preventDefault();
          void form.handleSubmit();
        }}
      >
        <form.Field name="title">
          {(field) => (
            <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              Título da entrega
              <Input
                autoFocus
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                placeholder="Ex.: Manifesto de primavera"
              />
              <FieldError
                touched={field.state.meta.isTouched}
                errors={field.state.meta.errors}
              />
            </label>
          )}
        </form.Field>
        <form.Field name="description">
          {(field) => (
            <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              Descrição da entrega
              <Textarea
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                placeholder="Contexto, objetivo e orientações gerais da entrega"
              />
              <FieldError
                touched={field.state.meta.isTouched}
                errors={field.state.meta.errors}
              />
            </label>
          )}
        </form.Field>
        <form.Field name="deliveryAt">
          {(field) => (
            <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              Data de entrega
              <Input
                type="date"
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
              />
              <FieldError
                touched={field.state.meta.isTouched}
                errors={field.state.meta.errors}
              />
            </label>
          )}
        </form.Field>
        <div className="grid gap-4">
          <form.Field name="categoryId">
            {(field) => (
              <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                Categoria
                <select
                  className="h-11 rounded-md border border-border bg-background/60 px-3 text-sm normal-case tracking-normal text-foreground outline-none focus:border-ring focus:ring-2 focus:ring-ring/20"
                  value={field.state.value}
                  onChange={(event) => field.handleChange(event.target.value)}
                >
                  <option value="">Selecione uma categoria</option>
                  {categories.map((category) => (
                    <option key={category.id} value={category.id}>
                      {category.name}
                    </option>
                  ))}
                </select>
                <FieldError
                  touched={field.state.meta.isTouched}
                  errors={field.state.meta.errors}
                />
              </label>
            )}
          </form.Field>
          <div className="grid gap-2 sm:grid-cols-[1fr_auto]">
            <categoryForm.Field name="name">
              {(field) => (
                <div>
                  <Input
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    placeholder="Nova categoria, ex.: Ensaio"
                  />
                  <FieldError
                    touched={field.state.meta.isTouched}
                    errors={field.state.meta.errors}
                  />
                </div>
              )}
            </categoryForm.Field>
            <categoryForm.Subscribe
              selector={(state) =>
                [
                  state.canSubmit,
                  state.isSubmitting,
                  state.values.name,
                ] as const
              }
            >
              {([canSubmit, submitting, name]) => (
                <Button
                  type="button"
                  variant="outline"
                  disabled={!canSubmit || submitting || name.trim().length < 2}
                  onClick={() => void categoryForm.handleSubmit()}
                >
                  {submitting ? "Criando…" : "Criar categoria"}
                </Button>
              )}
            </categoryForm.Subscribe>
          </div>
        </div>
        <form.Field name="pieces">
          {(field) => (
            <div className="flex flex-col gap-3 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              <label className="flex flex-col gap-2">
                Imagens ou vídeos (opcional)
                <Input
                  type="file"
                  accept="image/*,video/mp4,video/webm,video/quicktime"
                  multiple
                  onBlur={field.handleBlur}
                  onChange={(event) => {
                    field.handleChange([
                      ...field.state.value,
                      ...Array.from(event.target.files ?? []).map((file) => ({
                        file,
                        description: "",
                      })),
                    ]);
                    event.target.value = "";
                  }}
                />
              </label>
              {field.state.value.length > 0 && (
                <div className="grid gap-3">
                  {field.state.value.map((piece, index) => (
                    <div
                      className="grid gap-2 rounded-md border border-border p-3 normal-case tracking-normal"
                      key={`${piece.file.name}-${index}`}
                    >
                      <span className="truncate text-foreground">
                        Peça {index + 1} · {piece.file.name}
                      </span>
                    </div>
                  ))}
                  <span className="normal-case tracking-normal">
                    A ordem dos arquivos será a ordem das peças. As descrições
                    podem ser adicionadas depois.
                  </span>
                </div>
              )}
              <FieldError
                touched={field.state.meta.isTouched}
                errors={field.state.meta.errors}
              />
            </div>
          )}
        </form.Field>
        {serverError && <ErrorNotice>{serverError}</ErrorNotice>}
        <form.Subscribe
          selector={(state) => [state.canSubmit, state.isSubmitting] as const}
        >
          {([canSubmit, busy]) => (
            <Button
              className="mt-2 self-end"
              type="submit"
              disabled={!canSubmit || busy}
            >
              {busy ? uploadProgress || "Salvando entrega…" : "Criar entrega"}{" "}
              <Arrow />
            </Button>
          )}
        </form.Subscribe>
      </form>
    </>
  );
}
