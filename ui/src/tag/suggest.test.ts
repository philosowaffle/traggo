import {isTagAvailable} from './suggest';

describe('isTagAvailable', () => {
    it('includes global tags in a single profile and in All profiles', () => {
        const global = {profileId: null, global: true, hidden: false};
        expect(isTagAvailable(global, 1)).toBe(true);
        expect(isTagAvailable(global, undefined)).toBe(true);
    });

    it('only includes the matching profile tag', () => {
        const profileTag = {profileId: 2, global: false, hidden: false};
        expect(isTagAvailable(profileTag, 2)).toBe(true);
        expect(isTagAvailable(profileTag, 1)).toBe(false);
    });

    it('excludes hidden tags', () => {
        const hiddenGlobal = {profileId: null, global: true, hidden: true};
        expect(isTagAvailable(hiddenGlobal, 1)).toBe(false);
        expect(isTagAvailable(hiddenGlobal, undefined)).toBe(false);
    });
});
