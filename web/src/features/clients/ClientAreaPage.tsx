import { useEffect, useState } from "react";
import { Link } from "@tanstack/react-router";
import { ArrowRight, MessageSquare } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";
import { api } from "../../shared/api";
import type { ClientArea } from "../../shared/types";
import {
  Brand,
  EmptyState,
  Loading,
  formatDate,
  message,
  statusClasses,
  statusText,
} from "../../shared/ui";

export function ClientAreaPage({ token }: { token: string }) {
  const [area, setArea] = useState<ClientArea | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .clientArea(token)
      .then(setArea)
      .catch((err) => setError(message(err)));
  }, [token]);

  if (error) return <EmptyState title="Área não encontrada" text={error} />;
  if (!area) return <Loading label="Abrindo a área do cliente" />;

  return (
    <div className="min-h-screen bg-background text-foreground">
      <header className="flex h-20 items-center border-b border-border px-5 sm:px-10">
        <Brand />
      </header>
      <main className="mx-auto w-[min(1180px,92vw)] py-10 sm:py-14">
        <span className="font-mono text-label tracking-label text-primary">
          ÁREA DO CLIENTE
        </span>
        <h1 className="mt-3 text-4xl font-bold tracking-tight sm:text-6xl">
          {area.clientName}
        </h1>
        <p className="mt-3 max-w-2xl text-muted-foreground">
          Acesse as entregas disponíveis, examine cada peça e acompanhe
          comentários e aprovações.
        </p>

        {area.posts.length ? (
          <section className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {area.posts.map((post) => (
              <article
                className="overflow-hidden rounded-xl border border-border bg-card"
                key={post.id}
              >
                <div className="aspect-[4/3] bg-secondary">
                  {post.coverMedia ? (
                    post.coverType?.startsWith("video/") ? (
                      <video
                        className="size-full object-cover"
                        src={post.coverMedia}
                        muted
                        playsInline
                        preload="metadata"
                      />
                    ) : (
                      <img
                        className="size-full object-cover"
                        src={post.coverMedia}
                        alt=""
                      />
                    )
                  ) : (
                    <div className="grid size-full place-items-center text-muted-foreground">
                      Sem capa
                    </div>
                  )}
                </div>
                <div className="p-5">
                  <span
                    className={`inline-flex items-center gap-2 rounded-full border px-2 py-1 font-mono text-caption uppercase tracking-wider ${statusClasses[post.status]}`}
                  >
                    <i className="size-1.5 rounded-full bg-current" />
                    {statusText[post.status]}
                  </span>
                  <h2 className="mt-4 text-xl font-bold">{post.title}</h2>
                  {post.description && (
                    <p className="mt-2 line-clamp-3 text-sm leading-6 text-muted-foreground">
                      {post.description}
                    </p>
                  )}
                  <p className="mt-4 font-mono text-caption uppercase text-muted-foreground">
                    {post.categoryName} · {post.pieceCount}{" "}
                    {post.pieceCount === 1 ? "peça" : "peças"} · entrega{" "}
                    {formatDate(post.deliveryAt)}
                  </p>
                  <Link
                    className={buttonVariants({ className: "mt-5 w-full" })}
                    to="/client/$token/posts/$postId"
                    params={{ token, postId: post.id }}
                  >
                    <MessageSquare className="size-4" /> Abrir revisão{" "}
                    <ArrowRight className="ml-auto size-4" />
                  </Link>
                </div>
              </article>
            ))}
          </section>
        ) : (
          <section className="mt-10 grid min-h-72 place-items-center rounded-xl border border-dashed border-border p-8 text-center">
            <div>
              <h2 className="text-2xl font-bold">
                Nenhuma entrega disponível ainda.
              </h2>
              <p className="mt-2 text-muted-foreground">
                As entregas aparecerão aqui quando forem enviadas para revisão.
              </p>
            </div>
          </section>
        )}
      </main>
    </div>
  );
}
