import prettyMs from 'pretty-ms';
import {DurationFormat} from '../../gql/__generated__';

export const formatDuration = (seconds: number, format: DurationFormat): string => {
    if (format === DurationFormat.Hours) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        if (hours > 0) {
            return `${hours}h ${minutes}m`;
        }
        if (minutes > 0) {
            return `${minutes}m`;
        }
        return `${Math.floor(seconds)}s`;
    }
    return prettyMs(seconds * 1000);
};
