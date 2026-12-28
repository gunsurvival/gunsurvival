/** A burst of hiss, through a filter that moves from one frequency to another. */
type Noise = { hiss: "lowpass" | "highpass" | "bandpass"; from: number; to: number };
/** A note that glides from one frequency to another. */
type Tone = { wave: OscillatorType; from: number; to: number; wobble?: { hertz: number; depth: number } };

/** One layer of a sound. Times are in milliseconds. */
export type Layer = (Noise | Tone) & { ms: number; gain: number; at?: number; attack?: number };

const SILENCE = 0.0001; // an exponential ramp cannot reach 0

/** Makes every sound from scratch, so that there is nothing to download. */
export class Synth {
  private readonly hiss: AudioBuffer;

  constructor(private readonly context: AudioContext) {
    const { sampleRate } = context;
    this.hiss = context.createBuffer(1, sampleRate, sampleRate);
    const samples = this.hiss.getChannelData(0);
    for (let i = 0; i < samples.length; i++) samples[i] = Math.random() * 2 - 1;
  }

  /** @param pitch multiplies every frequency */
  play(layers: Layer[], to: AudioNode, pitch = 1) {
    for (const layer of layers) this.layer(layer, to, pitch);
  }

  private layer(layer: Layer, to: AudioNode, pitch: number) {
    const { context } = this;
    const { ms, gain, at = 0, attack = 2 } = layer;
    const start = context.currentTime + at / 1000;
    const end = start + ms / 1000;
    const volume = context.createGain();
    volume.gain.setValueAtTime(SILENCE, start);
    volume.gain.exponentialRampToValueAtTime(gain, start + attack / 1000);
    volume.gain.exponentialRampToValueAtTime(SILENCE, end);
    volume.connect(to);

    const glide = (frequency: AudioParam) => {
      frequency.setValueAtTime(layer.from * pitch, start);
      frequency.exponentialRampToValueAtTime(layer.to * pitch, end);
    };
    if ("hiss" in layer) {
      const source = context.createBufferSource();
      source.buffer = this.hiss;
      source.loop = true;
      const filter = context.createBiquadFilter();
      filter.type = layer.hiss;
      glide(filter.frequency);
      source.connect(filter).connect(volume);
      source.start(start, Math.random());
      source.stop(end);
      return;
    }
    const source = context.createOscillator();
    source.type = layer.wave;
    glide(source.frequency);
    if (layer.wobble) {
      const wobble = context.createOscillator();
      const depth = context.createGain();
      wobble.frequency.value = layer.wobble.hertz;
      depth.gain.value = layer.wobble.depth * pitch;
      wobble.connect(depth).connect(source.frequency);
      wobble.start(start);
      wobble.stop(end);
    }
    source.connect(volume);
    source.start(start);
    source.stop(end);
  }
}
