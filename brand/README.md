# Honeydew 2 brand

The Honeydew 2 logo, icons, colors and type, and how to use them. The mark is the melon slice from version 1 (`public/logo.png` and the app icons in Hudsonville-Digital-Foundry/honeydew-v1), redrawn as a vector so it scales. The colors and type come from what Honeydew 2 already uses (`resources/css/app.css`, `public/manifest.webmanifest` and the sign-in page in `resources/js/components/front.tsx`).

![The Honeydew 2 logo on light and dark backgrounds, and the melon at four sizes](preview.png)

## The mark and the logo

- **The mark** is a melon slice with a face: a half circle of honeydew, tipped to the right, with a dark green rind, light green flesh, a pale heart, two dot eyes and a small smile, all inside a heavy black outline.
- **The logo** is the melon followed by "Honeydew 2" in Atkinson Hyperlegible Next at weight 700, the way the sign-in page sets the name. The name's cap height is centred on the melon, and the gap between them is about a quarter of the melon's height. Use the files; don't rebuild the logo by typing the name next to the melon.
- **App icons** put the melon on a night-blue square (`#1D2B4A`, the app's theme color), because home screens and browser tabs need a square.

## Files

All logo and mark files have transparent backgrounds. SVGs have their text turned into outlines, so they look the same without the font installed.

| File | Use it for |
| --- | --- |
| `svg/logo-light-mode.svg` | The logo on white or light backgrounds (navy text) |
| `svg/logo-dark-mode.svg` | The logo on dark backgrounds (pale text) |
| `svg/mark.svg` | The melon alone, on nothing |
| `svg/mark-tile.svg` | The melon on a rounded night-blue tile: the favicon (`public/icon.svg`) |
| `svg/mark-square.svg` | The melon on a full-bleed night-blue square, for platforms that round the corners themselves (iOS home screen, Android, GitHub and social avatars). `public/icon-180.png` and `public/icon-512.png` are this file. |
| `png/logo-*-{48,96,192}h.png` | Each logo at 48, 96 and 192 px tall (1x, 2x and 4x of a 48 px header) |
| `png/mark-*.png`, `png/mark-tile-*.png`, `png/mark-square-*.png` | Each mark from 16 to 1024 px tall, including 180 (Apple touch icon) and 192 and 512 (web app manifest) |

There is no one-color version. The melon is its colors, and a single color turns it into a lemon wedge. Where only one color is possible (engraving, a rubber stamp), set the name alone in Atkinson Hyperlegible Next Bold.

## Colors

| Name | Hex | Where |
| --- | --- | --- |
| Rind | `#ABCB28` | The melon's rind. Only in the mark. |
| Flesh | `#E1F35B` | The melon's flesh. Only in the mark. |
| Heart | `#F5FF93` | The melon's pale middle. Only in the mark. |
| Outline | `#000000` | The melon's outline and face |
| Night | `#1D2B4A` | Text in light mode, the night house, the app icon background, the app's theme color |
| Lamp | `#FFD35C` | The lit windows of the night house. In the app it means one thing only: something is due. Never use it for decoration, buttons or highlights, and never in the logo. |
| Melon | `#DCEBB5` | The moon, soft fills in light mode (`#35491F` in dark mode) |
| Leaf | `#456D17` | Links, success and focus rings in light mode (`#B9D97D` in dark mode) |
| Room | `#2D3F68` | The rooms in the night house |
| Paper | `#FFFFFF` | Page background in light mode (`#10182B` in dark mode) |
| Pale | `#E9EEDD` | Text in dark mode, the name in the dark-mode logo, text on the night sky |
| Quiet | `#56617C` | Secondary text in light mode (`#A6B0C8` in dark mode) |
| Alarm | `#B3311F` | Errors and overdue in light mode (`#FF9D8C` in dark mode) |

The full token list is in `resources/css/app.css`, written with `light-dark()` so each token carries both modes.

Contrast: night on white is 14:1, pale on the dark-mode paper is 14.9:1, and leaf on white is 6.1:1, all past WCAG AA. The melon's greens are for the mark only: they are too light to carry text on white.

## Type

- **Atkinson Hyperlegible Next** (variable, SIL Open Font License), from `@fontsource-variable/atkinson-hyperlegible-next` in the app and Google Fonts elsewhere. It keeps 0 and O, and 1, l and I apart, which matters in an app full of model and serial numbers.
- Body text at 400 and 17 px, headings and the name at 700, labels at 600 to 650.
- Fallback stack: `ui-sans-serif, system-ui, sans-serif`.

## Using the logo

- **Pick the file by background.** Light backgrounds take `logo-light-mode`, dark backgrounds take `logo-dark-mode`. On a photo, put the logo on a plain area of the image.
- **Clear space.** Keep at least half the mark's height clear on every side of the logo, and a quarter of it around the mark alone. Nothing else (text, edges, other logos) goes in that space.
- **Minimum size.** The logo at 24 px tall on screen and 6 mm (a quarter inch) in print. Below that, use the melon alone. At 16 px the face is a few pixels, so use the tile there, where the navy keeps the slice readable.
- **On dark backgrounds** the black outline fades into navy and charcoal. The melon still reads by its color, so keep the background plain behind it.
- **Next to the HDF logo.** Honeydew 2 is made by Hudsonville Digital Foundry. When both appear, keep them apart at the same height with the clear space between, and don't merge them into one lockup.

## Do and don't

Do:

- Scale the files evenly (lock the aspect ratio).
- Use the full-bleed `mark-square` where the platform rounds corners for you, `mark-tile` for favicons, and the plain melon everywhere else.
- Write the product name as "Honeydew 2" in titles, headers and the logo. Running prose can say "Honeydew".

Don't:

- Recolor the melon, change its face, flip it, or turn it into a full circle or a different fruit.
- Use the lamp yellow anywhere it doesn't mean "due", including in the logo.
- Stretch, rotate, outline, add shadows or gradients, or put the logo in a box or panel. The files are transparent on purpose.
- Rearrange the parts (name above the mark, name on the left) or change the font of the name.
- Use the light-mode logo on a dark background or the reverse.
- Write "HoneyDew", "Honey Dew", "Honeydew2" or "Honeydew v2".
- Use the version 1 wordmark (the black rounded "Honeydew" in `honeydew-v1/public/logo.png`). The melon carried over; the name is now "Honeydew 2" in the app's font.

## Writing

Copy is plain and specific: "Mark done", "Add a room". Sentence case, no exclamation points, no em dashes and no "not X, but Y" phrasing. Honeydew 2 is open source under the AGPL-3.0.

## Rebuilding the files

`source/build.py` draws every SVG and PNG in this folder and `preview.png` from the melon's shapes and the font. After a rebuild, copy `svg/mark-tile.svg` to `public/icon.svg` and `png/mark-square-180.png` and `png/mark-square-512.png` to `public/icon-180.png` and `public/icon-512.png`.

```sh
pip install fonttools skia-pathops cairosvg pillow
mkdir -p /tmp/fonts && curl -sSLo '/tmp/fonts/AtkinsonHyperlegibleNext[wght].ttf' 'https://raw.githubusercontent.com/google/fonts/main/ofl/atkinsonhyperlegiblenext/AtkinsonHyperlegibleNext%5Bwght%5D.ttf'
python3 brand/source/build.py /tmp/fonts
```
