import { usePage } from '@inertiajs/react';
import { FileText } from 'lucide-react';
import { Area, Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';
import { FactList, Section } from '@/components/lists';
import { day } from '@/lib/format';
import type { Fact } from '@/types';

interface Paper {
    id: number;
    name: string;
}

interface Props {
    token: string;
    house_name: string;
    welcome: string | null;
    rooms: {
        name: string;
        facts: Fact[];
        papers: Paper[];
        things: { name: string; facts: Fact[]; papers: Paper[] }[];
    }[];
    people: { name: string; trade: string | null; phone: string | null }[];
    history: { on: string; title: string }[];
    can_report: boolean;
}

export default function Guest({ token, house_name, welcome, rooms, people, history, can_report }: Props) {
    return (
        <Front title={house_name}>
            {welcome && <p className="whitespace-pre-line">{welcome}</p>}

            {people.length > 0 && (
                <Section title="Who to call">
                    <ul className="divide-y divide-line">
                        {people.map((person) => (
                            <li key={person.name} className="py-3">
                                <span className="font-semibold">{person.trade ?? person.name}</span>
                                {person.trade && <span className="block text-base text-quiet">{person.name}</span>}
                                {person.phone && (
                                    <a
                                        href={`tel:${person.phone}`}
                                        className="flex min-h-11 items-center text-xl font-bold underline"
                                    >
                                        {person.phone}
                                    </a>
                                )}
                            </li>
                        ))}
                    </ul>
                </Section>
            )}

            {rooms
                .filter((room) => room.facts.length + room.papers.length + room.things.length > 0)
                .map((room) => (
                    <Section key={room.name} title={room.name}>
                        <FactList facts={room.facts} />
                        <Manuals token={token} papers={room.papers} />
                        {room.things.map((thing, index) => (
                            <div key={index} className="mt-4">
                                <h3 className="font-semibold">{thing.name}</h3>
                                {thing.facts.length > 0 && (
                                    <div className="-mt-3">
                                        <FactList facts={thing.facts} />
                                    </div>
                                )}
                                <Manuals token={token} papers={thing.papers} />
                            </div>
                        ))}
                    </Section>
                ))}

            {history.length > 0 && (
                <Section title="What's been done">
                    <ul className="divide-y divide-line">
                        {history.map((entry, index) => (
                            <li key={index} className="py-3">
                                <span className="block text-base text-quiet">{day(entry.on)}</span>
                                {entry.title}
                            </li>
                        ))}
                    </ul>
                </Section>
            )}

            {can_report && <Report token={token} />}
        </Front>
    );
}

function Manuals({ token, papers }: { token: string; papers: Paper[] }) {
    return papers.map((paper) => (
        <a
            key={paper.id}
            href={`/guest/${token}/papers/${paper.id}`}
            target="_blank"
            rel="noreferrer"
            className="flex min-h-11 items-center gap-2 font-semibold text-leaf underline"
        >
            <FileText size={18} /> {paper.name}
        </a>
    ));
}

function Report({ token }: { token: string }) {
    const { flash } = usePage();
    const form = useRecord({ problem: '', details: '' });

    return (
        <Section title="Report a problem">
            {flash.reported === true && (
                <p role="status" className="mt-4 rounded-md bg-melon p-4 font-semibold">
                    Reported. They can see it now.
                </p>
            )}
            <form
                className="space-y-5 pt-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', `/guest/${token}/report`, () => {
                        form.set('problem', '');
                        form.set('details', '');
                    });
                }}
            >
                <Text form={form} name="problem" label="What's wrong?" />
                <Area form={form} name="details" label="Anything else they should know" />
                <Button type="submit" disabled={form.saving}>
                    Report it
                </Button>
            </form>
        </Section>
    );
}
