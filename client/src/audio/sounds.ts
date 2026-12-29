import { Gun, What } from "../game/entities";
import type { Reading } from "../game/reading";
import type { Layer } from "./synth";

/** The crack, the body and the boom of a shot. */
function bang(crack: number, ms: number, gain: number, boom: number): Layer[] {
  return [
    { hiss: "highpass", from: crack, to: crack / 2, ms: ms * 0.35, gain: gain * 0.7 },
    { hiss: "lowpass", from: crack * 1.4, to: 180, ms, gain },
    { wave: "triangle", from: boom * 2.4, to: boom, ms: ms * 0.8, gain: gain * 0.9 },
  ];
}

export const shots: Record<number, Layer[]> = {
  [Gun.Revolver]: bang(2400, 190, 0.92, 70),
  [Gun.AK47]: bang(2900, 130, 0.75, 82),
  [Gun.Shotgun]: [
    ...bang(1700, 330, 1.36, 48),
    // And the pump.
    { hiss: "bandpass", from: 2400, to: 1500, ms: 50, gain: 0.22, at: 330 },
    { hiss: "bandpass", from: 1500, to: 2600, ms: 55, gain: 0.25, at: 440 },
  ],
  [Gun.AWP]: [...bang(3400, 420, 1.5, 42), { hiss: "lowpass", from: 900, to: 120, ms: 900, gain: 0.16, at: 60 }],
  [Gun.Uzi]: bang(3600, 75, 0.53, 120),
  [Gun.Gatling]: bang(2500, 85, 0.53, 96),
  [Gun.Bazooka]: [
    { hiss: "bandpass", from: 300, to: 1900, ms: 650, gain: 0.9, attack: 30 },
    { wave: "triangle", from: 160, to: 52, ms: 260, gain: 0.9 },
  ],
  [Gun.PaintGun]: [
    { wave: "sine", from: 620, to: 180, ms: 90, gain: 0.8 },
    { hiss: "bandpass", from: 1100, to: 500, ms: 60, gain: 0.5 },
  ],
};

const poof: Layer[] = [
  { hiss: "bandpass", from: 700, to: 2600, ms: 220, gain: 0.3, attack: 10 },
  { wave: "sine", from: 420, to: 880, ms: 150, gain: 0.12 },
];

const reborn: Layer[] = [
  { wave: "sawtooth", from: 190, to: 520, ms: 420, gain: 0.2, attack: 40, wobble: { hertz: 19, depth: 26 } },
  { wave: "square", from: 520, to: 500, ms: 300, gain: 0.12, at: 380, wobble: { hertz: 12, depth: 20 } },
];

const answered: Layer[] = [
  { wave: "triangle", from: 660, to: 660, ms: 110, gain: 0.24 },
  { wave: "triangle", from: 990, to: 990, ms: 260, gain: 0.24, at: 110 },
];

