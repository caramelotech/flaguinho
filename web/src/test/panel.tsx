import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, useLocation } from "react-router";
import { App } from "../App";
import { FakeApi } from "./fakeApi";

export const api = new FakeApi();

function CurrentPath() {
  const { pathname } = useLocation();
  return <output data-testid="path">{pathname}</output>;
}

export function open(path: string) {
  // Um teste pode abrir outra tela sem desmontar a anterior.
  cleanup();
  api.install();
  return {
    user: userEvent.setup(),
    ...render(
      <MemoryRouter basename="/dashboard" initialEntries={[path]}>
        <CurrentPath />
        <App />
      </MemoryRouter>,
    ),
  };
}

export async function loginAs(email: string, path = "/dashboard/projects") {
  api.signIn(email);
  const view = open(path);
  await screen.findByText(email);
  return view;
}

export function currentPath() {
  return `/dashboard${screen.getByTestId("path").textContent}`;
}
