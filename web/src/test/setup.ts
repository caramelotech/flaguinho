import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// O jsdom 31 não implementa showModal e close do <dialog>.
HTMLDialogElement.prototype.showModal = function () {
  this.open = true;
};

HTMLDialogElement.prototype.close = function () {
  if (!this.open) return;
  this.open = false;
  this.dispatchEvent(new Event("close"));
};

afterEach(cleanup);