export const happenings: Record<number, Layer[]> = {
  [What.Explosion]: [
    { hiss: "lowpass", from: 2600, to: 60, ms: 1100, gain: 0.95 },
    { wave: "sine", from: 130, to: 28, ms: 800, gain: 0.9 },
    { hiss: "bandpass", from: 900, to: 300, ms: 700, gain: 0.2, at: 240 },
  ],
  [What.Rustle]: [
    { hiss: "bandpass", from: 3200, to: 2100, ms: 110, gain: 0.16, attack: 25 },
    { hiss: "bandpass", from: 2500, to: 3600, ms: 120, gain: 0.12, at: 90, attack: 30 },
  ],
  // Tactical gas.
  [What.Taunt]: [
    { wave: "sawtooth", from: 118, to: 62, ms: 520, gain: 0.34, attack: 15, wobble: { hertz: 31, depth: 34 } },
    { wave: "square", from: 84, to: 128, ms: 170, gain: 0.16, at: 500, wobble: { hertz: 44, depth: 28 } },
    { hiss: "lowpass", from: 700, to: 260, ms: 560, gain: 0.14, attack: 20 },
  ],
  [What.CrateHit]: [
    { wave: "square", from: 230, to: 130, ms: 60, gain: 0.3 },
    { hiss: "bandpass", from: 1300, to: 600, ms: 90, gain: 0.8 },
  ],
  [What.CrateBroke]: [
    { hiss: "bandpass", from: 1700, to: 420, ms: 260, gain: 0.55 },
    { wave: "square", from: 190, to: 70, ms: 120, gain: 0.2 },
    { hiss: "bandpass", from: 2600, to: 1200, ms: 90, gain: 0.3, at: 110 },
    { hiss: "bandpass", from: 1900, to: 900, ms: 80, gain: 0.22, at: 190 },
  ],
  [What.Pickup]: [
    { wave: "triangle", from: 520, to: 540, ms: 80, gain: 0.24 },
    { wave: "triangle", from: 790, to: 810, ms: 130, gain: 0.24, at: 70 },
  ],
  [What.Bite]: [
    { hiss: "bandpass", from: 2300, to: 700, ms: 70, gain: 0.42 },
    { wave: "sawtooth", from: 210, to: 110, ms: 160, gain: 0.2, wobble: { hertz: 38, depth: 40 } },
  ],
  [What.Splat]: [
    { hiss: "lowpass", from: 1500, to: 240, ms: 150, gain: 0.42 },
    { wave: "sine", from: 340, to: 90, ms: 110, gain: 0.3 },
  ],
  // Beep beep. It is three in the morning.
  [What.Paged]: [0, 140, 420, 560].map((at) => ({ wave: "square", from: 1480, to: 1480, ms: 90, gain: 0.09, at })),
  [What.Honk]: [
    { wave: "square", from: 330, to: 300, ms: 130, gain: 0.15 },
    { wave: "sawtooth", from: 332, to: 250, ms: 130, gain: 0.13 },
    { wave: "square", from: 390, to: 260, ms: 230, gain: 0.17, at: 170 },
    { wave: "sawtooth", from: 394, to: 256, ms: 230, gain: 0.13, at: 170 },
  ],
  [What.Death]: [
    { wave: "sine", from: 900, to: 150, ms: 340, gain: 0.26 },
    { hiss: "highpass", from: 2800, to: 5200, ms: 240, gain: 0.2, at: 40 },
  ],
  [What.Incoming]: [{ wave: "sine", from: 1900, to: 420, ms: 1200, gain: 0.12, attack: 60 }],
  [What.Poof]: poof,
  [What.Reborn]: reborn,
  [What.Borrowed]: [
    { hiss: "highpass", from: 3000, to: 5200, ms: 70, gain: 0.25 },
    { wave: "square", from: 880, to: 440, ms: 90, gain: 0.12, at: 50 },
    { wave: "square", from: 440, to: 220, ms: 130, gain: 0.12, at: 140 },
  ],
  [What.Restarted]: [
    { wave: "square", from: 220, to: 440, ms: 110, gain: 0.13 },
    { wave: "square", from: 440, to: 660, ms: 160, gain: 0.13, at: 120 },
  ],
  [What.Bugged]: [{ wave: "sawtooth", from: 190, to: 230, ms: 620, gain: 0.14, wobble: { hertz: 36, depth: 60 } }],
  [What.Fixed]: [{ hiss: "bandpass", from: 1400, to: 500, ms: 110, gain: 0.4 }],
  [What.Regression]: [
    { wave: "sawtooth", from: 260, to: 210, ms: 260, gain: 0.14, wobble: { hertz: 36, depth: 60 } },
    { wave: "sawtooth", from: 330, to: 280, ms: 320, gain: 0.14, at: 90, wobble: { hertz: 41, depth: 60 } },
  ],
  [What.Answered]: answered,
  [What.Duplicate]: [{ wave: "square", from: 170, to: 150, ms: 420, gain: 0.15 }],
  [What.Smoke]: poof,
  [What.Rise]: reborn,
  [What.Sparkle]: answered,
  [What.Rooted]: [440, 554, 659, 880].map((note, i) => ({
    ...{ wave: "square", from: note, to: note, gain: 0.13, at: i * 90 },
    ms: i === 3 ? 520 : 100,
  })),
  [What.Squeal]: [
    { wave: "sawtooth", from: 760, to: 1650, ms: 170, gain: 0.13, wobble: { hertz: 26, depth: 90 } },
    { wave: "sawtooth", from: 1650, to: 620, ms: 260, gain: 0.13, at: 160, wobble: { hertz: 26, depth: 90 } },
  ],
};

export const hit: Layer[] = [
  { wave: "square", from: 1250, to: 900, ms: 60, gain: 0.4 },
  { hiss: "bandpass", from: 900, to: 400, ms: 110, gain: 0.9 },
];

export const ricochet: Layer[] = [{ wave: "sine", from: 2700, to: 1100, ms: 150, gain: 0.06 }];

/** The player got hurt. */
export const ouch: Layer[] = [
  { wave: "triangle", from: 240, to: 110, ms: 190, gain: 0.8 },
  { hiss: "lowpass", from: 900, to: 200, ms: 130, gain: 0.7 },
];

