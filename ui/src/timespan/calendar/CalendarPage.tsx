import * as React from 'react';
import {Paper, Typography, useTheme} from '@mui/material';
import moment from 'moment';
import {useApolloClient, useMutation, useQuery} from '@apollo/client';
import {TimeSpanItem} from '../../gql/types';
import * as gqlTimeSpan from '../../gql/timeSpan';
import {
    TrackersQuery,
    TagsQuery,
    UpdateTimeSpanMutation,
    UpdateTimeSpanMutationVariables,
    AddTimeSpanMutation,
    AddTimeSpanMutationVariables,
    StopTimerMutation,
    StopTimerMutationVariables,
    StartTimerMutation,
    StartTimerMutationVariables,
    TimeSpansInRangeQuery,
    TimeSpansInRangeQueryVariables,
} from '../../gql/__generated__';
import * as gqlTag from '../../gql/tags';
import FullCalendar from '@fullcalendar/react';
import dayGridPlugin from '@fullcalendar/daygrid';
import timeGridPlugin from '@fullcalendar/timegrid';
import momentPlugin from '@fullcalendar/moment';
import interactionPlugin from '@fullcalendar/interaction';
import {CalendarOptions, EventApi, EventInput} from '@fullcalendar/core';
import Popper from '@mui/material/Popper';
import ClickAwayListener from '@mui/material/ClickAwayListener';
import {TimeSpan} from '../TimeSpan';
import {toTagSelectorEntry} from '../../tag/tagSelectorEntry';
import {FullCalendarStyling} from './FullCalendarStyling';
import {useInterval} from '../../utils/hooks';
import {
    addTimeSpanInRangeToCache,
    addTimeSpanToCache,
    removeFromTimeSpanInRangeCache,
    removeFromTrackersCache,
} from '../../gql/utils';
import {timeRunningCalendar} from '../timeutils';
import {stripTypename} from '../../utils/strip';
import {useProfile} from '../../provider/profile';
import {zIndexLayers} from '../../common/zIndex';
import {useSettings} from '../../gql/settings';
import {eventColors} from './eventColor';

const toMoment = (date: Date): moment.Moment => {
    return moment(date).tz('utc');
};

declare global {
    interface Window {
        // eslint-disable-next-line @typescript-eslint/no-explicit-any
        __TRAGGO_CALENDAR: any;
    }
}

const StartTimerId = '-1';

