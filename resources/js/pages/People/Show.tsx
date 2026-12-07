import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Add, Empty, EntryList, PapersSection, Section } from '@/components/lists';
import { EntrySheet, PersonSheet } from '@/components/sheets';
import { money } from '@/lib/format';
import type { Entry, Paper, Person } from '@/types';

export default function Show({ person, entries, papers }: { person: Person; entries: Entry[]; papers: Paper[] }) {
    const [open, setOpen] = useState<'edit' | 'entry' | null>(null);
    const paid = entries.reduce((total, entry) => total + (entry.cost_cents ?? 0), 0);

    return (
        <Layout title={person.name}>
            <div className="mx-auto max-w-3xl">
                <div className="mt-2 flex items-start justify-between gap-4">
                    <div>
                        <h1 className="text-4xl leading-tight font-bold">{person.name}</h1>
                        <p className="text-quiet">{[person.trade, person.company].filter(Boolean).join(', ')}</p>
                    </div>
                    <Button look="plain" onClick={() => setOpen('edit')}>
                        Change
                    </Button>
                </div>
                <div className="mt-4 flex flex-wrap gap-x-6 text-xl font-bold">
                    {person.phone && (
                        <a href={`tel:${person.phone}`} className="flex min-h-11 items-center underline">
                            {person.phone}
                        </a>
                    )}
                    {person.email && (
                        <a href={`mailto:${person.email}`} className="flex min-h-11 items-center break-all underline">
                            {person.email}
                        </a>
                    )}
                </div>
                {person.notes && <p className="mt-2 max-w-prose whitespace-pre-line">{person.notes}</p>}
                <Section
                    title={paid > 0 ? `What they've done, ${money(paid)} in all` : "What they've done"}
                    action={<Add onClick={() => setOpen('entry')}>Add a visit</Add>}
                >
                    {entries.length > 0 ? <EntryList entries={entries} /> : <Empty>No visits written down yet.</Empty>}
                </Section>
                <PapersSection papers={papers} links={{ person_id: person.id }} />
            </div>
            {open === 'edit' && <PersonSheet person={person} onClose={() => setOpen(null)} />}
            {open === 'entry' && <EntrySheet personId={person.id} onClose={() => setOpen(null)} />}
        </Layout>
    );
}
