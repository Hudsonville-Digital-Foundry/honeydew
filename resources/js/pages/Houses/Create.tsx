import { usePage } from '@inertiajs/react';
import { Button, Text, useRecord } from '@/components/form';
import { Front } from '@/components/front';
import { ImportHouse } from '@/components/import';
import { floors } from '@/lib/format';
import type { Shared } from '@/types';

interface Room {
    name: string;
    floor: string;
    usual: boolean;
}

interface Thing {
    name: string;
    usual: boolean;
}

export default function Create({ rooms, things }: { rooms: Room[]; things: Thing[] }) {
    const { user } = usePage<Shared>().props;
    const usual = (list: { name: string; usual: boolean }[]) =>
        list.filter((item) => item.usual).map((item) => item.name);
    const form = useRecord({
        name: '',
        address: '',
        year_built: '',
        moved_in_on: '',
        timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        rooms: usual(rooms),
        things: usual(things),
    });
    const toggle = (field: 'rooms' | 'things', name: string) => {
        const picked = form.values[field] as string[];
        form.set(field, picked.includes(name) ? picked.filter((item) => item !== name) : [...picked, name]);
    };

    return (
        <Front title="Tell us about the house">
            <form
                className="space-y-8"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.send('post', '/houses');
                }}
            >
                <div className="space-y-5">
                    <Text
                        form={form}
                        name="name"
                        label="What do you call it?"
                        hint="Home, the cabin, 12 Maple Street."
                    />
                    <Text form={form} name="address" label="Address" autoComplete="street-address" />
                    <div className="grid grid-cols-2 gap-5">
                        <Text form={form} name="year_built" label="Built in" inputMode="numeric" />
                        <Text form={form} name="moved_in_on" label="Moved in" type="date" />
                    </div>
                </div>

                <fieldset>
                    <legend className="text-xl font-bold">Which rooms does it have?</legend>
                    <p className="text-quiet">You can rename these and add more later.</p>
                    {Object.entries(floors).map(([floor, label]) => {
                        const here = rooms.filter((room) => room.floor === floor);

                        return (
                            here.length > 0 && (
                                <div key={floor} className="mt-4">
                                    <p className="font-semibold">{label}</p>
                                    {here.map((room) => (
                                        <Tick
                                            key={room.name}
                                            label={room.name}
                                            on={(form.values.rooms as string[]).includes(room.name)}
                                            toggle={() => toggle('rooms', room.name)}
                                        />
                                    ))}
                                </div>
                            )
                        );
                    })}
                </fieldset>

                <fieldset>
                    <legend className="text-xl font-bold">And which of these?</legend>
                    <p className="mb-2 text-quiet">Each one comes with its upkeep already scheduled.</p>
                    {things.map((thing) => (
                        <Tick
                            key={thing.name}
                            label={thing.name}
                            on={(form.values.things as string[]).includes(thing.name)}
                            toggle={() => toggle('things', thing.name)}
                        />
                    ))}
                </fieldset>

                <Text form={form} name="timezone" label="Time zone" />
                <Button type="submit" className="w-full" disabled={form.saving}>
                    Open the house
                </Button>
            </form>

            {user.owner && (
                <section className="mt-12 border-t-2 border-ink pt-5">
                    <h2 className="text-xl font-bold">Were you given a house file?</h2>
                    <p className="mb-4 text-quiet">Import it and start where the last owner left off.</p>
                    <ImportHouse />
                </section>
            )}
        </Front>
    );
}

function Tick({ label, on, toggle }: { label: string; on: boolean; toggle: () => void }) {
    return (
        <label className="flex min-h-11 items-center gap-3">
            <input type="checkbox" className="size-6 accent-leaf" checked={on} onChange={toggle} />
            {label}
        </label>
    );
}
