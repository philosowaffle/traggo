import {alpha, getContrastRatio} from '@mui/material/styles';
import {CalendarEntryColor} from '../../gql/__generated__';
import {Tag} from '../../gql/types';
import {TAG_COLOR_PALETTE} from '../../tag/color';
import {contrastTextColor, eventColors} from './eventColor';

const getContrastText = () => '#123456';

const tag = (key: string, color: string, extra: Partial<Tag> = {}): Tag => ({
    __typename: 'TagDefinition',
    key,
    color,
    description: '',
    usages: 0,
    profileId: 1,
    global: false,
    globalColor: null,
    hidden: false,
    overrides: [],
    ...extra,
});

const span = (tags: {key: string; value: string}[] | null, profileId = 1) => ({tags, profileId});

describe('eventColors generated mode', () => {
    const tags = [tag('project', '#ff0000'), tag('pet', '#00ff00')];
    const ts = span([
        {key: 'project', value: 'b'},
        {key: 'pet', value: 'a'},
    ]);

    it('returns the legacy colors for a fixed span in light mode', () => {
        expect(eventColors(ts, tags, CalendarEntryColor.Generated, 'light', getContrastText)).toEqual({
            backgroundColor: '#cc66b2',
            borderColor: '#99337f',
            textColor: '#123456',
        });
    });

    it('returns the legacy colors for a fixed span in dark mode', () => {
        expect(eventColors(ts, tags, CalendarEntryColor.Generated, 'dark', getContrastText)).toEqual({
            backgroundColor: '#783a69',
            borderColor: '#ac5396',
            textColor: '#123456',
        });
    });

    it('does not set the tag color class', () => {
        expect(eventColors(ts, tags, CalendarEntryColor.Generated, 'light', getContrastText).className).toBeUndefined();
    });
});

describe('eventColors tag mode', () => {
    const tags = [
        tag('project', '#ff0000'),
        tag('pet', '#00ff00'),
        tag('shared', '#111111', {
            profileId: null,
            global: true,
            globalColor: '#111111',
            overrides: [{__typename: 'TagProfileOverride', profileId: 2, color: '#222222', hidden: false}],
        }),
    ];

    it('uses the first tag color and marks the event as tag colored', () => {
        const result = eventColors(
            span([{key: 'project', value: 'traggo'}]),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        expect(result).toEqual({
            backgroundColor: '#ff0000',
            borderColor: alpha('#000', 0.35),
            textColor: '#000',
            className: '__tag-color',
        });
    });

    it('depends on the order of the tags', () => {
        const first = eventColors(
            span([
                {key: 'project', value: 'b'},
                {key: 'pet', value: 'a'},
            ]),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        const second = eventColors(
            span([
                {key: 'pet', value: 'a'},
                {key: 'project', value: 'b'},
            ]),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        expect(first.backgroundColor).toBe('#ff0000');
        expect(second.backgroundColor).toBe('#00ff00');
        expect(first.backgroundColor).not.toBe(second.backgroundColor);
    });

    it('uses the tag color for several values of the same key', () => {
        const result = eventColors(
            span([
                {key: 'pet', value: 'a'},
                {key: 'pet', value: 'b'},
            ]),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        expect(result.backgroundColor).toBe('#00ff00');
    });

    it('applies a profile override and falls back to the global color for other profiles', () => {
        const override = eventColors(
            span([{key: 'shared', value: 'v'}], 2),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        const global = eventColors(
            span([{key: 'shared', value: 'v'}], 1),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        expect(override.backgroundColor).toBe('#222222');
        expect(global.backgroundColor).toBe('#111111');
    });

    it.each([
        {name: 'untagged span', ts: span([])},
        {name: 'null tags', ts: span(null)},
        {name: 'missing definition', ts: span([{key: 'unknown', value: 'v'}])},
        {name: 'named legacy color', ts: span([{key: 'legacy', value: 'v'}])},
        {name: 'empty invalid color', ts: span([{key: 'empty', value: 'v'}])},
    ])('falls back to legacy colors for $name', ({ts}) => {
        const fallbackTags = [...tags, tag('legacy', 'red'), tag('empty', '')];
        const withSettingOff = eventColors(ts, fallbackTags, CalendarEntryColor.Generated, 'light', getContrastText);
        const inTagMode = eventColors(ts, fallbackTags, CalendarEntryColor.Tag, 'light', getContrastText);
        expect(inTagMode).toEqual(withSettingOff);
        expect(inTagMode.className).toBeUndefined();
    });

    it('normalizes the tag color to lowercase', () => {
        const result = eventColors(
            span([{key: 'upper', value: 'v'}]),
            [tag('upper', ' #FF0000 ')],
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        expect(result.backgroundColor).toBe('#ff0000');
    });

    it('keeps the fill and text independent of theme mode', () => {
        const light = eventColors(
            span([{key: 'project', value: 'traggo'}]),
            tags,
            CalendarEntryColor.Tag,
            'light',
            getContrastText
        );
        const dark = eventColors(
            span([{key: 'project', value: 'traggo'}]),
            tags,
            CalendarEntryColor.Tag,
            'dark',
            getContrastText
        );
        expect(dark).toEqual(light);
    });
});

describe('contrastTextColor', () => {
    const colors = [...TAG_COLOR_PALETTE, '#ffffff', '#000000', '#ff0000', '#00ff00', '#0000ff', '#808080', '#777777'];

    it.each(colors)('picks black or white with at least 4.5:1 contrast for %s', (hex) => {
        const text = contrastTextColor(hex);
        expect(text === '#000' || text === '#fff').toBe(true);
        expect(getContrastRatio(hex, text)).toBeGreaterThanOrEqual(4.5);
    });

    it('picks white for dark fills and black for light fills', () => {
        expect(contrastTextColor('#000000')).toBe('#fff');
        expect(contrastTextColor('#ffffff')).toBe('#000');
    });
});
