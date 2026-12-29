export const HEX_COLOR = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i;

export const normalizeHexColor = (v: string) => v.trim().toLowerCase();

export const isValidHexColor = (v: string) => HEX_COLOR.test(normalizeHexColor(v));
