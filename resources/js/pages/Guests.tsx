import { usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Area, Button, CopyBox, RecordSheet, Text, Tick, useRecord } from '@/components/form';
import Layout from '@/components/layout';
import { Empty } from '@/components/lists';
import { day } from '@/lib/format';
import type { Choice, Shared } from '@/types';

interface Guest {
    id: number;
    name: string;
    welcome: string | null;
    place_ids: number[];
    person_ids: number[];
    whole_house: boolean;
    history: boolean;
    can_report: boolean;
    expires_on: string | null;
    seen_at: string | null;
    url: string;
}

export default function Guests({ guests }: { guests: Guest[] }) {
    const { today } = usePage<Shared>().props;
    const [open, setOpen] = useState<Guest | 'new' | null>(null);

    return (
        <Layout title="Guests">
            <div className="mx-auto max-w-3xl">
                <div className="mt-2 flex items-center justify-between gap-4">
                    <h1 className="text-4xl leading-tight font-bold">Guests</h1>
                    <Button onClick={() => setOpen('new')}>Add a guest</Button>
                </div>
                <p className="mt-2 max-w-prose text-quiet">
                    A link for a house sitter, a tenant or a buyer. They see the rooms you pick, with their facts and
                    manuals. They never see costs, notes or serial numbers.
                </p>
                {guests.length === 0 && <Empty>Nobody has a link yet.</Empty>}
                <ul className="mt-4 divide-y divide-line">
                    {guests.map((guest) => (
                        <li key={guest.id} className="space-y-3 py-5">
                            <div className="flex items-center justify-between gap-4">
                                <div>
                                    <h2 className="text-xl font-bold">{guest.name}</h2>
                                    <p className="text-base text-quiet">
                                        {guest.expires_on && guest.expires_on < today
                                            ? `Ended ${day(guest.expires_on)}`
                                            : guest.expires_on
                                              ? `Works until ${day(guest.expires_on)}`
                                              : 'Works until you delete it'}
                                        {guest.seen_at
                                            ? `, last opened ${day(guest.seen_at.slice(0, 10))}`
                                            : ', not opened yet'}
                                    </p>
                                </div>
                                <Button look="plain" onClick={() => setOpen(guest)}>
                                    Change
                                </Button>
                            </div>
                            <CopyBox text={guest.url} />
                        </li>
                    ))}
                </ul>
            </div>
            {open && <GuestSheet guest={open === 'new' ? undefined : open} onClose={() => setOpen(null)} />}
        </Layout>
    );
}

function GuestSheet({ guest, onClose }: { guest?: Guest; onClose: () => void }) {
    const { places, people } = usePage<Shared>().props.choices;
    const form = useRecord({
        name: guest?.name ?? '',
        welcome: guest?.welcome ?? '',
        place_ids: guest?.place_ids ?? [],
        person_ids: guest?.person_ids ?? [],
        whole_house: guest?.whole_house ?? false,
        history: guest?.history ?? false,
        can_report: guest?.can_report ?? true,
        expires_on: guest?.expires_on ?? '',
    });
    const flip = (name: string) => form.set(name, !form.values[name]);

    const picker = (name: 'place_ids' | 'person_ids', options: Choice[]) => {
        const picked = form.values[name] as number[];

        return options.map((option) => (
            <Tick
                key={option.id}
                label={option.name}
                on={picked.includes(option.id)}
                toggle={() =>
                    form.set(
                        name,
                        picked.includes(option.id) ? picked.filter((id) => id !== option.id) : [...picked, option.id],
                    )
                }
            />
        ));
    };

    return (
        <RecordSheet
            title={guest ? `Change ${guest.name}` : 'Add a guest'}
            form={form}
            method={guest ? 'put' : 'post'}
            url={guest ? `/guests/${guest.id}` : '/guests'}
            remove={guest && 'this link'}
            onClose={onClose}
        >
            <Text form={form} name="name" label="Who it's for" />
            <Area
                form={form}
                name="welcome"
                label="What to tell them"
                hint="Trash day, the Wi-Fi, where the key goes."
            />
            <fieldset>
                <legend className="font-semibold">Rooms they can see</legend>
                {picker('place_ids', places)}
                <Tick
                    label="Things that aren't in a room"
                    on={form.values.whole_house === true}
                    toggle={() => flip('whole_house')}
                />
            </fieldset>
            {people.length > 0 && (
                <fieldset>
                    <legend className="font-semibold">People they can call</legend>
                    {picker('person_ids', people)}
                </fieldset>
            )}
            <fieldset>
                <legend className="font-semibold">Also</legend>
                <Tick
                    label="Let them report a problem"
                    on={form.values.can_report === true}
                    toggle={() => flip('can_report')}
                />
                <Tick
                    label="Show what's been done in those rooms, without costs"
                    on={form.values.history === true}
                    toggle={() => flip('history')}
                />
            </fieldset>
            <Text form={form} name="expires_on" label="Last day it works" type="date" />
        </RecordSheet>
    );
}
