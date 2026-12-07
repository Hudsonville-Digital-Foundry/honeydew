import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Area, Button, dollars, Facts, Pick, RecordSheet, Select, Sheet, Text, useRecord } from '@/components/form';
import { day, floors, months, paperKinds, rhythm, stages } from '@/lib/format';
import type { Entry, Job, Paper, Person, Place, Shared, Thing, Upkeep } from '@/types';

interface Closable {
    onClose: () => void;
}

export function PlaceSheet({ place, onClose }: Closable & { place?: Place }) {
    const form = useRecord({
        name: place?.name ?? '',
        floor: place?.floor ?? 'main',
        facts: place?.facts ?? [],
        notes: place?.notes ?? '',
    });

    return (
        <RecordSheet
            title={place ? 'Change this room' : 'Add a room'}
            form={form}
            method={place ? 'put' : 'post'}
            url={place ? `/rooms/${place.id}` : '/rooms'}
            remove={place && 'this room'}
            onClose={onClose}
        >
            <Text form={form} name="name" label="Name" />
            <Select form={form} name="floor" label="Where it is" options={floors} />
            <Facts form={form} hint="Wall color, window size, which breaker it's on." />
            <Area form={form} name="notes" label="Notes" />
        </RecordSheet>
    );
}

/** Adds a thing: one from the catalog, which brings its upkeep along, or anything else. */
export function AddThing({ placeId, onClose }: Closable & { placeId?: number }) {
    const { catalog } = usePage<Shared>().props.choices;
    const [own, setOwn] = useState(false);
    const form = useRecord({ pick: '', name: '', place_id: placeId ?? null });

    if (own) return <ThingSheet placeId={placeId} onClose={onClose} />;

    return (
        <RecordSheet
            title="Add a thing"
            form={form}
            method="post"
            url="/things/picked"
            save="Add it with its upkeep"
            onClose={onClose}
        >
            <div>
                <label htmlFor="pick" className="mb-1 block font-semibold">
                    What is it?
                </label>
                <select
                    id="pick"
                    className="field"
                    value={form.text('pick')}
                    onChange={(event) =>
                        event.target.value === 'own' ? setOwn(true) : form.set('pick', event.target.value)
                    }
                >
                    <option value="">Choose one</option>
                    <option value="own">Something not listed here</option>
                    {catalog.map((group) => (
                        <optgroup key={group.name} label={group.name}>
                            {group.items.map((item) => (
                                <option key={item}>{item}</option>
                            ))}
                        </optgroup>
                    ))}
                </select>
                {form.errors.pick && (
                    <p role="alert" className="mt-1 text-alarm">
                        {form.errors.pick}
                    </p>
                )}
            </div>
            <Text form={form} name="name" label="What you call it" hint="Leave it blank to use the name above." />
            <Pick form={form} name="place_id" label="Room" from="places" none="Whole house" />
            <button type="button" className="min-h-11 font-semibold text-leaf underline" onClick={() => setOwn(true)}>
                Add something else instead
            </button>
        </RecordSheet>
    );
}

export function ThingSheet({ thing, placeId, onClose }: Closable & { thing?: Thing; placeId?: number }) {
    const form = useRecord({
        name: thing?.name ?? '',
        place_id: thing ? thing.place_id : (placeId ?? null),
        maker: thing?.maker ?? '',
        model: thing?.model ?? '',
        serial: thing?.serial ?? '',
        installed_on: thing?.installed_on ?? '',
        warranty_until: thing?.warranty_until ?? '',
        retired_on: thing?.retired_on ?? '',
        facts: thing?.facts ?? [],
        notes: thing?.notes ?? '',
    });

    return (
        <RecordSheet
            title={thing ? `Change ${thing.name}` : 'Add a thing'}
            form={form}
            method={thing ? 'put' : 'post'}
            url={thing ? `/things/${thing.id}` : '/things'}
            remove={thing && 'it and its upkeep'}
            onClose={onClose}
        >
            <Text form={form} name="name" label="Name" />
            <Pick form={form} name="place_id" label="Room" from="places" none="Whole house" />
            <Facts
                form={form}
                hint="Filter size, bulb type, where its shutoff is. For a breaker panel, one line per breaker."
            />
            <Text form={form} name="maker" label="Maker" />
            <Text form={form} name="model" label="Model" />
            <Text form={form} name="serial" label="Serial number" />
            <div className="grid gap-5 sm:grid-cols-2">
                <Text form={form} name="installed_on" label="Installed" type="date" />
                <Text form={form} name="warranty_until" label="Warranty until" type="date" />
            </div>
            <Area form={form} name="notes" label="Notes" />
            {thing && (
                <Text
                    form={form}
                    name="retired_on"
                    label="Removed or replaced"
                    type="date"
                    hint="Keeps its history without listing it as part of the house."
                />
            )}
        </RecordSheet>
    );
}

