import moment from 'moment';

export const DEFAULT_TITLE = 'Traggo';

export const formatElapsedClock = (seconds: number): string => {
    const total = Math.max(0, Math.floor(seconds));
    const hours = Math.floor(total / 3600);
    const minutes = Math.floor((total % 3600) / 60);
    const secs = total % 60;
    return [hours, minutes, secs].map((part) => String(part).padStart(2, '0')).join(':');
};

export const elapsedSeconds = (start: string, now: moment.Moment): number => {
    const elapsed = now.diff(moment.parseZone(start), 'seconds');
    return Math.max(0, elapsed);
};

export const selectPrimaryTimer = <T extends {id: number; start: string; end?: string | null}>(
    timers: T[] | null | undefined
): {primary: T | null; others: number} => {
    const running = (timers || []).filter((timer) => timer.end == null);
    if (running.length === 0) {
        return {primary: null, others: 0};
    }
    const sorted = [...running].sort((a, b) => {
        const byStart = moment.parseZone(b.start).valueOf() - moment.parseZone(a.start).valueOf();
        if (byStart !== 0) {
            return byStart;
        }
        return b.id - a.id;
    });
    return {primary: sorted[0], others: sorted.length - 1};
};

export const tagLabels = (tags: Array<{key: string; value: string}> | null | undefined): string[] => {
    return (tags || []).map((tag) => `${tag.key}:${tag.value}`);
};

export const buildTabTitle = (elapsed: string | null, labels: string[], others: number): string => {
    if (elapsed === null) {
        return DEFAULT_TITLE;
    }
    const parts: Array<string | null> = [
        elapsed,
        ...labels.filter((label) => label !== ''),
        others > 0 ? `+${others}` : null,
        DEFAULT_TITLE,
    ];
    return parts.filter((part): part is string => part !== null).join(' · ');
};
