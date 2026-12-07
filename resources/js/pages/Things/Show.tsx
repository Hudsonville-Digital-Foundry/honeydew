import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Add, Empty, EntryList, FactList, JobList, PapersSection, Section, UpkeepList } from '@/components/lists';
import { EntrySheet, JobSheet, ThingSheet, UpkeepSheet } from '@/components/sheets';
import { day, money } from '@/lib/format';
import type { Entry, Fact, Job, Paper, Shared, Thing, Upkeep } from '@/types';

interface Props {
    thing: Thing;
    upkeep: Upkeep[];
    jobs: Job[];
    entries: Entry[];
    papers: Paper[];
}

export default function Show({ thing, upkeep, jobs, entries, papers }: Props) {
    const { today } = usePage<Shared>().props;
    const [open, setOpen] = useState<'edit' | 'upkeep' | 'job' | 'entry' | null>(null);
    const close = () => setOpen(null);
    const spent = entries.reduce((total, entry) => total + (entry.cost_cents ?? 0), 0);

    const plate: (Fact | null)[] = [
        thing.maker ? { label: 'Maker', value: thing.maker } : null,
        thing.model ? { label: 'Model', value: thing.model } : null,
        thing.serial ? { label: 'Serial number', value: thing.serial } : null,
    ];
    const history = [
        thing.installed_on && `Installed ${day(thing.installed_on)}.`,
        thing.warranty_until &&
            (thing.warranty_until >= today
                ? `Under warranty until ${day(thing.warranty_until)}.`
                : `The warranty ended ${day(thing.warranty_until)}.`),
        spent > 0 && `${money(spent)} spent on it so far.`,
        thing.retired_on && `Removed or replaced ${day(thing.retired_on)}.`,
    ].filter(Boolean);

    return (
        <Layout title={thing.name}>
            <div className="mt-2 flex items-start justify-between gap-4">
                <div>
                    <h1 className="text-4xl leading-tight font-bold">{thing.name}</h1>
                    {thing.place ? (
                        <Link href={`/rooms/${thing.place.id}`} className="text-quiet underline">
                            {thing.place.name}
                        </Link>
                    ) : (
                        <p className="text-quiet">Whole house</p>
                    )}
                </div>
                <Button look="plain" onClick={() => setOpen('edit')}>
                    Change
                </Button>
            </div>
            <FactList facts={[...thing.facts, ...plate.filter((fact) => fact !== null)]} />
            {history.length > 0 && <p className="mt-4">{history.join(' ')}</p>}
            {thing.notes && <p className="mt-4 max-w-prose whitespace-pre-line">{thing.notes}</p>}

            <div className="grid gap-x-12 lg:grid-cols-2">
                <div>
                    <Section title="Upkeep" action={<Add onClick={() => setOpen('upkeep')}>Add upkeep</Add>}>
                        {upkeep.length > 0 ? (
                            <UpkeepList upkeep={upkeep} showWhere={false} />
                        ) : (
                            <Empty>Nothing regular to do for this.</Empty>
                        )}
                    </Section>
                    <Section title="Jobs" action={<Add onClick={() => setOpen('job')}>Add a job</Add>}>
                        {jobs.length > 0 ? <JobList jobs={jobs} /> : <Empty>No jobs open for this.</Empty>}
                    </Section>
                </div>
                <div>
                    <Section title="What's happened" action={<Add onClick={() => setOpen('entry')}>Add a note</Add>}>
                        {entries.length > 0 ? (
                            <EntryList entries={entries} />
                        ) : (
                            <Empty>Nothing written down yet.</Empty>
                        )}
                    </Section>
                    <PapersSection papers={papers} links={{ thing_id: thing.id }} />
                </div>
            </div>

            {open === 'edit' && <ThingSheet thing={thing} onClose={close} />}
            {open === 'upkeep' && <UpkeepSheet thingId={thing.id} onClose={close} />}
            {open === 'job' && <JobSheet thingId={thing.id} onClose={close} />}
            {open === 'entry' && <EntrySheet thingId={thing.id} onClose={close} />}
        </Layout>
    );
}