export function UpkeepSheet({
    upkeep,
    thingId,
    placeId,
    onClose,
}: Closable & { upkeep?: Upkeep; thingId?: number; placeId?: number }) {
    const { today } = usePage<Shared>().props;
    const form = useRecord({
        name: upkeep?.name ?? '',
        how: upkeep?.how ?? '',
        thing_id: upkeep ? upkeep.thing_id : (thingId ?? null),
        place_id: upkeep ? upkeep.place_id : (placeId ?? null),
        every: String(upkeep?.every ?? 3),
        unit: upkeep?.unit ?? 'months',
        month: String(upkeep?.month ?? ''),
        from_month: String(upkeep?.from_month ?? ''),
        to_month: String(upkeep?.to_month ?? ''),
        due_on: upkeep?.due_on ?? today,
    });

    return (
        <RecordSheet
            title={upkeep ? 'Change this upkeep' : 'Add upkeep'}
            form={form}
            method={upkeep ? 'put' : 'post'}
            url={upkeep ? `/upkeep/${upkeep.id}` : '/upkeep'}
            remove={upkeep && 'this upkeep'}
            onClose={onClose}
        >
            <Text form={form} name="name" label="What needs doing" />
            <div className="grid grid-cols-2 gap-5">
                <Text form={form} name="every" label="Every" inputMode="numeric" />
                <Select
                    form={form}
                    name="unit"
                    label="Days, months, years"
                    options={{ days: 'Days', weeks: 'Weeks', months: 'Months', years: 'Years' }}
                />
            </div>
            <Select
                form={form}
                name="month"
                label="Tied to a month"
                hint="For seasonal work, like gutters in November. It then repeats in years."
                options={monthOptions('No')}
            />
            {!form.values.month && (
                <div className="grid grid-cols-2 gap-5">
                    <Select form={form} name="from_month" label="Only from" options={monthOptions('Any month')} />
                    <Select form={form} name="to_month" label="Until the end of" options={monthOptions('Any month')} />
                </div>
            )}
            <Text form={form} name="due_on" label="Next due" type="date" />
            <Pick form={form} name="thing_id" label="Thing" from="things" />
            <Pick form={form} name="place_id" label="Room" from="places" none="Wherever the thing is" />
            <Area form={form} name="how" label="How to do it" />
        </RecordSheet>
    );
}

const monthOptions = (none: string) => ({
    '': none,
    ...Object.fromEntries(months.map((name, index) => [index + 1, name])),
});

/** What an upkeep is and how to do it, with the ways to deal with it. */
export function UpkeepDetail({ upkeep, onClose }: Closable & { upkeep: Upkeep }) {
    const [editing, setEditing] = useState(false);
    const form = useRecord({ on: usePage<Shared>().props.today, body: '', cost_cents: '', person_id: null });
    const later = (until: string) =>
        router.post(`/upkeep/${upkeep.id}/later/${until}`, {}, { preserveScroll: true, onSuccess: onClose });

    if (editing) return <UpkeepSheet upkeep={upkeep} onClose={onClose} />;

    return (
        <Sheet title={upkeep.name} onClose={onClose}>
            {upkeep.how && <p className="whitespace-pre-line">{upkeep.how}</p>}
            <p className="mt-2 text-quiet">
                {rhythm(upkeep)}. {upkeep.last_done_on ? `Last done ${day(upkeep.last_done_on)}.` : 'Not done yet.'}
            </p>
            <form
                className="mt-5 space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', `/upkeep/${upkeep.id}/done`, onClose);
                }}
            >
                <Outcome form={form} />
                <Button type="submit" className="w-full" disabled={form.saving}>
                    Mark done
                </Button>
            </form>
            <div className="mt-3 flex flex-wrap gap-2 pb-[env(safe-area-inset-bottom)]">
                <Button look="plain" onClick={() => later('next-week')}>
                    Next week
                </Button>
                <Button look="plain" onClick={() => later('next-time')}>
                    Skip this time
                </Button>
                <Button look="plain" onClick={() => setEditing(true)}>
                    Change
                </Button>
            </div>
        </Sheet>
    );
}

function Outcome({ form }: { form: ReturnType<typeof useRecord> }) {
    return (
        <>
            <div className="grid grid-cols-2 gap-5">
                <Text form={form} name="on" label="Done on" type="date" />
                <Text form={form} name="cost_cents" label="Cost" inputMode="decimal" />
            </div>
            <Pick form={form} name="person_id" label="Who did it" from="people" none="We did" />
            <Area form={form} name="body" label="Notes" />
        </>
    );
}

