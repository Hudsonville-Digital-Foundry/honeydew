import { Link } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import {
    Add,
    Empty,
    EntryList,
    FactList,
    JobList,
    PapersSection,
    PlansSection,
    Section,
    UpkeepList,
} from '@/components/lists';
import { EntrySheet, JobSheet, PlaceSheet, AddThing, UpkeepSheet } from '@/components/sheets';
import { floors } from '@/lib/format';
import type { Entry, Job, Paper, Place, Plan, Thing, Upkeep } from '@/types';

interface Props {
    place: Place;
    things: Thing[];
    upkeep: Upkeep[];
    jobs: Job[];
    entries: Entry[];
    papers: Paper[];
    plans: Plan[];
}

export default function Show({ place, things, upkeep, jobs, entries, papers, plans }: Props) {
    const [open, setOpen] = useState<'edit' | 'thing' | 'upkeep' | 'job' | 'entry' | null>(null);
    const close = () => setOpen(null);
    const here = things.filter((thing) => !thing.retired_on);

    return (
        <Layout title={place.name}>
            <div className="mt-2 flex items-start justify-between gap-4">
                <div>
                    <h1 className="text-4xl leading-tight font-bold">{place.name}</h1>
                    {floors[place.floor] !== place.name && <p className="text-quiet">{floors[place.floor]}</p>}
                </div>
                <Button look="plain" onClick={() => setOpen('edit')}>
                    Change
                </Button>
            </div>
            <FactList facts={place.facts} />
            {place.notes && <p className="mt-4 max-w-prose whitespace-pre-line">{place.notes}</p>}

            <div className="grid gap-x-12 lg:grid-cols-2">
                <div>
                    <Section title="In here" action={<Add onClick={() => setOpen('thing')}>Add a thing</Add>}>
                        {here.length === 0 && <Empty>Nothing recorded in this room yet.</Empty>}
                        <ul className="divide-y divide-line">
                            {here.map((thing) => (
                                <li key={thing.id}>
                                    <Link href={`/things/${thing.id}`} className="block py-3">
                                        <span className="font-semibold">{thing.name}</span>
                                        <span className="block text-base text-quiet">
                                            {[thing.maker, thing.model].filter(Boolean).join(' ')}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </Section>
                    <PlansSection plans={plans} placeId={place.id} />
                    <PapersSection papers={papers} links={{ place_id: place.id }} />
                </div>
                <div>
                    <Section title="Jobs" action={<Add onClick={() => setOpen('job')}>Add a job</Add>}>
                        {jobs.length > 0 ? <JobList jobs={jobs} /> : <Empty>No jobs open in here.</Empty>}
                    </Section>
                    <Section title="Upkeep" action={<Add onClick={() => setOpen('upkeep')}>Add upkeep</Add>}>
                        {upkeep.length > 0 ? (
                            <UpkeepList upkeep={upkeep} />
                        ) : (
                            <Empty>Nothing regular to do in here.</Empty>
                        )}
                    </Section>
                    <Section title="What's happened" action={<Add onClick={() => setOpen('entry')}>Add a note</Add>}>
                        {entries.length > 0 ? (
                            <EntryList entries={entries} />
                        ) : (
                            <Empty>Nothing written down yet.</Empty>
                        )}
                    </Section>
                </div>
            </div>

            {open === 'edit' && <PlaceSheet place={place} onClose={close} />}
            {open === 'thing' && <AddThing placeId={place.id} onClose={close} />}
            {open === 'job' && <JobSheet placeId={place.id} onClose={close} />}
            {open === 'upkeep' && <UpkeepSheet placeId={place.id} onClose={close} />}
            {open === 'entry' && <EntrySheet placeId={place.id} onClose={close} />}
        </Layout>
    );
}
