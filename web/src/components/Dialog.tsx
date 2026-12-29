import { type ReactNode, type SyntheticEvent, useId, useLayoutEffect, useRef } from "react";

type DialogProps = {
  title: string;
  /** Durante um envio o diálogo não fecha, para o resultado não se perder. */
  busy: boolean;
  onClose(): void;
  children: ReactNode;
};

export function Dialog({ title, busy, onClose, children }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();

  useLayoutEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    // close devolve o foco ao botão que abriu o diálogo.
    return () => dialog?.close();
  }, []);

  function handleCancel(event: SyntheticEvent) {
    event.preventDefault();
    if (!busy) onClose();
  }

  function handleClose() {
    if (ref.current && !ref.current.open) onClose();
  }

  return (
    <dialog className="dialog" ref={ref} aria-labelledby={titleId} onCancel={handleCancel} onClose={handleClose}>
      <h2 id={titleId}>{title}</h2>
      {children}
    </dialog>
  );
}

type ConfirmDialogProps = {
  title: string;
  text: string;
  action: string;
  onConfirm(): void;
  onClose(): void;
};

export function ConfirmDialog({ title, text, action, onConfirm, onClose }: ConfirmDialogProps) {
  return (
    <Dialog title={title} busy={false} onClose={onClose}>
      <p>{text}</p>
      <div className="actions actions--end">
        <button className="btn btn--ghost" type="button" onClick={onClose}>
          Cancelar
        </button>
        <button className="btn btn--danger" type="button" onClick={onConfirm}>
          {action}
        </button>
      </div>
    </Dialog>
  );
}
