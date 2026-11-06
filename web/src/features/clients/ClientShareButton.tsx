import { useState } from "react";
import { Share2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { api } from "../../shared/api";

export function ClientShareButton({
  clientId,
  clientName,
}: {
  clientId: string;
  clientName: string;
}) {
  const [busy, setBusy] = useState(false);

  async function share() {
    setBusy(true);
    try {
      const { link } = await api.shareClient(clientId);
      const url = new URL(link, window.location.origin).toString();
      const data = {
        title: `Revisões de ${clientName}`,
        text: `Acesse as entregas disponíveis para revisão de ${clientName}.`,
        url,
      };
      if (navigator.share) {
        try {
          await navigator.share(data);
          toast.success("Área do cliente compartilhada.");
          return;
        } catch (error) {
          if (error instanceof DOMException && error.name === "AbortError")
            return;
        }
      }
      await copy(url);
      toast.success("Link da área do cliente copiado.");
    } catch (error) {
      toast.error(
        error instanceof Error
          ? error.message
          : "Não foi possível compartilhar a área do cliente.",
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <Button
      type="button"
      variant="outline"
      className="w-full"
      disabled={busy}
      onClick={share}
    >
      <Share2 className="size-4" />
      {busy ? "Preparando link…" : "Compartilhar área do cliente"}
    </Button>
  );
}

async function copy(value: string) {
  if (navigator.clipboard) {
    await navigator.clipboard.writeText(value);
    return;
  }
  const input = document.createElement("textarea");
  input.value = value;
  input.style.position = "fixed";
  input.style.opacity = "0";
  document.body.appendChild(input);
  input.select();
  const copied = document.execCommand("copy");
  input.remove();
  if (!copied) throw new Error("A cópia não foi autorizada pelo navegador.");
}
