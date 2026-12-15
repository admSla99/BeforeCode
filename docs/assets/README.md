# Images

The images of the README and the repository page.

- `logo.svg` and `logo-dark.svg`: the logo, drawn by hand, with dark ink for light backgrounds and light ink for dark ones. The README picks one with `prefers-color-scheme`. Change both together.
- `social-preview.svg` and `social-preview.png`: the 1280x640 social preview, the logo with the tagline. The SVG is the source and repeats the logo drawing, so change it with the logo.

## Render the social preview

From the repository root, with Docker:

```
docker run --rm -v "$PWD/docs/assets:/a" -w /a alpine:3 sh -c \
  'apk add -q rsvg-convert font-dejavu && rsvg-convert -w 1280 -h 640 social-preview.svg -o social-preview.png'
```

In Git Bash on Windows, put `MSYS_NO_PATHCONV=1` before `docker` and use `$(pwd -W)` in place of `$PWD`.

GitHub does not take the social preview through its API: upload `social-preview.png` by hand under Settings, General, Social preview.
