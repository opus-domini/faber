import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { Interface, createApp } from "./app/interface";
import "./styles/index.css";

const root = document.getElementById("root");
if (root) {
  createRoot(root).render(
    <StrictMode>
      <Interface app={createApp()} />
    </StrictMode>,
  );
}
