import { Link } from '@inertiajs/react';
import { Phone } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Empty } from '@/components/lists';
import { PersonSheet } from '@/components/sheets';
import type { Person } from '@/types';

export default function Index({ people }: { people: Person[] }) {
    const [adding, setAdding] = useState(false);

    return (
        <Layout title="People">
            <div className="mx-auto max-w-3xl">
                <div className="mt-2 flex items-center justify-between gap-4">
                    <h1 className="text-4xl leading-tight font-bold">People</h1>
                    <Button onClick={() => setAdding(true)}>Add someone</Button>
                </div>
                {people.length === 0 && <Empty>Who did you call last time the furnace quit? Start with them.</Empty>}
                <ul className="mt-4 divide-y divide-line">
                    {people.map((person) => (
                        <li key={person.id} className="flex items-center gap-2">
                            <Link href={`/people/${person.id}`} className="min-w-0 flex-1 py-3">
                                <span className="font-semibold">{person.trade ?? person.name}</span>
                                <span className="block text-base text-quiet">
                                    {[person.trade && person.name, person.company].filter(Boolean).join(', ')}
                                </span>
                            </Link>
                            {person.phone && (
                                <a
                                    href={`tel:${person.phone}`}
                                    aria-label={`Call ${person.name}`}
                                    className="grid size-11 place-items-center rounded-full bg-melon"
                                >
                                    <Phone size={20} />
                                </a>
                            )}
                        </li>
                    ))}
                </ul>
            </div>
            {adding && <PersonSheet onClose={() => setAdding(false)} />}
        </Layout>
    );
}
