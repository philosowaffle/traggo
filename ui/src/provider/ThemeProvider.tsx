import * as React from 'react';
import {createTheme, ThemeProvider as MuiThemeProvider, StyledEngineProvider, Theme, ThemeOptions} from '@mui/material/styles';
import CssBaseline from '@mui/material/CssBaseline';
import {useSettings} from '../gql/settings';
import {Theme as SettingTheme} from '../gql/__generated__';

declare module '@mui/styles/defaultTheme' {
    interface DefaultTheme extends Theme {}
}

export interface ThemeTokens {
    mode: 'light' | 'dark';
    background: {default: string; paper?: string};
    textPrimary?: string;
    primary: {main: string; dark?: string; contrastText: string};
    secondary: {main: string; dark?: string; contrastText: string};
    error: {main: string; dark?: string; contrastText: string};
    link: string;
    border: string;
    focusRing: string;
    disabledText: string;
    disabledBackground: string;
    toolbar?: {background: string; color: string};
    flatSurfaces?: boolean;
    iconButtonInherit?: boolean;
    listItemIconInherit?: boolean;
}

export const themeTokens: Record<SettingTheme, ThemeTokens> = {
    [SettingTheme.GruvboxDark]: {
        mode: 'dark',
        background: {default: '#282828', paper: '#32302f'},
        textPrimary: '#fbf1d4',
        primary: {main: '#a89984', dark: '#bdae93', contrastText: '#282828'},
        secondary: {main: '#ff6f5e', dark: '#ff8f80', contrastText: '#282828'},
        error: {main: '#ff6f5e', dark: '#ff8f80', contrastText: '#282828'},
        link: '#83a598',
        border: '#928374',
        focusRing: '#a89984',
        disabledText: '#928374',
        disabledBackground: '#504945',
        toolbar: {background: '#a89984', color: '#282828'},
        flatSurfaces: true,
        iconButtonInherit: true,
        listItemIconInherit: true,
    },
    [SettingTheme.GruvboxLight]: {
        mode: 'light',
        background: {default: '#fbf1c7', paper: '#f9f5d7'},
        textPrimary: '#282828',
        primary: {main: '#665c54', contrastText: '#ffffff'},
        secondary: {main: '#cc241d', contrastText: '#ffffff'},
        error: {main: '#cc241d', contrastText: '#ffffff'},
        link: '#076678',
        border: '#928374',
        focusRing: '#665c54',
        disabledText: '#928374',
        disabledBackground: '#ebdbb2',
        toolbar: {background: '#7c6f64', color: '#ffffff'},
        iconButtonInherit: true,
        listItemIconInherit: true,
    },
    [SettingTheme.MaterialLight]: {
        mode: 'light',
        background: {default: '#eeeeee'},
        primary: {main: '#455a64', contrastText: '#ffffff'},
        secondary: {main: '#c62828', contrastText: '#ffffff'},
        error: {main: '#c62828', contrastText: '#ffffff'},
        link: '#1f6391',
        border: '#757575',
        focusRing: '#455a64',
        disabledText: '#9e9e9e',
        disabledBackground: '#e0e0e0',
        iconButtonInherit: true,
    },
    [SettingTheme.MaterialDark]: {
        mode: 'dark',
        background: {default: '#121212'},
        primary: {main: '#b0bec5', dark: '#cfd8dc', contrastText: '#121212'},
        secondary: {main: '#ef9a9a', dark: '#f4b6b6', contrastText: '#121212'},
        error: {main: '#ff8a80', dark: '#ffaba4', contrastText: '#121212'},
        link: '#90caf9',
        border: '#9e9e9e',
        focusRing: '#b0bec5',
        disabledText: '#757575',
        disabledBackground: '#4a4a4a',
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

    components.MuiButton = {
        styleOverrides: {
            outlinedPrimary: {borderColor: tokens.primary.main},
            outlinedSecondary: {borderColor: tokens.secondary.main},
            outlinedError: {borderColor: tokens.error.main},
        },
    };
    components.MuiButtonBase = {
        styleOverrides: {
            root: {'&.Mui-focusVisible': {outline: `2px solid ${tokens.focusRing}`, outlineOffset: 2}},
        },
    };
    components.MuiChip = {
        styleOverrides: {
            root: {'&.Mui-focusVisible': {outline: `2px solid ${tokens.focusRing}`, outlineOffset: 2}},
            outlined: {borderColor: tokens.border},
        },
    };
    components.MuiOutlinedInput = {
        styleOverrides: {notchedOutline: {borderColor: tokens.border}},
    };
    components.MuiInput = {
        styleOverrides: {underline: {'&:before': {borderBottomColor: tokens.border}}},
    };
    components.MuiSwitch = {
        styleOverrides: {
            track: {opacity: 1, backgroundColor: tokens.border},
            switchBase: {
                '&.Mui-checked + .MuiSwitch-track': {opacity: 1, backgroundColor: tokens.primary.main},
                '&.Mui-checked .MuiSwitch-thumb': {color: tokens.primary.contrastText},
            },
        },
    };
    components.MuiLink = {
        styleOverrides: {
            root: {
                color: tokens.link,
                '&:focus-visible': {outline: `2px solid ${tokens.focusRing}`, outlineOffset: 2},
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
                    color: tokens.toolbar.color,
                    '& .Mui-focusVisible': {outlineColor: 'currentColor'},
                },
            },
        };
    }
    if (tokens.flatSurfaces) {
        components.MuiPaper = {styleOverrides: {root: {backgroundImage: 'none'}}};
    }

    return createTheme({
        palette: {
            mode: tokens.mode,
            background: tokens.background,
            ...(tokens.textPrimary ? {text: {primary: tokens.textPrimary}} : {}),
            primary: tokens.primary,
            secondary: tokens.secondary,
            error: tokens.error,
            action: {
                disabled: tokens.disabledText,
                disabledBackground: tokens.disabledBackground,
            },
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
