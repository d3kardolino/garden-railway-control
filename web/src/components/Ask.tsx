import { useState } from "react";

/* window.prompt und window.confirm sind keine verlässliche Grundlage: In
   manchen Browsern — unter anderem in der Vorschau dieses Projekts — werfen
   sie schlicht "prompt() is not supported", und der Aufrufer bricht mitten
   in seiner Arbeit ab. Genau daran scheiterte das Anlegen eines Bereichs,
   ohne dass man es gesehen hätte. Deshalb fragt die App selbst. */

type Request = {
  title: string;
  hint?: string;
  value: string | null;
  confirmLabel: string;
  resolve: (value: string | null) => void;
};

export function useAsk() {
  const [req, setReq] = useState<Request | null>(null);
  const [draft, setDraft] = useState("");

  /** Fragt nach Text. Liefert null, wenn abgebrochen wird. */
  const askText = (title: string, value = "", hint?: string, confirmLabel = "Übernehmen") =>
    new Promise<string | null>((resolve) => {
      setDraft(value);
      setReq({ title, hint, value, confirmLabel, resolve });
    });

  /** Fragt nach einer Bestätigung. */
  const askConfirm = (title: string, hint?: string, confirmLabel = "Ja") =>
    new Promise<boolean>((resolve) => {
      setDraft("");
      setReq({
        title,
        hint,
        value: null,
        confirmLabel,
        resolve: (v) => resolve(v !== null),
      });
    });

  const close = (value: string | null) => {
    req?.resolve(value);
    setReq(null);
  };

  const dialog = req ? (
    <div className="fixed inset-0 z-30 flex items-center justify-center bg-black/40 p-4">
      <form
        className="card w-full max-w-sm space-y-3 p-4"
        onSubmit={(e) => {
          e.preventDefault();
          close(req.value === null ? "" : draft);
        }}
      >
        <h2 className="font-bold">{req.title}</h2>
        {req.hint && <p className="hint px-0">{req.hint}</p>}
        {req.value !== null && (
          <input
            autoFocus
            className="input"
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
          />
        )}
        <div className="flex gap-2">
          <button type="submit" className="btn btn-primary flex-1">
            {req.confirmLabel}
          </button>
          <button type="button" className="btn flex-1" onClick={() => close(null)}>
            Abbrechen
          </button>
        </div>
      </form>
    </div>
  ) : null;

  return { askText, askConfirm, dialog };
}
