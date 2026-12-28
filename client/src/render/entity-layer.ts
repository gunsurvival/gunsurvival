import { Container } from "pixi.js";

/** How one entity looks. Each kind of entity has its own implementation. */
export interface EntityView<State> {
  readonly root: Container;
  /** @param elapsed since the last frame, in milliseconds */
  update(state: State, elapsed: number): void;
}

/** Keeps one view for every entity of a kind: adds new ones, removes those that are gone. */
export class EntityLayer<State extends { id: number | string }, View extends EntityView<State> = EntityView<State>> {
  readonly root = new Container();
  private readonly views = new Map<number | string, View>();

  constructor(private readonly createView: (state: State) => View) {}

  get(id: number | string): View | undefined {
    return this.views.get(id);
  }

  each(visit: (view: View) => void) {
    for (const view of this.views.values()) visit(view);
  }

  /** Forgets all views, so that the next drawing makes new ones. */
  clear() {
    for (const view of this.views.values()) view.root.destroy({ children: true });
    this.views.clear();
  }

  draw(states: State[], elapsed: number) {
    const present = new Set(states.map((state) => state.id));
    for (const [id, view] of this.views) {
      if (present.has(id)) continue;
      view.root.destroy({ children: true });
      this.views.delete(id);
    }
    for (const state of states) {
      let view = this.views.get(state.id);
      if (!view) {
        view = this.createView(state);
        this.views.set(state.id, view);
        this.root.addChild(view.root);
      }
      view.update(state, elapsed);
    }
  }
}
