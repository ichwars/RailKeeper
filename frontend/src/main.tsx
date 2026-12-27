import React from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app/App";
import "./app/styles.css";
import { readLanguage, setLanguage } from "./shared/i18n";
import { refreshTheme } from "./shared/theme";

setLanguage(readLanguage());
refreshTheme();

createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
