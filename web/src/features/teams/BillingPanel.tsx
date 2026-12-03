import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { request } from "../../shared/api";
import { message } from "../../shared/ui";

type Billing = {
  enabled: boolean;
  amount: number;
  paidThrough: string | null;
  subscription: null | {
    status: "creating" | "pending" | "authorized" | "paused" | "cancelled";
    cancelRequested: boolean;
    checkoutUrl?: string;
  };
};
const labels = {
  creating: "Preparando contratação",
  pending: "Aguardando conclusão do pagamento",
  authorized: "Renovação mensal autorizada",
  paused: "Renovação pausada no Mercado Pago",
  cancelled: "Renovação cancelada",
};
export function BillingPanel({
  hasPlan,
  onChange,
}: {
  hasPlan: boolean;
  onChange: () => Promise<void>;
}) {
  const [billing, setBilling] = useState<Billing | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const load = () => request<Billing>("/api/billing").then(setBilling);
  useEffect(() => {
    void load().catch((e) => setError(message(e)));
  }, []);
  async function act(kind: "checkout" | "sync" | "cancel") {
    setBusy(true);
    setError("");
    setNotice("");
    try {
      if (kind === "checkout") {
        const result = await request<{ checkoutUrl: string }>(
          "/api/billing/checkout",
          { method: "POST" },
        );
        window.location.assign(result.checkoutUrl);
        return;
      }
      await request<void>(`/api/billing/${kind}`, { method: "POST" });
      await load();
      await onChange();
      setNotice(
        kind === "cancel"
          ? "Renovação cancelada. O período já pago continua disponível."
          : "Status atualizado. O acesso é liberado após a confirmação do pagamento.",
      );
    } catch (e) {
      setError(message(e));
      await load().catch(() => {});
    } finally {
      setBusy(false);
    }
  }
  const sub = billing?.subscription;
  const canCheckout =
    billing?.enabled &&
    (!sub ||
      sub.status === "pending" ||
      sub.status === "creating" ||
      sub.status === "cancelled") &&
    (sub?.status === "cancelled" || !sub?.cancelRequested);
  // A cancelled subscription can be replaced after its paid period expires.
  const paid =
    !!billing?.paidThrough &&
    new Date(billing.paidThrough).getTime() > Date.now();
  return (
    <div className="mt-5 grid gap-3 border-t border-border pt-5">
      <p className="text-xl font-semibold">Feedbacko · R$ 50/mês</p>
      <p className="text-sm text-muted-foreground">
        Times, participantes e entregas sem limite. Convidados participam
        gratuitamente. Cobrança recorrente pelo Mercado Pago.
      </p>
      {sub && (
        <p className="text-sm">
          {sub.cancelRequested && sub.status !== "cancelled"
            ? "Cancelamento solicitado · aguardando confirmação"
            : labels[sub.status]}
        </p>
      )}
      {billing?.paidThrough && (
        <p className="text-sm">
          Período pago até{" "}
          {new Date(billing.paidThrough).toLocaleDateString("pt-BR")}.
        </p>
      )}
      {sub?.status === "authorized" && !paid && (
        <p className="text-sm text-muted-foreground">
          Aguardando confirmação da cobrança para liberar seu plano.
        </p>
      )}
      {billing && !billing.enabled && (
        <p className="text-sm text-muted-foreground">
          A contratação online estará disponível em breve.
        </p>
      )}
      {billing?.enabled && hasPlan && !sub && (
        <p className="text-sm text-muted-foreground">
          Seu acesso atual foi concedido pela administração. Nenhuma cobrança
          automática está ativa.
        </p>
      )}
      {canCheckout && !hasPlan && !paid && (
        <Button disabled={busy} onClick={() => void act("checkout")}>
          {sub && sub.status !== "cancelled"
            ? "Continuar no Mercado Pago"
            : "Assinar por R$ 50/mês"}
        </Button>
      )}
      {billing?.enabled && sub && (
        <Button
          variant="outline"
          disabled={busy}
          onClick={() => void act("sync")}
        >
          Atualizar pagamento
        </Button>
      )}
      {billing?.enabled &&
        sub &&
        sub.status !== "cancelled" &&
        !sub.cancelRequested && (
          <Button
            variant="outline"
            disabled={busy}
            onClick={() => {
              if (
                window.confirm(
                  "Cancelar a renovação mensal? Você mantém o período já pago. Depois, seus times ficam disponíveis para consulta.",
                )
              )
                void act("cancel");
            }}
          >
            Cancelar renovação
          </Button>
        )}
      {notice && (
        <p role="status" className="text-sm">
          {notice}
        </p>
      )}
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
    </div>
  );
}
