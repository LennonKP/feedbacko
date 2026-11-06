import { Link } from "@tanstack/react-router";
import {
  ArrowRight,
  Check as CheckIcon,
  LogOut,
  MessageSquare,
  Plus as PlusIcon,
} from "lucide-react";
import type { Piece, Status } from "./types";

export const statusText: Record<Status, string> = {
  draft: "Rascunho",
  in_review: "Em revisão",
  approved: "Aprovado",
  changes_requested: "Ajustes pedidos",
};
export const statusClasses: Record<Status, string> = {
  draft: "border-accent/50 text-muted-foreground",
  in_review: "border-accent/60 text-accent",
  approved: "border-success/60 text-success",
  changes_requested: "border-warning/60 text-warning",
};

export function Brand() {
  return (
    <Link
      className="inline-flex items-center gap-2 text-xl font-bold tracking-tight"
      to="/"
    >
      <span className="grid size-8 place-items-center rounded-full bg-primary text-xl font-black text-primary-foreground">
        f
      </span>
      feedbacko<span className="text-primary">.</span>
    </Link>
  );
}

export function Loading({
  label,
  compact = false,
}: {
  label: string;
  compact?: boolean;
}) {
  return (
    <div
      className={`grid place-content-center justify-items-center gap-4 text-xs uppercase tracking-widest text-muted-foreground ${compact ? "min-h-64" : "min-h-screen bg-background"}`}
    >
      <span className="size-8 animate-spin rounded-full border-2 border-border border-t-primary" />
      <p>{label}…</p>
    </div>
  );
}

export function ErrorNotice({ children }: { children: React.ReactNode }) {
  return (
    <div
      className="flex items-center gap-3 rounded-md border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive-foreground"
      role="alert"
    >
      <b className="grid size-5 shrink-0 place-items-center rounded-full bg-destructive text-xs text-primary-foreground">
        !
      </b>
      {children}
    </div>
  );
}

export function EmptyState({ title, text }: { title: string; text: string }) {
  return (
    <main className="relative flex min-h-screen flex-col items-center justify-center bg-background p-8 text-center text-foreground">
      <div className="absolute left-6 top-6">
        <Brand />
      </div>
      <span className="font-mono text-label font-semibold tracking-label text-primary">
        404
      </span>
      <h1 className="mt-4 text-4xl font-bold tracking-tight">{title}</h1>
      <p className="mb-7 mt-3 max-w-md text-muted-foreground">{text}</p>
      <Link
        className="inline-flex h-11 items-center rounded-md bg-primary px-5 text-sm font-semibold text-primary-foreground hover:bg-primary/90"
        to="/"
      >
        Voltar ao início
      </Link>
    </main>
  );
}

export function Artwork({ piece, total }: { piece: Piece; total: number }) {
  return (
    <div className="relative mx-auto w-full max-w-xl overflow-hidden rounded-xl bg-secondary shadow-2xl">
      {piece.mediaType.startsWith("video/") ? (
        <video
          className="block max-h-[75vh] w-full bg-black"
          src={piece.mediaPath}
          controls
          playsInline
          preload="metadata"
          aria-label={`Peça ${piece.position} de ${total}`}
        />
      ) : (
        <img
          className="block h-auto w-full"
          src={piece.mediaPath}
          alt={`Peça ${piece.position} de ${total}`}
        />
      )}
      <span className="absolute left-4 top-4 rounded-full bg-background/80 px-3 py-1 font-mono text-xs text-foreground">
        {piece.position} / {total}
      </span>
    </div>
  );
}

export function MiniArtwork({ piece }: { piece: Piece }) {
  return piece.mediaType.startsWith("video/") ? (
    <video
      className="size-full rounded object-cover"
      src={piece.mediaPath}
      muted
      playsInline
      preload="metadata"
      aria-label={`Vídeo da peça ${piece.position}`}
    />
  ) : (
    <img
      className="size-full rounded object-cover"
    src={piece.mediaPath}
    alt={`Peça ${piece.position}`}
    />
  );
}
export const message = (error: unknown) =>
  error instanceof Error ? error.message : "Algo deu errado. Tente novamente.";
export const initials = (name: string) =>
  name
    .split(" ")
    .slice(0, 2)
    .map((part) => part[0])
    .join("")
    .toUpperCase();
export function relativeDate(date: string) {
  const mins = Math.max(
    1,
    Math.floor((Date.now() - new Date(date).getTime()) / 60000),
  );
  if (mins < 60) return `há ${mins} min`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `há ${hours}h`;
  const days = Math.floor(hours / 24);
  return `há ${days} ${days === 1 ? "dia" : "dias"}`;
}
export const formatDate = (date: string) =>
  new Intl.DateTimeFormat("pt-BR", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(date));
export const Arrow = () => <ArrowRight className="size-4" aria-hidden="true" />;
export const Plus = () => <PlusIcon className="size-4" aria-hidden="true" />;
export const Check = () => <CheckIcon className="size-4" aria-hidden="true" />;
export const ExitIcon = () => <LogOut className="size-4" aria-hidden="true" />;
export const ChatIcon = () => (
  <MessageSquare className="size-7" aria-hidden="true" />
);
