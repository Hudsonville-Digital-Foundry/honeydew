import { Link } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Empty, Section } from '@/components/lists';
import { AddThing } from '@/components/sheets';
import { day } from '@/lib/format';
import type { Thing } from '@/types';

export default function Index({ things }: { things: Thing[] }) {
    const [adding, setAdding] = useState(false);
    const here = things.filter((thing) => !thing.retired_on);
    const gone = things.filter((thing) => thing.retired_on);

    const rooms = new Map<string, Thing[]>();
    for (const thing of here) {
        const room = thing.place?.name ?? 'Whole house';
        rooms.set(room, [...(rooms.get(room) ?? []), thing]);
    }

    return (
        <Layout title="Everything in the house">
            <div className="mt-2 flex items-start justify-between gap-4">
                <h1 className="text-4xl leading-tight font-bold text-balance">Everything in the house</h1>
                <Button onClick={() => setAdding(true)}>Add a thing</Button>
            </div>
            {here.length > 0 && (
                <Link href="/labels" className="flex min-h-11 items-center font-semibold text-leaf underline">
                    Print labels
                </Link>
            )}
            {here.length === 0 && <Empty>Start with whatever you last had to look up the model number for.</Empty>}
            <div className="grid gap-x-12 md:grid-cols-2">
                {[...rooms].map(([room, items]) => (
                    <Section key={room} title={room}>
                        <Things things={items} />
                    </Section>
                ))}
                {gone.length > 0 && (
                    <Section title="Removed or replaced">
                        <Things things={gone} />
                    </Section>
                )}
            </div>
            {adding && <AddThing onClose={() => setAdding(false)} />}
        </Layout>
    );
}

function Things({ things }: { things: Thing[] }) {
    return (
        <ul className="divide-y divide-line">
            {things.map((thing) => (
                <li key={thing.id}>
                    <Link href={`/things/${thing.id}`} className="block py-3">
                        <span className="font-semibold">{thing.name}</span>
                        <span className="block text-base text-quiet">
                            {thing.retired_on
                                ? `Until ${day(thing.retired_on)}`
                                : [thing.maker, thing.model].filter(Boolean).join(' ')}
                        </span>
                    </Link>
                </li>
            ))}
        </ul>
    );
}
