import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Empty, EntryList, Section } from '@/components/lists';
import { EntrySheet } from '@/components/sheets';
import type { Entry } from '@/types';

interface Page {
    data: Entry[];
    prev_page_url: string | null;
    next_page_url: string | null;
}

export default function Timeline({ entries }: { entries: Page }) {
    const [adding, setAdding] = useState(false);
    const years = [...new Set(entries.data.map((entry) => entry.happened_on.slice(0, 4)))];

    // The page renders after the browser has looked for the #entry it was sent to...
    useEffect(() => {
        if (location.hash) document.querySelector(location.hash)?.scrollIntoView();
    }, []);

    return (
        <Layout title="Timeline">
            <div className="mx-auto max-w-3xl">
                <div className="mt-2 flex items-center justify-between gap-4">
                    <h1 className="text-4xl leading-tight font-bold">Timeline</h1>
                    <Button onClick={() => setAdding(true)}>Add a note</Button>
                </div>
                {entries.data.length === 0 && (
                    <Empty>
                        Finished upkeep and jobs show up here on their own. Add anything older you remember, like when
                        the roof was done.
                    </Empty>
                )}
                {years.map((year) => (
                    <Section key={year} title={year}>
                        <EntryList entries={entries.data.filter((entry) => entry.happened_on.startsWith(year))} />
                    </Section>
                ))}
                <div className="mt-6 flex justify-between font-semibold text-leaf">
                    {entries.prev_page_url ? (
                        <Link href={entries.prev_page_url} className="underline">
                            Newer
                        </Link>
                    ) : (
                        <span />
                    )}
                    {entries.next_page_url && (
                        <Link href={entries.next_page_url} className="underline">
                            Older
                        </Link>
                    )}
                </div>
            </div>
            {adding && <EntrySheet onClose={() => setAdding(false)} />}
        </Layout>
    );
}
