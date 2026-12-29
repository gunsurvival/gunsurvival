import {
  BlurFilter,
  ColorMatrixFilter,
  type Container,
  defaultFilterVert,
  Filter,
  GlProgram,
  Graphics,
  NoiseFilter,
} from "pixi.js";
import type { Screen } from "../game/laws";
import { colorOf } from "./zones";

const FLASH_MS = 260;

/** What laws put between everybody and the world: filters and a color. */
export class Lens {
  readonly root = new Graphics();
  private name = "none";
  private hue: ColorMatrixFilter | undefined;
  private age = 0;
  private law: Filter | undefined;
  // Time stands still: the colors turn over for a moment, and are gone until it goes on.
  private readonly stillness = new ColorMatrixFilter();
  private stillFor = 0;

  constructor(private readonly world: Container) {
    this.root.visible = false;
  }

  update({ filter, color }: Screen, still: boolean, width: number, height: number, elapsed: number) {
    this.age += elapsed;
    if (filter !== this.name) {
      this.name = filter;
      const made = make(filter);
      this.hue = filter === "hue" && made instanceof ColorMatrixFilter ? made : undefined;
      this.law = made;
      this.apply(still);
    }
    if (still !== this.stillFor > 0) this.apply(still);
    const flashed = this.stillFor >= FLASH_MS;
    this.stillFor = still ? this.stillFor + Math.max(1, elapsed) : 0;
    if (!flashed && this.stillFor >= FLASH_MS) {
      this.stillness.desaturate();
      this.stillness.brightness(1.5, true);
    }
    this.hue?.hue((this.age / 12) % 360, false);
    this.root.visible = color !== "";
    if (color !== "")
      this.root
        .clear()
        .rect(0, 0, width, height)
        .fill({ color: colorOf(color), alpha: 0.2 });
  }

  private apply(still: boolean) {
    if (still && this.stillFor === 0) this.stillness.negative(false);
    this.world.filters = [...(this.law ? [this.law] : []), ...(still ? [this.stillness] : [])];
  }
}

/** By the names of Filters in server/internal/law. */
function make(name: string): Filter | undefined {
  const matrix = new ColorMatrixFilter();
  switch (name) {
    case "gray":
      matrix.desaturate();
      return matrix;
    case "invert":
      matrix.negative(false);
      return matrix;
    case "sepia":
      matrix.sepia(false);
      return matrix;
    case "night":
      matrix.night(0.25, false);
      return matrix;
    case "hue":
      return matrix;
    case "blur":
      return new BlurFilter({ strength: 5, quality: 3 });
    case "noise":
      return new NoiseFilter({ noise: 0.45 });
    case "pixels":
      return pixels();
    default:
      return undefined;
  }
}

function pixels(): Filter {
  return new Filter({
    glProgram: GlProgram.from({
      vertex: defaultFilterVert,
      fragment: `
        in vec2 vTextureCoord;
        out vec4 finalColor;
        uniform sampler2D uTexture;
        uniform vec4 uInputSize;
        uniform vec4 uInputClamp;
        void main() {
          vec2 block = 9.0 * uInputSize.zw;
          vec2 at = (floor(vTextureCoord / block) + 0.5) * block;
          finalColor = texture(uTexture, clamp(at, uInputClamp.xy, uInputClamp.zw));
        }`,
    }),
    resources: {},
  });
}
