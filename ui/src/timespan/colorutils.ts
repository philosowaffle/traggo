import colorHash from 'color-hash';

// Keep the pre-v2 `bkdr` hash so generated calendar colours stay the same.
const dark = new colorHash({saturation: 0.35, lightness: 0.35, hash: 'bkdr'});
const darkNone = new colorHash({saturation: 0.35, lightness: 0.5, hash: 'bkdr'});

const light = new colorHash({saturation: 0.5, lightness: 0.6, hash: 'bkdr'});
const lightNone = new colorHash({saturation: 0.5, lightness: 0.4, hash: 'bkdr'});

export enum ColorMode {
    Bold,
    None,
}

const mapping: Record<ColorMode, Record<'dark' | 'light', (s: string) => string>> = {
    [ColorMode.Bold]: {
        dark: (s) => dark.hex(s),
        light: (s) => light.hex(s),
    },
    [ColorMode.None]: {
        dark: (s) => darkNone.hex(s),
        light: (s) => lightNone.hex(s),
    },
};

export const calculateColor = (s: string, mode: ColorMode, theme: 'light' | 'dark') => {
    return mapping[mode][theme](s);
};
