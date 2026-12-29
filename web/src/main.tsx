import "@fontsource/ibm-plex-sans/latin-400.css";
import "@fontsource/ibm-plex-sans/latin-600.css";
import "@fontsource/ibm-plex-mono/latin-400.css";
import "@fontsource/ibm-plex-mono/latin-600.css";
import "../../site/assets/css/tokens/tokens.css";
import "../../site/assets/css/tokens/familia.css";
import "../../site/assets/css/tokens/flaguinho.css";
import "./styles.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router";
import { App } from "./App";

const BASE_PATH = "/dashboard";

function isInsideDashboard(pathname: string): boolean {
  return pathname === BASE_PATH || pathname.startsWith(`${BASE_PATH}/`);
}

if (isInsideDashboard(location.pathname)) {
  createRoot(document.getElementById("root")!).render(
    <StrictMode>
      <BrowserRouter basename={BASE_PATH}>
        <App />
      </BrowserRouter>
    </StrictMode>,
  );
} else {
  // O servidor também entrega a tela em /v1/dashboard/, onde as rotas não casam.
  location.replace(`${BASE_PATH}/`);
}
