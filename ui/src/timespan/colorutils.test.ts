import {calculateColor, ColorMode} from './colorutils';

describe('calculateColor', () => {
    it('keeps the pre-color-hash-2 colours for bold dark mode', () => {
        expect(calculateColor('work', ColorMode.Bold, 'dark')).toBe('#783d3a');
        expect(calculateColor('dev', ColorMode.Bold, 'dark')).toBe('#3a5078');
    });
});
