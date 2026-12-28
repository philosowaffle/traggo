import {getContrastRatio, Theme} from '@mui/material/styles';
import {Theme as SettingTheme} from '../gql/__generated__';
import {themes, themeSurfaces, themeTokens} from './ThemeProvider';

const allThemes = Object.values(SettingTheme);

const expectMinimumContrast = (foreground: string, background: string, minimum: number) => {
    expect(getContrastRatio(foreground, background)).toBeGreaterThanOrEqual(minimum);
};

type StyleOverrides = Record<string, Record<string, unknown>>;

const overridesFor = (theme: Theme, slot: string): StyleOverrides => {
    const components = theme.components as Record<string, {styleOverrides?: StyleOverrides}> | undefined;
    return components?.[slot]?.styleOverrides ?? {};
};

const collectStrings = (value: unknown, path: string): Array<{path: string; value: string}> => {
    if (typeof value === 'string') {
        return [{path, value}];
    }
    if (value && typeof value === 'object') {
        return Object.entries(value as Record<string, unknown>).flatMap(([key, child]) =>
            collectStrings(child, `${path}.${key}`)
        );
    }
    return [];
};

describe.each(allThemes)('theme %s', (themeName) => {
    const theme = themes[themeName];
    const tokens = themeTokens[themeName];
    const {palette} = theme;

    it('uses opaque hex tokens', () => {
        const colors = collectStrings(tokens, 'tokens').filter((entry) => !entry.path.endsWith('.mode'));
        expect(colors.length).toBeGreaterThan(0);
        for (const {path, value} of colors) {
            expect(value, path).toMatch(/^#[0-9a-f]{6}$/i);
        }
    });

    it('keeps primary, secondary, error and link text readable on every surface', () => {
        for (const surface of themeSurfaces[themeName]) {
            expectMinimumContrast(palette.primary.main, surface, 4.5);
            expectMinimumContrast(palette.secondary.main, surface, 4.5);
            expectMinimumContrast(palette.error.main, surface, 4.5);
            expectMinimumContrast(tokens.link, surface, 4.5);
        }
    });

    it('keeps control boundaries and focus indicators visible on every surface', () => {
        for (const surface of themeSurfaces[themeName]) {
            expectMinimumContrast(tokens.border, surface, 3);
            expectMinimumContrast(tokens.focusRing, surface, 3);
        }
    });

    it('keeps contained button labels readable in rest and hover states', () => {
        for (const color of ['primary', 'secondary', 'error'] as const) {
            const {main, dark, contrastText} = palette[color];
            expectMinimumContrast(contrastText, main, 4.5);
            expectMinimumContrast(contrastText, dark, 4.5);
            for (const surface of themeSurfaces[themeName]) {
                expectMinimumContrast(dark, surface, 3);
            }
        }
    });

    it('sets outlined button borders to the palette main colours', () => {
        const buttonOverrides = overridesFor(theme, 'MuiButton');
        for (const [slot, color] of [
            ['outlinedPrimary', 'primary'],
            ['outlinedSecondary', 'secondary'],
            ['outlinedError', 'error'],
        ] as const) {
            expect(buttonOverrides[slot]?.borderColor).toBe(palette[color].main);
        }
    });

    it('applies the border token to inputs, chips and switches', () => {
        expect(overridesFor(theme, 'MuiOutlinedInput').notchedOutline?.borderColor).toBe(tokens.border);
        expect(overridesFor(theme, 'MuiChip').outlined?.borderColor).toBe(tokens.border);
        expect(overridesFor(theme, 'MuiSwitch').track?.backgroundColor).toBe(tokens.border);

        const switchBase = overridesFor(theme, 'MuiSwitch').switchBase ?? {};
        expect((switchBase['&.Mui-checked + .MuiSwitch-track'] as {backgroundColor?: string} | undefined)?.backgroundColor).toBe(
            palette.primary.main
        );
        expect((switchBase['&.Mui-checked .MuiSwitch-thumb'] as {color?: string} | undefined)?.color).toBe(
            palette.primary.contrastText
        );
    });

    it('defines a keyboard focus ring for ButtonBase controls, chips and links', () => {
        const buttonBaseFocus = overridesFor(theme, 'MuiButtonBase').root?.['&.Mui-focusVisible'] as
            {outline?: string} | undefined;
        expect(buttonBaseFocus?.outline).toBe(`2px solid ${tokens.focusRing}`);

        const chipFocus = overridesFor(theme, 'MuiChip').root?.['&.Mui-focusVisible'] as {outline?: string} | undefined;
        expect(chipFocus?.outline).toBe(`2px solid ${tokens.focusRing}`);

        const linkFocus = overridesFor(theme, 'MuiLink').root?.['&:focus-visible'] as {outline?: string} | undefined;
        expect(linkFocus?.outline).toBe(`2px solid ${tokens.focusRing}`);
    });

    it('makes disabled buttons visibly different from enabled ones', () => {
        expectMinimumContrast(palette.action.disabledBackground, palette.primary.main, 3);
        const labelOnFill = getContrastRatio(palette.action.disabled, palette.action.disabledBackground);
        expect(labelOnFill).toBeGreaterThanOrEqual(1.8);
        expect(labelOnFill).toBeLessThanOrEqual(3);
    });
});

it('keeps GruvboxDark flat and its toolbar text readable', () => {
    const theme = themes[SettingTheme.GruvboxDark];
    expect(overridesFor(theme, 'MuiPaper').root?.backgroundImage).toBe('none');

    const toolbar = overridesFor(theme, 'MuiToolbar').root ?? {};
    expect(toolbar.background).toBe('#a89984');
    expectMinimumContrast(toolbar.color as string, toolbar.background as string, 4.5);
});

it('keeps each theme recognizable', () => {
    expect(themes[SettingTheme.GruvboxDark].palette.primary.main).toBe('#a89984');
    expect(themes[SettingTheme.MaterialLight].palette.primary.main).toBe('#455a64');
    expect(themes[SettingTheme.MaterialDark].palette.primary.main).toBe('#b0bec5');
    expect(themes[SettingTheme.MaterialDark].palette.secondary.main).toBe('#ef9a9a');
});