export function FinishSheet({ job, onClose }: Closable & { job: Job }) {
    const form = useRecord({ on: usePage<Shared>().props.today, body: '', cost_cents: '', person_id: job.person_id });

    return (
        <RecordSheet
            title={`Finish: ${job.name}`}
            form={form}
            method="post"
            url={`/jobs/${job.id}/done`}
            save="Mark done"
            onClose={onClose}
        >
            <p className="text-quiet">Cost is only what you haven't already added to this job.</p>
            <Outcome form={form} />
        </RecordSheet>
    );
}

export function JobSheet({
    job,
    thingId,
    placeId,
    onClose,
}: Closable & { job?: Job; thingId?: number; placeId?: number }) {
    const form = useRecord({
        name: job?.name ?? '',
        notes: job?.notes ?? '',
        stage: job && job.stage !== 'done' ? job.stage : 'todo',
        waiting_on: job?.waiting_on ?? '',
        due_on: job?.due_on ?? '',
        budget_cents: dollars(job?.budget_cents ?? null),
        thing_id: job ? job.thing_id : (thingId ?? null),
        place_id: job ? job.place_id : (placeId ?? null),
        tags: job?.tags.join(', ') ?? '',
        person_id: job?.person_id ?? null,
        user_id: job?.user_id ?? null,
    });

    return (
        <RecordSheet
            title={job?.stage === 'done' ? 'Reopen this job' : job ? 'Change this job' : 'Add a job'}
            form={form}
            method={job ? 'put' : 'post'}
            url={job ? `/jobs/${job.id}` : '/jobs'}
            remove={job && 'this job'}
            onClose={onClose}
        >
            <Text form={form} name="name" label="What needs doing" />
            <Select form={form} name="stage" label="Where it stands" options={stages} />
            {form.values.stage === 'waiting' && (
                <Text form={form} name="waiting_on" label="Waiting on" hint="A part, a quote, warmer weather." />
            )}
            <Pick form={form} name="place_id" label="Room" from="places" />
            <Pick form={form} name="thing_id" label="Thing" from="things" />
            <div className="grid grid-cols-2 gap-5">
                <Text form={form} name="due_on" label="Do it by" type="date" />
                <Text form={form} name="budget_cents" label="Budget" inputMode="decimal" />
            </div>
            <Pick form={form} name="user_id" label="Whose job" from="members" none="Anyone" />
            <Pick form={form} name="person_id" label="Who we're hiring" from="people" none="Nobody" />
            <Text form={form} name="tags" label="Tags" hint="Separated by commas, such as weekend, needs a ladder." />
            <Area form={form} name="notes" label="Notes" />
        </RecordSheet>
    );
}

export function EntrySheet({
    entry,
    thingId,
    placeId,
    jobId,
    personId,
    onClose,
}: Closable & { entry?: Entry; thingId?: number; placeId?: number; jobId?: number; personId?: number }) {
    const { today } = usePage<Shared>().props;
    const form = useRecord({
        title: entry?.title ?? '',
        happened_on: entry?.happened_on ?? today,
        cost_cents: dollars(entry?.cost_cents ?? null),
        body: entry?.body ?? '',
        thing_id: entry ? entry.thing_id : (thingId ?? null),
        place_id: entry ? entry.place_id : (placeId ?? null),
        person_id: entry ? entry.person_id : (personId ?? null),
        job_id: entry ? entry.job_id : (jobId ?? null),
    });

    return (
        <RecordSheet
            title={entry ? 'Change this entry' : jobId ? 'Add a cost or note' : 'Add to the timeline'}
            form={form}
            method={entry ? 'put' : 'post'}
            url={entry ? `/entries/${entry.id}` : '/entries'}
            remove={entry && 'this entry'}
            onClose={onClose}
        >
            <Text form={form} name="title" label="What happened" />
            <div className="grid grid-cols-2 gap-5">
                <Text form={form} name="happened_on" label="When" type="date" />
                <Text form={form} name="cost_cents" label="Cost" inputMode="decimal" />
            </div>
            <Pick form={form} name="place_id" label="Room" from="places" />
            <Pick form={form} name="thing_id" label="Thing" from="things" />
            <Pick form={form} name="person_id" label="Who did it" from="people" none="We did" />
            <Area form={form} name="body" label="Notes" />
        </RecordSheet>
    );
}

