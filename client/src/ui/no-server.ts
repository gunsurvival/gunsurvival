import { el } from "./dom";
import "./ui.css";

/** Instead of everything else. */
export function noServer(joined: boolean): HTMLElement {
  const retry = el("button.button", { type: "button" }, el("span", {}, "Try again"));
  retry.addEventListener("click", () => location.reload());
  return el(
    "div.ui",
    {},
    el(
      "div.lost-connection",
      { role: "alert" },
      el("h2.outlined", {}, joined ? "The server rage-quit" : "Nobody opens the door"),
      el("p.outlined", {}, joined ? "It happens to the best of us." : "The server is asleep, or your internet is."),
      retry,
    ),
  );
}
