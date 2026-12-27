import {EventApi} from '@fullcalendar/core';
import {getElementContent} from './CalendarPage';

const event = (profileName?: string): EventApi =>
    ({
        id: '1',
        title: 'project:traggo',
        start: new Date('2026-12-27T10:00:00Z'),
        end: new Date('2026-12-27T11:00:00Z'),
        extendedProps: {
            profileName,
            ts: {id: 1, end: '2026-12-27T11:00:00Z'},
        },
    }) as unknown as EventApi;

it('renders a profile indicator in the event content when a profile name is supplied', () => {
    const html = getElementContent(event('Work & Personal'), () => undefined);
    expect(html).toContain('traggo-profile-chip');
    expect(html).toContain('Work &amp; Personal');
});

it('does not render a profile indicator in a single-profile view', () => {
    const html = getElementContent(event(undefined), () => undefined);
    expect(html).not.toContain('traggo-profile-chip');
});
