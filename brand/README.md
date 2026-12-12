# Honeydew 2 brand

The Honeydew 2 logo, icons, colors and type, and how to use them. Everything here comes from what the app already uses (`public/icon.svg`, `public/manifest.webmanifest`, `resources/css/app.css` and the sign-in page in `resources/js/components/front.tsx`). Nothing was redesigned; the files just make it usable outside the code.

![The Honeydew 2 logo on light and dark backgrounds, and the mark at four sizes](preview.png)

## The mark and the logo

- **The mark** is the house at night: a navy sky with a pale moon, the house in two blues, one lit yellow window, and a strip of green lawn. It is the app's home-screen icon and the small version of the night house on the home page, where a light means something is due.
- **The logo** is the mark on a rounded tile followed by "Honeydew 2" in Atkinson Hyperlegible Next at weight 700, the way the sign-in page sets the name. The name's cap height is centred on the mark, and the gap between them is about a third of the mark's width. Use the files; don't rebuild the logo by typing the name next to the mark.

## Files

All files have transparent backgrounds. SVGs have their text turned into outlines, so they look the same without the font installed.

| File | Use it for |
| --- | --- |
| `svg/logo-light-mode.svg` | The logo on white or light backgrounds (navy text) |
| `svg/logo-dark-mode.svg` | The logo on dark backgrounds (pale text) |
| `svg/mark.svg` | The mark alone, on a rounded tile |
| `svg/mark-square.svg` | Full-bleed square, the same as `public/icon.svg`, for platforms that round the corners themselves (iOS home screen, Android, GitHub and social avatars) |
| `png/logo-*-{48,96,192}h.png` | Each logo at 48, 96 and 192 px tall (1x, 2x and 4x of a 48 px header) |
| `png/mark-{16...1024}.png`, `png/mark-square-{16...1024}.png` | The mark from 16 to 1024 px, including 180 (Apple touch icon) and 192 and 512 (web app manifest) |

There is no one-color version. The lit window is what the mark means, and a single color loses it. Where only one color is possible (engraving, a rubber stamp), set the name alone in Atkinson Hyperlegible Next Bold.

## Colors

| Name | Hex | Where |
| --- | --- | --- |
| Night | `#1D2B4A` | The sky in the mark, the night house, text in light mode, the app's theme color. The brand color. |
| Lamp | `#FFD35C` | The lit window. In the app it means one thing only: something is due. Never use it for decoration, buttons or highlights. |
| Melon | `#DCEBB5` | The moon, soft fills in light mode (`#35491F` in dark mode) |
| Leaf | `#456D17` | Links, success and focus rings in light mode (`#B9D97D` in dark mode) |
| Wall | `#93A3C9` | The house's walls in the mark |
| Room | `#2D3F68` | The rooms in the night house |
| Lawn | `#3C5C33` | The ground in the mark |
| Paper | `#FFFFFF` | Page background in light mode (`#10182B` in dark mode) |
| Pale | `#E9EEDD` | Text in dark mode, the name in the dark-mode logo, text on the night sky |
| Quiet | `#56617C` | Secondary text in light mode (`#A6B0C8` in dark mode) |
| Alarm | `#B3311F` | Errors and overdue in light mode (`#FF9D8C` in dark mode) |

The full token list is in `resources/css/app.css`, written with `light-dark()` so each token carries both modes.

Contrast: night on white is 14:1, pale on the dark-mode paper is 14.9:1, and leaf on white is 6.1:1, all past WCAG AA. The lamp is 9.8:1 against night, which is why the window reads at 16 px.

## Type

- **Atkinson Hyperlegible Next** (variable, SIL Open Font License), from `@fontsource-variable/atkinson-hyperlegible-next` in the app and Google Fonts elsewhere. It keeps 0 and O, and 1, l and I apart, which matters in an app full of model and serial numbers.
- Body text at 400 and 17 px, headings and the name at 700, labels at 600 to 650.
- Fallback stack: `ui-sans-serif, system-ui, sans-serif`.

## Using the logo

- **Pick the file by background.** Light backgrounds take `logo-light-mode`, dark backgrounds take `logo-dark-mode`. On a photo, put the logo on a plain area of the image.
- **Clear space.** Keep at least half the mark's height clear on every side of the logo, and a quarter of it around the mark alone. Nothing else (text, edges, other logos) goes in that space.
- **Minimum size.** The logo at 24 px tall on screen and 6 mm (a quarter inch) in print. Below that, use the mark alone. The mark holds up at 16 px, though the moon and window are only a few pixels there.
- **Next to the HDF logo.** Honeydew 2 is made by Hudsonville Digital Foundry. When both appear, keep them apart at the same height with the clear space between, and don't merge them into one lockup.

## Do and don't

Do:

- Scale the files evenly (lock the aspect ratio).
- Use the full-bleed `mark-square` where the platform rounds corners for you, and the rounded `mark` everywhere else.
- Write the product name as "Honeydew 2" in titles, headers and the logo. Running prose can say "Honeydew".

Don't:

- Recolor the mark or its parts, turn the window off, or add more lit windows.
- Use the lamp yellow anywhere it doesn't mean "due".
- Stretch, rotate, outline, add shadows or gradients, or put the logo in a box or panel. The files are transparent on purpose.
- Rearrange the parts (name above the mark, name on the left) or change the font of the name.
- Use the light-mode logo on a dark background or the reverse.
- Write "HoneyDew", "Honey Dew", "Honeydew2" or "Honeydew v2".
- Use the version 1 look. Version 1 (Hudsonville-Digital-Foundry/honeydew-v1) is archived and its screenshots and icons aren't this brand.

## Writing

Copy is plain and specific: "Mark done", "Add a room". Sentence case, no exclamation points, no em dashes and no "not X, but Y" phrasing. Honeydew 2 is open source under the AGPL-3.0.

## Rebuilding the files

`source/build.py` draws every SVG and PNG in this folder and `preview.png` from the mark and the font. To change the mark or the colors, change them in the app first (`public/icon.svg`, `resources/css/app.css`), then here, and rebuild:

```sh
pip install fonttools skia-pathops cairosvg pillow
mkdir -p /tmp/fonts && curl -sSLo '/tmp/fonts/AtkinsonHyperlegibleNext[wght].ttf' 'https://raw.githubusercontent.com/google/fonts/main/ofl/atkinsonhyperlegiblenext/AtkinsonHyperlegibleNext%5Bwght%5D.ttf'
python3 brand/source/build.py /tmp/fonts
```
