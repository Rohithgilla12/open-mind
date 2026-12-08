#!/bin/sh
# Create a new video project next to launch-teaser/.
#   ./new-video.sh feature-lenses            # 1920x1080
#   ./new-video.sh feature-lenses portrait   # 1080x1920, for Reels and Shorts
#   ./new-video.sh feature-lenses square     # 1080x1080
set -eu

name=${1:-}
shape=${2:-landscape}
cd "$(dirname "$0")"

case "$name" in
  "" | -* | *[!a-z0-9-]*)
    echo "usage: ./new-video.sh <kebab-case-name> [landscape|portrait|square]" >&2
    exit 1
    ;;
esac
if [ -e "$name" ]; then
  echo "$name already exists" >&2
  exit 1
fi
case "$shape" in
  landscape) w=1920 h=1080 ;;
  portrait) w=1080 h=1920 ;;
  square) w=1080 h=1080 ;;
  *)
    echo "shape must be landscape, portrait or square" >&2
    exit 1
    ;;
esac

mkdir -p "$name/assets"
ln -s ../brand.css "$name/brand.css"
ln -s ../../../../apps/web/public/marketing "$name/assets/marketing"
cp launch-teaser/hyperframes.json "$name/hyperframes.json"
printf '{\n  "id": "%s",\n  "name": "%s"\n}\n' "$name" "$name" > "$name/meta.json"
sed -e "s/__ID__/$name/g" -e "s/__W__/$w/g" -e "s/__H__/$h/g" -e "s/__SHAPE__/$shape/g" \
  _template.html > "$name/index.html"

echo "Created $name/ ($w x $h). Next:"
echo "  npm run dev -- $name"
echo "  npm run check -- $name"
