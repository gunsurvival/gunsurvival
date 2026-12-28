import { el } from "./dom";
import "./ui.css";

const RETRY_MS = 1500;

/**
 * Instead of everything else.
 *
 * @param isUp whether the server answers again
 */
export function noServer(joined: boolean, isUp: () => Promise<boolean>): HTMLElement {
  // The seat waits for a while, so most players are back before they have read this.
  const retrying = setInterval(async () => {
    if (!(await isUp())) return;
    clearInterval(retrying);
    location.reload();
  }, RETRY_MS);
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