export const CalendarPage: React.FC = () => {
    const apollo = useApolloClient();
    const {active, profiles} = useProfile();
    const {calendarEntryColor} = useSettings();
    const theme = useTheme();
    const timeSpansResult = useQuery<TimeSpansInRangeQuery, TimeSpansInRangeQueryVariables>(gqlTimeSpan.TimeSpansInRange, {
        variables: {
            start: moment().startOf('week').format(),
            end: moment().endOf('week').format(),
        },
        fetchPolicy: 'cache-and-network',
    });
    const trackersResult = useQuery<TrackersQuery>(gqlTimeSpan.Trackers, {fetchPolicy: 'cache-and-network'});
    const tagsResult = useQuery<TagsQuery>(gqlTag.Tags);
    const [startTimer] = useMutation<StartTimerMutation, StartTimerMutationVariables>(gqlTimeSpan.StartTimer, {
        refetchQueries: [{query: gqlTimeSpan.Trackers}],
    });
    const [updateTimeSpanMutation] = useMutation<UpdateTimeSpanMutation, UpdateTimeSpanMutationVariables>(
        gqlTimeSpan.UpdateTimeSpan
    );
    const [currentDate, setCurrentDate] = React.useState(moment());
    const [stopTimer] = useMutation<StopTimerMutation, StopTimerMutationVariables>(gqlTimeSpan.StopTimer, {
        update: (cache, {data}) => {
            if (!data || !data.stopTimeSpan) {
                return;
            }
            removeFromTrackersCache(cache, data);
            addTimeSpanInRangeToCache(cache, data.stopTimeSpan, timeSpansResult.variables!);
        },
    });
    useInterval(
        () => {
            setCurrentDate(moment());
        },
        60000,
        true
    );
    React.useEffect(() => {
        window.__TRAGGO_CALENDAR = {};
        return () => (window.__TRAGGO_CALENDAR = undefined);
    }, []);
    const [ignore, setIgnore] = React.useState<boolean>(false);
    const [selected, setSelected] = React.useState<{selected: HTMLElement | null; data: TimeSpanItem | null}>({
        selected: null,
        data: null,
    });
    const [addTimeSpan] = useMutation<AddTimeSpanMutation, AddTimeSpanMutationVariables>(gqlTimeSpan.AddTimeSpan, {
        update: (cache, {data}) => {
            if (!data || !data.createTimeSpan) {
                return;
            }
            addTimeSpanInRangeToCache(cache, data.createTimeSpan, timeSpansResult.variables!);
            addTimeSpanToCache(cache, data.createTimeSpan);
        },
    });

    const values: EventInput[] = (() => {
        if (
            timeSpansResult.error ||
            timeSpansResult.loading ||
            !timeSpansResult.data ||
            timeSpansResult.data.timeSpans == null ||
            trackersResult.error ||
            trackersResult.loading ||
            !trackersResult.data ||
            trackersResult.data.timers == null ||
            tagsResult.error ||
            tagsResult.loading ||
            !tagsResult.data ||
            tagsResult.data.tags == null
        ) {
            return [];
        }
        return timeSpansResult.data.timeSpans.timeSpans
            .concat(trackersResult.data.timers)
            .sort((a, b) => a.start.toString().localeCompare(b.start.toString()))
            .map((ts) => {
                const c = eventColors(
                    ts,
                    tagsResult.data!.tags!,
                    calendarEntryColor,
                    theme.palette.mode,
                    theme.palette.getContrastText
                );
                const profile = profiles.find((p) => p.id === ts.profileId);
                const profileName = active === 'all' ? profile?.name || `Profile ${ts.profileId}` : undefined;
                return {
                    start: moment(ts.start).toDate(),
                    end: moment(ts.end || currentDate).toDate(),
                    hasEnd: !!ts.end,
                    editable: !!ts.end,
                    backgroundColor: c.backgroundColor,
                    startEditable: true,
                    id: '' + ts.id,
                    tags: ts.tags!.map(({value, key}) => ({key, value})),
                    title: ts.tags!.map((t) => t.key + ':' + t.value).join(' '),
                    extendedProps: {ts, profileName},
                    textColor: c.textColor,
                    borderColor: c.borderColor,
                    classNames: c.className ? [c.className] : undefined,
                };
            });
    })();

    const onDropOrResize: CalendarOptions['eventDrop'] & CalendarOptions['eventResize'] = (data) => {
        updateTimeSpanMutation({
            variables: {
                oldStart: moment(data.oldEvent.start!).format(),
                start: moment(data.event.start!).format(),
                end: moment(data.event.end!).format(),
                id: parseInt(data.event.id, 10),
                tags: stripTypename(data.event.extendedProps.ts.tags),
                note: data.event.extendedProps.ts.note,
            },
        });
    };
    const onSelect: CalendarOptions['select'] = (data) => {
        if (active === 'all') {
            return;
        }
        addTimeSpan({
            variables: {
                start: moment(data.start).format(),
                end: moment(data.end).format(),
                tags: [],
                note: '',
            },
        });
    };
    const onClick: CalendarOptions['eventClick'] = (data) => {
        data.jsEvent.preventDefault();
        if (data.event.id === StartTimerId) {
            if (active === 'all') {
                return;
            }
            startTimer({variables: {start: moment().format(), tags: [], note: ''}}).then(() => {
                setCurrentDate(moment());
            });
            return;
        }

        setSelected({data: data.event.extendedProps.ts, selected: data.jsEvent.target as HTMLElement});
    };
    if (active !== 'all' && trackersResult.data && !(trackersResult.data.timers || []).length) {
        const startTimerEvent: EventInput = {
            start: currentDate.toDate(),
            end: moment(currentDate).add(15, 'minute').toDate(),
            className: '__start',
            editable: false,
            id: StartTimerId,
        };
        values.push(startTimerEvent);
    }

    return (
        <Paper style={{padding: 10, bottom: 10, top: 80, position: 'absolute'}} color="red">
            {active === 'all' ? (
                <Typography align="center" variant="body2" color="text.secondary" style={{marginBottom: 8}}>
                    Choose a profile to add time
                </Typography>
            ) : null}
            <FullCalendarStyling>
                <FullCalendar
                    initialView="timeGridWeek"
                    datesSet={(x) => {
                        const range = {
                            start: moment(x.view.currentStart).format(),
                            end: moment(x.view.currentEnd).format(),
                        };
                        if (
                            !moment(timeSpansResult.variables!.start).isSame(range.start) ||
                            !moment(timeSpansResult.variables!.end).isSame(range.end)
                        ) {
                            timeSpansResult.refetch(range);
                        }
                    }}
                    views={{
                        timeGrid5Day: {
                            type: 'timeGrid',
                            duration: {days: 7},
                            buttonText: '5 day',
                            hiddenDays: [0, 6],
                        },
                    }}
                    editable={true}
                    events={values}
                    allDaySlot={false}
                    selectable={active !== 'all'}
                    selectMirror={true}
                    handleWindowResize={true}
                    height={'parent'}
                    selectMinDistance={20}
                    now={currentDate.toDate()}
                    defaultTimedEventDuration={{minute: 15}}
                    eventContent={(e) => ({
                        html: getElementContent(e.event, () => {
                            stopTimer({
                                variables: {id: e.event.extendedProps.ts.id, end: moment().format()},
                            });
                        }),
                    })}
                    eventDidMount={(e) => {
                        e.el.setAttribute('data-has-end', '' + (!e.event.extendedProps.ts || !!e.event.extendedProps.ts.end));
                    }}
                    slotLabelInterval={{minute: 60}}
                    slotDuration={{minute: 15}}
                    scrollTime={{hour: 6, minute: 30}}
                    select={onSelect}
                    firstDay={moment.localeData().firstDayOfWeek()}
                    eventResize={onDropOrResize}
                    eventClick={onClick}
                    eventDrop={onDropOrResize}
                    slotLabelFormat={(s) => toMoment(s.start.marker).format('LT')}
                    dayHeaderFormat={(s) => toMoment(s.start.marker).format('DD ddd')}
                    nowIndicator={true}
                    plugins={[dayGridPlugin, timeGridPlugin, interactionPlugin, momentPlugin]}
                    headerToolbar={{
                        center: 'title',
                        left: 'prev,next today',
                        right: 'timeGridWeek,timeGrid5Day,timeGridDay',
                    }}
                />
            </FullCalendarStyling>
            {!!selected.selected && (
                <Popper open={true} anchorEl={selected.selected} style={{zIndex: zIndexLayers.calendarPopup, maxWidth: 700}}>
                    <ClickAwayListener
                        onClickAway={() => {
                            if (ignore) {
                                return;
                            }
                            setSelected({selected: null, data: null});
                        }}>
                        <div>
                            <TimeSpan
                                elevation={10}
                                id={selected.data!.id}
                                key={selected.data!.id}
                                rangeChange={(range) => {
                                    setSelected({
                                        ...selected,
                                        data: {...selected.data!, start: range.from.format(), end: range.to && range.to.format()},
                                    });
                                }}
                                deleted={() => {
                                    removeFromTimeSpanInRangeCache(apollo.cache, selected.data!.id, timeSpansResult.variables!);
                                    setSelected({selected: null, data: null});
                                }}
                                continued={() => setCurrentDate(moment())}
                                range={{
                                    from: moment(selected.data!.start),
                                    to: selected.data!.end ? moment(selected.data!.end) : undefined,
                                }}
                                profileId={selected.data!.profileId}
                                initialTags={toTagSelectorEntry(
                                    tagsResult.data!.tags!,
                                    selected.data!.tags!.map((tag) => ({key: tag.key, value: tag.value})),
                                    selected.data!.profileId
                                )}
                                note={selected.data!.note}
                                dateSelectorOpen={setIgnore}
                                stopped={() => {
                                    setSelected({
                                        ...selected,
                                        data: {...selected.data!, end: currentDate.toDate()},
                                    });
                                }}
                            />
                        </div>
                    </ClickAwayListener>
                </Popper>
            )}
        </Paper>
    );
};

