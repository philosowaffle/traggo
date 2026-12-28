import * as React from 'react';
import {
    createTheme,
    ThemeProvider as MuiThemeProvider,
    StyledEngineProvider,
    Theme,
    ThemeOptions,
} from '@mui/material/styles';
import CssBaseline from '@mui/material/CssBaseline';
import {useSettings} from '../gql/settings';
import {Theme as SettingTheme} from '../gql/__generated__';

declare module '@mui/styles/defaultTheme' {
    interface DefaultTheme extends Theme {}
}

export interface ThemeTokens {
    mode: 'light' | 'dark';
    background: {default: string; paper?: string};
    textPrimary: string;
    primary: {main: string; dark?: string; contrastText?: string};
    secondary: {main: string; dark?: string; contrastText?: string};
    error?: {main: string; dark?: string; contrastText?: string};
    link: string;
    border?: string;
    focusRing?: string;
    disabledText?: string;
    disabledBackground?: string;
    toolbar?: {background: string; color?: string};
    flatSurfaces?: boolean;
    iconButtonInherit?: boolean;
    listItemIconInherit?: boolean;
    outlinedBorders?: Array<'primary' | 'secondary' | 'error'>;
}

export const themeTokens: Record<SettingTheme, ThemeTokens> = {
    [SettingTheme.GruvboxDark]: {
        mode: 'dark',
        background: {default: '#282828', paper: '#32302f'},
        textPrimary: '#fbf1d4',
        primary: {main: '#a89984'},
        secondary: {main: '#f44336'},
        link: '#458588',
        toolbar: {background: '#a89984'},
        iconButtonInherit: true,
        listItemIconInherit: true,
    },
    [SettingTheme.GruvboxLight]: {
        mode: 'light',
        background: {default: '#fbf1c7', paper: '#f9f5d7'},
        textPrimary: '#282828',
        primary: {main: '#7c6f64'},
        secondary: {main: '#f44336'},
        link: '#458588',
        toolbar: {background: '#7c6f64'},
        iconButtonInherit: true,
        listItemIconInherit: true,
    },
    [SettingTheme.MaterialLight]: {
        mode: 'light',
        background: {default: '#eeeeee'},
        textPrimary: 'rgba(0, 0, 0, 0.87)',
        primary: {main: '#455a64'},
        secondary: {main: '#f44336'},
        link: '#2980b9',
        iconButtonInherit: true,
    },
    [SettingTheme.MaterialDark]: {
        mode: 'dark',
        background: {default: '#121212'},
        textPrimary: '#fff',
        primary: {main: '#b0bec5'},
        secondary: {main: '#ef9a9a'},
        link: '#3498db',
        outlinedBorders: ['primary', 'secondary'],
    },
};

export const themeSurfaces: Record<SettingTheme, string[]> = {
    [SettingTheme.GruvboxDark]: ['#282828', '#32302f'],
    [SettingTheme.GruvboxLight]: ['#fbf1c7', '#f9f5d7'],
    [SettingTheme.MaterialLight]: ['#eeeeee', '#ffffff'],
    [SettingTheme.MaterialDark]: ['#121212', '#1e1e1e', '#383838', '#404040'],
};

const buildTheme = (tokens: ThemeTokens): Theme => {
    const components: NonNullable<ThemeOptions['components']> = {};

    components.MuiLink = {
        styleOverrides: {
            root: {
                color: tokens.link,
                ...(tokens.focusRing
                    ? {'&:focus-visible': {outline: `2px solid ${tokens.focusRing}`, outlineOffset: 2}}
                    : {}),
            },
        },
    };

    if (tokens.iconButtonInherit) {
        components.MuiIconButton = {styleOverrides: {root: {color: 'inherit'}}};
    }
    if (tokens.listItemIconInherit) {
        components.MuiListItemIcon = {styleOverrides: {root: {color: 'inherit'}}};
    }
    if (tokens.toolbar) {
        components.MuiToolbar = {
            styleOverrides: {
                root: {
                    background: tokens.toolbar.background,
                    ...(tokens.toolbar.color ? {color: tokens.toolbar.color} : {}),
                    ...(tokens.focusRing ? {'& .Mui-focusVisible': {outlineColor: 'currentColor'}} : {}),
                },
            },
        };
    }
    if (tokens.outlinedBorders && tokens.outlinedBorders.length > 0) {
        const styleOverrides: Record<string, {borderColor: string}> = {};
        for (const color of tokens.outlinedBorders) {
            const paletteColor = color === 'primary' ? tokens.primary : color === 'secondary' ? tokens.secondary : tokens.error;
            if (paletteColor) {
                const slot = `outlined${color.charAt(0).toUpperCase()}${color.slice(1)}`;
                styleOverrides[slot] = {borderColor: paletteColor.main};
            }
        }
        components.MuiButton = {styleOverrides};
    }
    if (tokens.focusRing) {
        components.MuiButtonBase = {
            styleOverrides: {
                root: {'&.Mui-focusVisible': {outline: `2px solid ${tokens.focusRing}`, outlineOffset: 2}},
            },
        };
        components.MuiChip = {
            styleOverrides: {
                root: {
                    ...(tokens.border ? {outlined: {borderColor: tokens.border}} : {}),
                    '&.Mui-focusVisible': {outline: `2px solid ${tokens.focusRing}`, outlineOffset: 2},
                },
            },
        };
    }
    if (tokens.border) {
        components.MuiOutlinedInput = {styleOverrides: {notchedOutline: {borderColor: tokens.border}}};
        components.MuiInput = {styleOverrides: {underline: {'&:before': {borderBottomColor: tokens.border}}}};
        components.MuiSwitch = {
            styleOverrides: {
                track: {opacity: 1, backgroundColor: tokens.border},
                switchBase: {
                    '&.Mui-checked + .MuiSwitch-track': {opacity: 1, backgroundColor: tokens.primary.main},
                    '&.Mui-checked .MuiSwitch-thumb': {color: tokens.primary.contrastText},
                },
            },
        };
    }
    if (tokens.flatSurfaces) {
        components.MuiPaper = {styleOverrides: {root: {backgroundImage: 'none'}}};
    }

    const action: Record<string, string> = {};
    if (tokens.disabledText) {
        action.disabled = tokens.disabledText;
    }
    if (tokens.disabledBackground) {
        action.disabledBackground = tokens.disabledBackground;
    }

    return createTheme({
        palette: {
            mode: tokens.mode,
            background: tokens.background,
            text: {primary: tokens.textPrimary},
            primary: tokens.primary,
            secondary: tokens.secondary,
            ...(tokens.error ? {error: tokens.error} : {}),
            ...(Object.keys(action).length > 0 ? {action} : {}),
        },
        components,
    });
};

export const themes: Record<SettingTheme, Theme> = {
    [SettingTheme.GruvboxDark]: buildTheme(themeTokens[SettingTheme.GruvboxDark]),
    [SettingTheme.GruvboxLight]: buildTheme(themeTokens[SettingTheme.GruvboxLight]),
    [SettingTheme.MaterialLight]: buildTheme(themeTokens[SettingTheme.MaterialLight]),
    [SettingTheme.MaterialDark]: buildTheme(themeTokens[SettingTheme.MaterialDark]),
};

export const ThemeProvider: React.FC<React.PropsWithChildren> = ({children}) => {
    const {theme} = useSettings();
    return (
        <StyledEngineProvider injectFirst>
            <MuiThemeProvider theme={themes[theme] || themes[SettingTheme.GruvboxDark]}>
                <CssBaseline />
                {children}
            </MuiThemeProvider>
        </StyledEngineProvider>
    );
};