export function PersonSheet({ person, onClose }: Closable & { person?: Person }) {
    const form = useRecord({
        name: person?.name ?? '',
        trade: person?.trade ?? '',
        company: person?.company ?? '',
        phone: person?.phone ?? '',
        email: person?.email ?? '',
        notes: person?.notes ?? '',
    });

    return (
        <RecordSheet
            title={person ? `Change ${person.name}` : 'Add someone'}
            form={form}
            method={person ? 'put' : 'post'}
            url={person ? `/people/${person.id}` : '/people'}
            remove={person && 'this person'}
            onClose={onClose}
        >
            <Text form={form} name="name" label="Name" />
            <Text form={form} name="trade" label="What they do" hint="Plumber, lawn care, neighbor with a key." />
            <Text form={form} name="company" label="Company" />
            <Text form={form} name="phone" label="Phone" type="tel" />
            <Text form={form} name="email" label="Email" type="email" />
            <Area form={form} name="notes" label="Notes" />
        </RecordSheet>
    );
}

export function PaperSheet({ paper, onClose }: Closable & { paper: Paper }) {
    const form = useRecord({ name: paper.name, kind: paper.kind });

    return (
        <RecordSheet
            title="Change this paper"
            form={form}
            method="put"
            url={`/papers/${paper.id}`}
            remove="this paper"
            onClose={onClose}
        >
            <Text form={form} name="name" label="Name" />
            <Select form={form} name="kind" label="What it is" options={paperKinds} />
        </RecordSheet>
    );
}

export interface PaperLinks {
    thing_id?: number;
    place_id?: number;
    job_id?: number;
    entry_id?: number;
    person_id?: number;
}

export function UploadSheet({ links = {}, onClose }: Closable & { links?: PaperLinks }) {
    const [files, setFiles] = useState<File[]>([]);
    const [sending, setSending] = useState<number | null>(null);
    const [error, setError] = useState('');
    const form = useRecord({ kind: 'photo', thing_id: links.thing_id ?? null, place_id: links.place_id ?? null });
    const loose = Object.keys(links).length === 0;

    return (
        <Sheet title="File photos or papers" onClose={onClose}>
            <form
                className="space-y-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    // Multipart has no null, so links that aren't set are left out...
                    const set = Object.fromEntries(
                        Object.entries({ ...links, ...form.values }).filter(([, value]) => value !== null),
                    );
                    router.post(
                        '/papers',
                        { ...set, files },
                        {
                            forceFormData: true,
                            preserveScroll: true,
                            onStart: () => setSending(0),
                            onProgress: (progress) => setSending(progress?.percentage ?? 0),
                            onSuccess: onClose,
                            onError: (errors) => setError(Object.values(errors)[0] ?? ''),
                            onFinish: () => setSending(null),
                        },
                    );
                }}
            >
                <div>
                    <label htmlFor="files" className="mb-1 block font-semibold">
                        Files
                    </label>
                    <input
                        id="files"
                        type="file"
                        multiple
                        className="field"
                        onChange={(event) => {
                            const chosen = Array.from(event.target.files ?? []);
                            setFiles(chosen);
                            if (chosen[0] && !chosen[0].type.startsWith('image/')) form.set('kind', 'manual');
                        }}
                    />
                    {error && (
                        <p role="alert" className="mt-1 text-alarm">
                            {error}
                        </p>
                    )}
                </div>
                <Select form={form} name="kind" label="What it is" options={paperKinds} />
                {loose && (
                    <>
                        <Pick form={form} name="thing_id" label="Thing" from="things" />
                        <Pick form={form} name="place_id" label="Room" from="places" />
                    </>
                )}
                <Button type="submit" disabled={files.length === 0 || sending !== null}>
                    {sending === null ? 'File it' : `Uploading, ${Math.round(sending)}%`}
                </Button>
            </form>
        </Sheet>
    );
}

export function PlanSheet({ placeId, jobId, onClose }: Closable & { placeId?: number; jobId?: number }) {
    const form = useRecord({ name: '', width: '12', length: '10', place_id: placeId ?? null, job_id: jobId ?? null });

    return (
        <RecordSheet title="Draw a plan" form={form} method="post" url="/plans" save="Start drawing" onClose={onClose}>
            <Text form={form} name="name" label="Name" />
            <div className="grid grid-cols-2 gap-5">
                <Text form={form} name="width" label="Width in feet" inputMode="decimal" />
                <Text form={form} name="length" label="Length in feet" inputMode="decimal" />
            </div>
            <p className="text-quiet">Measure inside the walls. You can change the shape once you're drawing.</p>
            <Pick form={form} name="place_id" label="Room" from="places" />
        </RecordSheet>
    );
}
