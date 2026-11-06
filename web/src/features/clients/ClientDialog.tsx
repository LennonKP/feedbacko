import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";
import type { Client } from "../../shared/types";
import { ClientForm } from "./ClientForm";

export function ClientDialog({
  client,
  onClose,
  onSaved,
}: {
  client?: Client;
  onClose: () => void;
  onSaved: (client: Client) => void;
}) {
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogTitle className="sr-only">
          {client ? "Editar cliente" : "Cadastrar cliente"}
        </DialogTitle>
        <ClientForm client={client} onSaved={onSaved} />
        <div className="mt-3">
          <Button variant="outline" onClick={onClose}>
            Cancelar
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
