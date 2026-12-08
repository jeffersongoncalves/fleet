import { Browser } from "@wailsio/runtime";
import { mount } from "svelte";
import "./app.css";
import App from "./App.svelte";

// Every external link opens in the system browser, never inside the app window.
document.addEventListener("click", (e) => {
  const a = (e.target as Element).closest?.("a[href^='http']") as HTMLAnchorElement | null;
  if (a) {
    e.preventDefault();
    Browser.OpenURL(a.href);
  }
});

mount(App, { target: document.getElementById("app")! });
