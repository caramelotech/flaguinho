import { useState } from "react";
import { GENERIC_ERROR } from "../api";
import { useSession } from "../session";
import { Icon } from "./Icon";

export function LogoutButton() {
  const { logout } = useSession();
  const [failed, setFailed] = useState(false);

  async function leave() {
    setFailed(false);
    await logout().catch(() => setFailed(true));
  }

  return (
    <>
      <button className="nav-item" type="button" onClick={() => void leave()}>
        <Icon name="leave" />
        Sair
      </button>
      {failed && (
        <p className="alert" role="alert">
          {GENERIC_ERROR}
        </p>
      )}
    </>
  );
}
