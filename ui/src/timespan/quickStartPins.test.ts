import {hidePinned, visiblePins} from './quickStartPins';
import {QuickAddSet} from './quickadd';

const known = new Set(['project', 'client']);

describe('quickStartPins', () => {
    it('hides pins with an unknown key', () => {
        const pins = visiblePins(
            [
                {id: 1, global: false, tags: [{key: 'project', value: 'a'}]},
                {id: 2, global: true, tags: [{key: 'gone', value: 'x'}]},
            ],
            known
        );
        expect(pins.map((pin) => pin.id)).toEqual([1]);
        expect(pins[0].label).toBe('project:a');
    });

    it('keeps pins in id order and drops later duplicate sets', () => {
        const pins = visiblePins(
            [
                {id: 3, global: true, tags: [{key: 'client', value: 'acme'}]},
                {id: 1, global: false, tags: [{key: 'project', value: 'a'}]},
                {id: 2, global: true, tags: [{key: 'project', value: 'a'}]},
            ],
            known
        );
        expect(pins.map((pin) => pin.id)).toEqual([1, 3]);
    });

    it('hides automatic suggestions matching a visible pin', () => {
        const pins = visiblePins([{id: 1, global: false, tags: [{key: 'project', value: 'a'}]}], known);
        const auto: QuickAddSet[] = [
            {key: 'project\u0000a', label: 'project:a', tags: [{key: 'project', value: 'a'}], count: 3},
            {key: 'client\u0000acme', label: 'client:acme', tags: [{key: 'client', value: 'acme'}], count: 1},
        ];
        expect(hidePinned(auto, pins).map((set) => set.label)).toEqual(['client:acme']);
    });

    it('does not hide a suggestion when the matching pin is hidden for missing keys', () => {
        const pins = visiblePins([{id: 1, global: true, tags: [{key: 'gone', value: 'x'}]}], known);
        const auto: QuickAddSet[] = [{key: 'project\u0000a', label: 'project:a', tags: [{key: 'project', value: 'a'}], count: 1}];
        expect(hidePinned(auto, pins).map((set) => set.label)).toEqual(['project:a']);
    });
});
