# Images

The images of the README and the repository page.

- `bfc-logo.png`: the logo as drawn, 1254x1254 on its navy background (#000720). Its colors are cyan #22e5f5 and orange #f26a1b.
- `logo.png`: the logo of the README, made from `bfc-logo.png`: cropped to the drawing, corners rounded, 440x440 (shown at 220). The navy square works on light and dark pages alike.
- `social-preview.svg` and `social-preview.png`: the 1280x640 social preview, `logo.png` with the name and the tagline. The SVG is the source.

## Make logo.png again

After a change to `bfc-logo.png`, from the repository root, with Python and Pillow:

```
python - <<'PY'
from PIL import Image, ImageDraw
src = Image.open('docs/assets/bfc-logo.png').convert('RGB')
cx, cy, side, size = 624, 636, 980, 440  # centre and side of the crop, output size
big = size * 4
im = src.crop((cx - side // 2, cy - side // 2, cx + side // 2, cy + side // 2)).resize((big, big), Image.LANCZOS).convert('RGBA')
mask = Image.new('L', (big, big), 0)
ImageDraw.Draw(mask).rounded_rectangle((0, 0, big - 1, big - 1), radius=int(big * 0.22), fill=255)
im.putalpha(mask)
im.resize((size, size), Image.LANCZOS).save('docs/assets/logo.png', optimize=True)
PY
```

Then render the social preview again.

## Render the social preview

From the repository root, with Docker:

```
docker run --rm -v "$PWD/docs/assets:/a" -w /a alpine:3 sh -c \
  'apk add -q rsvg-convert font-dejavu && rsvg-convert -w 1280 -h 640 social-preview.svg -o social-preview.png'
```

In Git Bash on Windows, put `MSYS_NO_PATHCONV=1` before `docker` and use `$(pwd -W)` in place of `$PWD`.

GitHub does not take the social preview through its API: upload `social-preview.png` by hand under Settings, General, Social preview.
