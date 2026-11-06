import { useState } from "react";
import { useForm } from "@tanstack/react-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api } from "../../shared/api";
import { FieldError } from "../../shared/form";
import { clientSchema } from "../../shared/schemas";
import type { Client } from "../../shared/types";
import { Arrow, ErrorNotice, message } from "../../shared/ui";

export function ClientForm({
  client,
  onSaved,
}: {
  client?: Client;
  onSaved: (value: Client) => void;
}) {
  const [serverError, setServerError] = useState("");
  const form = useForm({
    defaultValues: {
      name: client?.name ?? "",
      contact: client?.contact ?? "",
    },
    validators: { onSubmit: clientSchema },
    onSubmit: async ({ value }) => {
      setServerError("");
      try {
        onSaved(
          client
            ? await api.updateClient(client.id, value)
            : await api.createClient(value),
        );
      } catch (error) {
        setServerError(message(error));
      }
    },
  });

  return (
    <>
      <span className="font-mono text-label tracking-label text-primary">
        CARTEIRA DE CLIENTES
      </span>
      <h2 className="mt-3 text-3xl font-bold tracking-tight">
        {client ? "Editar cliente" : "Cadastrar cliente"}
      </h2>
      <p className="mb-7 mt-2 text-sm text-muted-foreground">
        {client
          ? "Atualize o nome e o contato principal deste cliente."
          : "Crie um espaço para organizar e compartilhar as entregas deste cliente."}
      </p>
      <form
        className="flex flex-col gap-5"
        onSubmit={(event) => {
          event.preventDefault();
          void form.handleSubmit();
        }}
      >
        <form.Field name="name">
          {(field) => (
            <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              Nome do cliente
              <Input
                autoFocus
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                placeholder="Ex.: Café Aurora"
              />
              <FieldError
                touched={field.state.meta.isTouched}
                errors={field.state.meta.errors}
              />
            </label>
          )}
        </form.Field>
        <form.Field name="contact">
          {(field) => (
            <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
              Contato principal
              <Input
                value={field.state.value}
                onBlur={field.handleBlur}
                onChange={(event) => field.handleChange(event.target.value)}
                placeholder="Ex.: Carla"
              />
            </label>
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
              {busy
                ? "Salvando…"
                : client
                  ? "Salvar alterações"
                  : "Cadastrar cliente"}{" "}
              <Arrow />
            </Button>
          )}
        </form.Subscribe>
      </form>
    </>
  );
}
