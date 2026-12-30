import {isValidHexColor, normalizeHexColor, randomTagColor, TAG_COLOR_PALETTE} from './color';

describe('TAG_COLOR_PALETTE', () => {
    it('contains only valid, normalized, unique hex colors', () => {
        for (const color of TAG_COLOR_PALETTE) {
            expect(isValidHexColor(color)).toBe(true);
            expect(normalizeHexColor(color)).toBe(color);
        }
        expect(new Set(TAG_COLOR_PALETTE).size).toBe(TAG_COLOR_PALETTE.length);
    });
});

describe('randomTagColor', () => {
    it('maps the random value to the corresponding palette entry', () => {
        expect(randomTagColor(() => 0)).toBe(TAG_COLOR_PALETTE[0]);
        expect(randomTagColor(() => 0.5)).toBe(TAG_COLOR_PALETTE[8]);
        expect(randomTagColor(() => 0.9999)).toBe(TAG_COLOR_PALETTE[TAG_COLOR_PALETTE.length - 1]);
    });

    it('clamps out-of-range random values', () => {
        expect(randomTagColor(() => 1)).toBe(TAG_COLOR_PALETTE[TAG_COLOR_PALETTE.length - 1]);
        expect(randomTagColor(() => -1)).toBe(TAG_COLOR_PALETTE[0]);
    });

    it('returns a palette entry with the default random source', () => {
        expect(TAG_COLOR_PALETTE).toContain(randomTagColor());
    });
});
