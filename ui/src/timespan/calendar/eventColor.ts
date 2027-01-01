import {alpha, getContrastRatio} from '@mui/material/styles';
import {CalendarEntryColor} from '../../gql/__generated__';
import {Tag} from '../../gql/types';
import {findDefinition} from '../../tag/tagSelectorEntry';
import {isValidHexColor, normalizeHexColor} from '../../tag/color';
import {calculateColor, ColorMode} from '../colorutils';

export interface EventColors {
    backgroundColor: string;
    borderColor: string;
    textColor: string;
    className?: string;
}

export const contrastTextColor = (hex: string): '#000' | '#fff' =>
    getContrastRatio(hex, '#000') >= getContrastRatio(hex, '#fff') ? '#000' : '#fff';

const legacyEventColors = (
    ts: {tags?: {key: string; value: string}[] | null},
    paletteMode: 'light' | 'dark',
    getContrastText: (color: string) => string
): EventColors => {
    const colorKey = (ts.tags ?? [])
        .map((t) => t.key + ':' + t.value)
        .sort((a, b) => a.localeCompare(b))
        .join(' ');
    const backgroundColor = calculateColor(colorKey, ColorMode.Bold, paletteMode);
    const borderColor = calculateColor(colorKey, ColorMode.None, paletteMode);
    return {backgroundColor, borderColor, textColor: getContrastText(backgroundColor)};
};

export const eventColors = (
    ts: {tags?: {key: string; value: string}[] | null; profileId: number},
    tags: Tag[],
    mode: CalendarEntryColor,
    paletteMode: 'light' | 'dark',
    getContrastText: (color: string) => string
): EventColors => {
    if (mode === CalendarEntryColor.Tag && ts.tags?.length) {
        const definition = findDefinition(tags, ts.tags[0].key, ts.profileId);
        if (definition && isValidHexColor(definition.color)) {
            const backgroundColor = normalizeHexColor(definition.color);
            const textColor = contrastTextColor(backgroundColor);
            return {
                backgroundColor,
                borderColor: alpha(textColor, 0.35),
                textColor,
                className: '__tag-color',
            };
        }
    }
    return legacyEventColors(ts, paletteMode, getContrastText);
};