const escapeHtml = (value: string): string =>
    value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');

const profileBadge = (name?: string): string => {
    if (!name) {
        return '';
    }
    return `<span class="traggo-profile-chip" style="display:inline-block;font-size:10px;line-height:1.3;padding:0 4px;margin-right:4px;border-radius:3px;background:rgba(255,255,255,0.25);">${escapeHtml(
        name
    )}</span>`;
};

export const getElementContent = (event: EventApi, stop: () => void): string => {
    if (!event.start || !event.end) {
        return '';
    }

    if (event.id === StartTimerId) {
        return 'START';
    }

    const start = moment(event.start);
    const end = moment(event.end);
    const diff = end.diff(start, 'minute');

    const lines = Math.floor(diff / 15);
    const hasEnd = !event.extendedProps.ts || event.extendedProps.ts.end;

    let stopButton = '';
    if (!hasEnd) {
        const id = event.extendedProps.ts.id;
        if (!window.__TRAGGO_CALENDAR) {
            window.__TRAGGO_CALENDAR = {};
        }
        window.__TRAGGO_CALENDAR[id] = (e: Event) => {
            e.preventDefault();
            e.stopPropagation();
            stop();
            return false;
        };
        stopButton = `<div class="stop"><a onClick="return window.__TRAGGO_CALENDAR[${id}](event)">STOP ${timeRunningCalendar(
            start,
            end
        )}</a></div>`;
    }
    const clamp = (amount: number) =>
        `<span class="ellipsis" title="${event.title}" style="-webkit-line-clamp: ${amount}">${event.title}</span>`;

    const running = hasEnd ? `<span style="float: right">${timeRunningCalendar(start, end)}</span>` : '';
    const date = `${start.format('LT')} - ${hasEnd ? end.format('LT') : 'now'} ${running}`;
    const badge = profileBadge(event.extendedProps.profileName);
    if (lines < 2) {
        return event.title
            ? `${badge}<span class="ellipsis-single" title="${event.title}">${event.title}</span>${stopButton}`
            : `${badge}${date}${stopButton}`;
    }
    if (lines === 2) {
        if (hasEnd) {
            return `${badge}${date}<span class="ellipsis-single" title="${event.title}">${event.title}</span>${stopButton}`;
        } else {
            return `${badge}${clamp(2)}${stopButton}`;
        }
    }

    return `${badge}${date}<br/>${clamp(lines - 1)}${stopButton}`;
};
