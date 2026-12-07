// Generates the panel's icons from one 16×16 pixel drawing: a window of the
// panel with the ▶ cursor next to two menu lines and an HP bar below.
//
//   node scripts/icons.mjs        (or: npm run icons)
//
// Writes into public/, which Vite copies to the root of the build:
//   favicon.svg           browser tab (sharp at any size)
//   favicon-32.png        tab icon for browsers without SVG favicons
//   apple-touch-icon.png  180×180, iOS home screen (iOS rounds the corners)
//   icon-192.png          Android home screen
//
// Only Node's built-ins are used (zlib for PNG compression). The colors are
// the DESIGN.md tokens, repeated here because a build script cannot read CSS.

import { writeFileSync, mkdirSync } from 'node:fs';
import { deflateSync, crc32 } from 'node:zlib';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const colors = {
  W: '#EEF0FF', // window-border
  B: '#17206A', // window
  Y: '#FFD24A', // cursor
  L: '#B9C1FF', // text-muted
  G: '#5BE38C', // hp-full
  D: '#0D1450', // well (bar track)
};
const background = '#2E3880'; // bg-a, behind the full-bleed iOS icon

// prettier-ignore
const grid = [
  '..WWWWWWWWWWWW..',
  '.WBBBBBBBBBBBBW.',
  'WBBBBBBBBBBBBBBW',
  'WBBYBBBBBBBBBBBW',
  'WBBYYBBBBBBBBBBW',
  'WBBYYYBBLLLLLBBW',
  'WBBYYYYBBBBBBBBW',
  'WBBYYYBBLLLLBBBW',
  'WBBYYBBBBBBBBBBW',
  'WBBYBBBBBBBBBBBW',
  'WBBBBBBBBBBBBBBW',
  'WBBGGGGGGGGDDBBW',
  'WBBGGGGGGGGDDBBW',
  'WBBBBBBBBBBBBBBW',
  '.WBBBBBBBBBBBBW.',
  '..WWWWWWWWWWWW..',
];
const SIZE = grid.length;

const out = join(dirname(fileURLToPath(import.meta.url)), '..', 'public');
mkdirSync(out, { recursive: true });

/** SVG: one rect per horizontal run of the same color. */
function svg() {
  const rects = [];
  grid.forEach((row, y) => {
    let x = 0;
    while (x < SIZE) {
      const c = row[x];
      let end = x;
      while (end < SIZE && row[end] === c) end++;
      if (c !== '.') rects.push(`<rect x="${x}" y="${y}" width="${end - x}" height="1" fill="${colors[c]}"/>`);
      x = end;
    }
  });
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${SIZE} ${SIZE}" shape-rendering="crispEdges">${rects.join('')}</svg>\n`;
}

const rgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));

/**
 * PNG of the drawing scaled by `scale` (whole pixels stay sharp), placed at
 * `offset` on a `size`-pixel canvas filled with `fill` (or transparent).
 */
function png(size, scale, offset, fill) {
  const rows = [];
  for (let y = 0; y < size; y++) {
    const row = Buffer.alloc(1 + size * 4); // first byte: filter type 0 (none)
    for (let x = 0; x < size; x++) {
      const gx = Math.floor((x - offset) / scale);
      const gy = Math.floor((y - offset) / scale);
      const c = gx >= 0 && gy >= 0 && gx < SIZE && gy < SIZE ? grid[gy][gx] : '.';
      const hex = c === '.' ? fill : colors[c];
      if (hex) row.set([...rgb(hex), 255], 1 + x * 4);
    }
    rows.push(row);
  }

  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const typed = Buffer.concat([Buffer.from(type, 'ascii'), data]);
    const crc = Buffer.alloc(4);
    crc.writeUInt32BE(crc32(typed));
    return Buffer.concat([len, typed, crc]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(size, 0);
  ihdr.writeUInt32BE(size, 4);
  ihdr[8] = 8; // bits per channel
  ihdr[9] = 6; // RGBA
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk('IHDR', ihdr),
    chunk('IDAT', deflateSync(Buffer.concat(rows))),
    chunk('IEND', Buffer.alloc(0)),
  ]);
}

writeFileSync(join(out, 'favicon.svg'), svg());
writeFileSync(join(out, 'favicon-32.png'), png(32, 2, 0, null));
writeFileSync(join(out, 'icon-192.png'), png(192, 12, 0, null));
writeFileSync(join(out, 'apple-touch-icon.png'), png(180, 10, 10, background));
console.log(`icons written to ${out}`);
