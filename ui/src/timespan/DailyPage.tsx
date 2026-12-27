import * as React from 'react';
import {Tracker} from './Tracker';
import {ActiveTrackers} from './ActiveTrackers';
import {DoneTrackers} from './DoneTrackers';
import {TagSelectorEntry} from '../tag/tagSelectorEntry';
import {RefreshTimeSpans} from './RefreshTimespans';
import {TotalsSummary} from './TotalsSummary';
import {QuickAdd} from './QuickAdd';
import {useProfile} from '../provider/profile';
import {Paper, Typography} from '@mui/material';

export const DailyPage = () => {
    const {active} = useProfile();
    const [selectedEntries, setSelectedEntries] = React.useState<TagSelectorEntry[]>([]);
    return (
        <div style={{margin: '1px auto', maxWidth: 1000}}>
            {active === 'all' ? (
                <Paper style={{padding: '10px', marginTop: 10}}>
                    <Typography align="center" variant="body1" color="text.secondary">
                        Choose a profile to add time
                    </Typography>
                </Paper>
            ) : (
                <>
                    <Tracker selectedEntries={selectedEntries} onSelectedEntriesChanged={setSelectedEntries} />
                    <QuickAdd />
                </>
            )}
            <TotalsSummary />
            <ActiveTrackers />
            <DoneTrackers
                addTagsToTracker={
                    selectedEntries.length === 0 ? (entries) => setSelectedEntries(selectedEntries.concat(entries)) : undefined
                }
            />
            <RefreshTimeSpans />
        </div>
    );
};
