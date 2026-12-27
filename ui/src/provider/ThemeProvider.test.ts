import {getContrastRatio} from '@mui/material/styles';
import {Theme as SettingTheme} from '../gql/__generated__';
import {themes} from './ThemeProvider';

// MaterialDark surfaces the theme's foreground colours render on. These come from
// MUI's dark-mode elevation compositing:
// - background.default: #121212
// - Paper elevation 1: #1e1e1e
// - Dialog elevation 24: #383838
// - EditGlass overlay: rgba(110,110,110,.5) over the dashboard background -> #404040
const materialDarkSurfaces = ['#121212', '#1e1e1e', '#383838', '#404040'];

const expectMinimumContrast = (foreground: string, background: string, minimum: number) => {
    expect(getContrastRatio(foreground, background)).toBeGreaterThanOrEqual(minimum);
};

// adaptV4Theme moves the v4 `overrides` block onto `components.<slot>.styleOverrides`.
const materialDarkButtonOverrides = themes[SettingTheme.MaterialDark].components?.MuiButton?.styleOverrides as
    Record<string, {borderColor?: string}> | undefined;

it('keeps MaterialDark primary and secondary text readable on every surface', () => {
    const {palette} = themes[SettingTheme.MaterialDark];

    for (const surface of materialDarkSurfaces) {
        expectMinimumContrast(palette.primary.main, surface, 4.5);
        expectMinimumContrast(palette.secondary.main, surface, 4.5);
    }
});

it('keeps MaterialDark contained button labels readable', () => {
    const {palette} = themes[SettingTheme.MaterialDark];

    expectMinimumContrast(palette.primary.contrastText, palette.primary.main, 4.5);
    expectMinimumContrast(palette.secondary.contrastText, palette.secondary.main, 4.5);
});

it('keeps MaterialDark outlined button borders visible on every surface', () => {
    for (const slot of ['outlinedPrimary', 'outlinedSecondary'] as const) {
        const borderColor = materialDarkButtonOverrides?.[slot]?.borderColor;
        expect(borderColor).toBeDefined();
        for (const surface of materialDarkSurfaces) {
            expectMinimumContrast(borderColor as string, surface, 3);
        }
    }
});

it('does not change the colors of the other themes', () => {
    const expected: Record<Exclude<SettingTheme, SettingTheme.MaterialDark>, {primary: string; secondary: string}> = {
        [SettingTheme.GruvboxDark]: {primary: '#a89984', secondary: '#f44336'},
        [SettingTheme.GruvboxLight]: {primary: '#7c6f64', secondary: '#f44336'},
        [SettingTheme.MaterialLight]: {primary: '#455a64', secondary: '#f44336'},
    };

    for (const [name, colors] of Object.entries(expected)) {
        const {palette} = themes[name as SettingTheme];
        expect(palette.primary.main).toBe(colors.primary);
        expect(palette.secondary.main).toBe(colors.secondary);
    }
});
