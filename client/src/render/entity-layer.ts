import { Container } from "pixi.js";

/** How one entity looks. Each kind of entity has its own implementation. */
export interface EntityView<State> {
  readonly root: Container;
  /** @param elapsed since the last frame, in milliseconds */
  update(state: State, elapsed: number): void;
}

/** Keeps one view for every entity of a kind: adds new ones, removes those that are gone. */
export class EntityLayer<State extends { id: number | string }> {
  readonly root = new Container();
  private readonly views = new Map<number | string, EntityView<State>>();

  constructor(private readonly createView: (state: State) => EntityView<State>) {}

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