export const kill: Layer[] = [
  { wave: "square", from: 660, to: 660, ms: 90, gain: 0.12 },
  { wave: "square", from: 880, to: 880, ms: 90, gain: 0.12, at: 80 },
  { wave: "square", from: 1320, to: 1320, ms: 260, gain: 0.13, at: 160 },
];

/** Wah, wah, wah, waaah. */
export const wasted: Layer[] = [311, 294, 277, 262].map((note, i, { length }) => ({
  wave: "sawtooth",
  from: note,
  to: i === length - 1 ? note * 0.9 : note * 0.98,
  ms: i === length - 1 ? 1000 : 300,
  gain: 0.17,
  at: i * 310,
  attack: 40,
  wobble: { hertz: 6, depth: i === length - 1 ? 13 : 4 },
}));

/** The dial-up modem of doom. */
export const alarm: Layer[] = [
  ...[0, 260, 520].map((at): Layer => ({ wave: "square", from: 740, to: 560, ms: 220, gain: 0.11, at })),
  { wave: "sawtooth", from: 90, to: 60, ms: 900, gain: 0.2, attack: 60 },
];

export const dry: Layer[] = [{ hiss: "bandpass", from: 3200, to: 2200, ms: 28, gain: 0.24 }];

export const reload: Layer[] = [
  { hiss: "bandpass", from: 1900, to: 1300, ms: 50, gain: 0.26 },
  { wave: "square", from: 320, to: 210, ms: 35, gain: 0.08 },
];

export const loaded: Layer[] = [
  { hiss: "bandpass", from: 1500, to: 2700, ms: 60, gain: 0.3 },
  { hiss: "bandpass", from: 3000, to: 2300, ms: 40, gain: 0.3, at: 75 },
];

/** The world stops for a new law, in time with .decree in ui/ui.css. */
export const halt: Layer[] = [
  // It runs down.
  { wave: "sawtooth", from: 320, to: 30, ms: 480, gain: 0.3 },
  // The slabs meet.
  { hiss: "lowpass", from: 1800, to: 50, ms: 900, gain: 0.9, at: 760 },
  { wave: "sine", from: 90, to: 26, ms: 1200, gain: 0.95, at: 760 },
];

/** A clock that is held, and the last tick of it. */
export const timeStops: Layer[] = [
  { wave: "sine", from: 70, to: 30, ms: 1100, gain: 0.9 },
  { hiss: "bandpass", from: 5200, to: 160, ms: 700, gain: 0.5, attack: 30 },
  { wave: "sawtooth", from: 700, to: 40, ms: 620, gain: 0.16 },
  { wave: "square", from: 1900, to: 1900, ms: 22, gain: 0.16, at: 900 },
];
export const timeGoesOn: Layer[] = [
  { wave: "square", from: 1900, to: 1900, ms: 22, gain: 0.16 },
  { hiss: "bandpass", from: 160, to: 5200, ms: 420, gain: 0.4, attack: 260, at: 40 },
  { wave: "sawtooth", from: 40, to: 600, ms: 380, gain: 0.14, attack: 200, at: 40 },
];

/** The law is written down, in time with .rules in ui/ui.css and what is written on it. */
export function writing({ text, clauses, signed, stamp }: Reading): Layer[] {
  const ms = stamp * 1000;
  return [
    // Something large breathes behind it.
    { wave: "sine", from: 55, to: 52, ms: ms + 400, gain: 0.12, attack: 2200, wobble: { hertz: 0.7, depth: 3 } },
    { wave: "triangle", from: 82, to: 77, ms: ms + 400, gain: 0.05, attack: 3000, wobble: { hertz: 0.4, depth: 2 } },
    // The number.
    { hiss: "lowpass", from: 2400, to: 90, ms: 380, gain: 0.55, at: 550 },
    { wave: "triangle", from: 150, to: 48, ms: 420, gain: 0.6, at: 550 },
    ...chalk(800, 850),
    ...[text, ...clauses].flat().flatMap((word) => chalk(word.at * 1000, 70)),
    ...chalk(signed * 1000, 500),
    // The stamp.
    { hiss: "bandpass", from: 1500, to: 240, ms: 160, gain: 0.8, at: ms },
    { wave: "sine", from: 170, to: 40, ms: 420, gain: 0.8, at: ms },
  ];
}

function chalk(at: number, ms: number): Layer[] {
  return Array.from({ length: Math.round(ms / 70) }, (_, i) => ({
    ...{ hiss: "highpass" as const, from: 3000 + 900 * (i % 3), to: 2400, ms: 55, gain: 0.16 },
    at: at + i * 70,
  }));
}
