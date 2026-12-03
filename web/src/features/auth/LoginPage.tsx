import { useState } from "react";
import { useForm } from "@tanstack/react-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api } from "../../shared/api";
import { firstError, loginSchema } from "../../shared/schemas";
import type { Session } from "../../shared/types";
import { Arrow, Brand, ErrorNotice, message } from "../../shared/ui";

export function LoginPage({
  onLogin,
}: {
  onLogin: (session: Session) => void;
}) {
  const [serverError, setServerError] = useState("");
  const form = useForm({
    defaultValues: { email: "", password: "" },
    validators: { onSubmit: loginSchema },
    onSubmit: async ({ value }) => {
      setServerError("");
      try {
        onLogin(await api.login(value.email, value.password));
      } catch (error) {
        setServerError(message(error));
      }
    },
  });

  return (
    <main className="grid min-h-screen bg-background text-foreground lg:grid-cols-[1.15fr_0.85fr]">
      <section
        className="relative hidden min-h-screen overflow-hidden border-r bg-gradient-to-br from-background to-card p-12 lg:flex lg:flex-col lg:justify-center"
        aria-hidden="true"
      >
        <div className="absolute left-12 top-10">
          <Brand />
        </div>
        <div className="absolute -right-44 top-1/4 size-orbit rounded-full border border-accent/20" />
        <div className="absolute -right-20 top-1/3 size-80 rounded-full border border-primary/30" />
        <p className="relative z-10 font-mono text-label tracking-label text-primary">
          APROVAÇÕES SEM RUÍDO
        </p>
        <h1 className="relative z-10 my-6 font-display text-display font-bold tracking-display">
          O trabalho criativo
          <br />
          merece um processo
          <br />
          <i className="font-serif font-normal text-accent">mais leve.</i>
        </h1>
        <p className="relative z-10 max-w-md leading-7 text-muted-foreground">
          Centralize clientes, entregas, comentários e aprovações sem perder
          nada no WhatsApp.
        </p>
      </section>
      <section className="grid min-h-screen place-items-center p-6 sm:p-10">
        <div className="w-full max-w-md">
          <div className="mb-12 lg:hidden">
            <Brand />
          </div>
          <span className="font-mono text-label tracking-label text-primary">
            ESPAÇO DE REVISÃO
          </span>
          <h2 className="mt-4 font-display text-4xl font-bold tracking-tight">
            Entre no Feedbacko
          </h2>
          <p className="mb-8 mt-2 text-muted-foreground">
            Acompanhe entregas, comentários e aprovações dos seus times.
          </p>
          <form
            className="flex flex-col gap-5"
            onSubmit={(event) => {
              event.preventDefault();
              event.stopPropagation();
              void form.handleSubmit();
            }}
          >
            <form.Field name="email">
              {(field) => (
                <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                  E-mail
                  <Input
                    type="email"
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    autoComplete="email"
                  />
                  {field.state.meta.isTouched && (
                    <small className="text-xs normal-case tracking-normal text-destructive">
                      {firstError(field.state.meta.errors)}
                    </small>
                  )}
                </label>
              )}
            </form.Field>
            <form.Field name="password">
              {(field) => (
                <label className="flex flex-col gap-2 font-mono text-xs uppercase tracking-wider text-muted-foreground">
                  Senha
                  <Input
                    type="password"
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    autoComplete="current-password"
                  />
                  {field.state.meta.isTouched && (
                    <small className="text-xs normal-case tracking-normal text-destructive">
                      {firstError(field.state.meta.errors)}
                    </small>
                  )}
                </label>
              )}
            </form.Field>
            {serverError && <ErrorNotice>{serverError}</ErrorNotice>}
            <form.Subscribe
              selector={(state) =>
                [state.canSubmit, state.isSubmitting] as const
              }
            >
              {([canSubmit, isSubmitting]) => (
                <Button
                  className="mt-2 w-full"
                  type="submit"
                  disabled={!canSubmit || isSubmitting}
                >
                  {isSubmitting ? "Entrando…" : "Entrar no estúdio"} <Arrow />
                </Button>
              )}
            </form.Subscribe>
          </form>
        </div>
      </section>
    </main>
  );
}
