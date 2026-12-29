# Gun Survival: design system

The code is `client/src/ui/ui.css`; the mock-ups in `tools/build.py` use that same file, so the canvas and the game
cannot drift apart. Words live in `client/src/ui/words.ts`.

## Idea

The interface is made of what lies around in the world: crate wood, the bandit's plaid scarf, cream paper labels. All
of it has the thick dark outline and flat colours of the sprites. The tone is deadpan: the game never takes a death
seriously and never explains a joke.

## Tokens

| Token | Value | For |
|---|---|---|
| ink | `#20262b` | every outline, 4px, and the 5px "stand" below things |
| cream | `#fff4dd` | text on dark, labels, inputs |
| plaid (red `#dd3b2a` + peach `#ffa877`) | | the one thing that matters on a screen: Play, Back in |
| leaf | `#58c472` | health, hidden |
| gold | `#ffd23f` | crown, names in the feed, keyboard focus |
| wood `#b8621f` / `#7c3b12` | | the gun in hand |
| forest `#1d3b2f` / `#10231c` | | ground, panels at 82 % |

- **Type.** Bungee for shouting (logo, numbers, WASTED), Baloo 2 for everything else. Both have Vietnamese letters,
  because players type their names. Text straight on the world has a 6px ink stroke.
- **Shape.** 14px corners, no soft shadows, no gradients except the hard shine on the health bar.
- **Icons.** Emoji are how laws name a picture, but nobody sees those of the system if it can be helped: the usual ones
  are drawn like the sprites (`client/src/assets/icons/`: ink outline, two flat colours, one shine, animals look left),
  all others get the same outline.
- **Movement.** Things drop in with a little overshoot (220 ms); WASTED slams. Nothing moves with
  `prefers-reduced-motion`.

## Screens

- **Menu.** One screen over the live match: logo, a random line, name, Play, keys. The bandit in the logo looks at the
  cursor.
- **HUD.** The middle belongs to the fight. Who leads is top left, deaths top right, health bottom middle, guns bottom
  right, as in other shooters of this kind, so nobody has to learn it. Moods (hidden, painted, crowned) are above the
  health because they change what is safe to do.
- **Ping.** Bars and milliseconds in the heading of the board, not a panel: it is fine most of the time. Gold from
  80 ms; red from 150, where the server stops making up for it.
- **Chat.** Bottom left, outlined text without a panel, so that talk is not taken for news; the same line is in a
  bubble over the head of whoever said it, if they are in sight. Lines fade after 8 seconds and come back while one
  writes. The box opens with Enter, and a click into the world closes it but keeps the text.
- **Laws.** In force by their number, like articles of a tournament: number and up to three words under the board, the
  rest after a click. No icons there. The dialog is one box and a button that has to be held down, because a wish costs
  a hundred points; ideas are plain lines below that only fill the box.
- **Decree.** A new law stops the world. It loses its colour, two torn slabs of ink close, and the law is written on
  them: rules in force on top (the one that has to go is struck out), a giant plaid number, name, sentence, clauses,
  who paid, and a stamp. Ink `#14191d` is only used here. The words come as fast as one reads: seven seconds or so, then the slabs part.
- **Death.** The camera stays with the killer, so the screen only darkens at the edges. WASTED, one line that says
  what happened, and the seconds until coming back.
- **No server.** A joke, the truth, and one button.
