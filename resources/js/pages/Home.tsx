import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Layout from '@/components/layout';
import { Add, Empty, EntryList, JobList, Section, UpkeepList } from '@/components/lists';
import { NightHouse, type Room } from '@/components/night';
import { EntrySheet, JobSheet, PlaceSheet } from '@/components/sheets';
import { day, list } from '@/lib/format';
import type { Entry, Job, Shared, Thing, Upkeep } from '@/types';

export default function Home({
    rooms,
    upkeep,
    jobs,
    warranties,
    entries,
}: {
    rooms: Room[];
    upkeep: Upkeep[];
    jobs: Job[];
    warranties: Thing[];
    entries: Entry[];
}) {
    const { today, house } = usePage<Shared>().props;
    const [adding, setAdding] = useState<'room' | 'job' | 'entry' | null>(null);
    const close = () => setAdding(null);

    const now = upkeep.filter((item) => item.due_on <= today);
    const soon = upkeep.filter((item) => item.due_on > today);
    const dueJobs = jobs.filter((job) => job.due_on !== null && job.due_on <= today);
    const otherJobs = jobs.filter((job) => !dueJobs.includes(job));
    const count = now.length + dueJobs.length;

    return (
        <Layout title={house.name}>
            <div className="grid gap-x-12 lg:grid-cols-2">
                <div>
                    <NightHouse rooms={rooms} />
                    <div className="mt-1 flex justify-between">
                        <div className="flex flex-wrap gap-x-5 font-semibold text-leaf underline">
                            <Link href="/things" className="flex min-h-11 items-center">
                                Everything
                            </Link>
                            <Link href="/plans" className="flex min-h-11 items-center">
                                Plans
                            </Link>
                            <Link href="/guests" className="flex min-h-11 items-center">
                                Guests
                            </Link>
                        </div>
                        <Add onClick={() => setAdding('room')}>Add a room</Add>
                    </div>
                </div>

                <div>
                    <h1 className="mt-4 text-3xl leading-tight font-bold text-balance lg:mt-0 lg:text-4xl">
                        {headline(rooms, count)}
                    </h1>
                    {count > 0 && (
                        <div className="mt-4">
                            <UpkeepList upkeep={now} />
                            <JobList jobs={dueJobs} />
                        </div>
                    )}
                    {soon.length > 0 && (
                        <Section title="In the next two weeks">
                            <UpkeepList upkeep={soon} />
                        </Section>
                    )}
                    {warranties.length > 0 && (
                        <Section title="Warranties about to end">
                            <ul className="divide-y divide-line">
                                {warranties.map((thing) => (
                                    <li key={thing.id}>
                                        <Link href={`/things/${thing.id}`} className="block py-3">
                                            <span className="font-semibold">{thing.name}</span>
                                            <span className="block text-base text-quiet">
                                                Covered until {thing.warranty_until && day(thing.warranty_until)}. Get
                                                anything wrong with it looked at now.
                                            </span>
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        </Section>
                    )}
                    <Section title="Jobs" action={<Add onClick={() => setAdding('job')}>Add a job</Add>}>
                        {otherJobs.length > 0 ? (
                            <JobList jobs={otherJobs} />
                        ) : (
                            <Empty>Fix the faucet, finish the attic. Add it here and it won't get forgotten.</Empty>
                        )}
                    </Section>
                    <Section title="Lately" action={<Add onClick={() => setAdding('entry')}>Add a note</Add>}>
                        {entries.length > 0 ? (
                            <EntryList entries={entries} />
                        ) : (
                            <Empty>Mark something done and it's written down here for good.</Empty>
                        )}
                    </Section>
                </div>
            </div>
            {adding === 'room' && <PlaceSheet onClose={close} />}
            {adding === 'job' && <JobSheet onClose={close} />}
            {adding === 'entry' && <EntrySheet onClose={close} />}
        </Layout>
    );
}

function headline(rooms: Room[], count: number) {
    const lit = rooms.filter((room) => room.due > 0);
    if (count === 0) return 'All the lights are off. Nothing needs you today.';
    if (lit.length === 0) return count === 1 ? 'One thing needs you today.' : `${count} things need you today.`;
    if (lit.length > 3) return `Lights on in ${lit.length} places.`;

    return lit.length === 1 ? `One light on: ${lit[0]?.name}.` : `Lights on: ${list(lit.map((room) => room.name))}.`;
}
