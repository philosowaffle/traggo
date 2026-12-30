export const HEX_COLOR = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i;

export const normalizeHexColor = (v: string) => v.trim().toLowerCase();

export const isValidHexColor = (v: string) => HEX_COLOR.test(normalizeHexColor(v));

export const TAG_COLOR_PALETTE: readonly string[] = [
    // light (matches the previous default tone)
    '#e6b3b3',
    '#e6d9b3',
    '#cce6b3',
    '#b3e6bf',
    '#b3e5e6',
    '#b3bfe6',
    '#ccb3e6',
    '#e6b3d9',
    // medium
    '#d36969',
    '#d3b969',
    '#9ed369',
    '#69d383',
    '#69d3d3',
    '#6983d3',
    '#9e69d3',
    '#d369b9',
];

export const randomTagColor = (random: () => number = Math.random): string => {
    const i = Math.min(TAG_COLOR_PALETTE.length - 1, Math.max(0, Math.floor(random() * TAG_COLOR_PALETTE.length)));
    return TAG_COLOR_PALETTE[i];
};
