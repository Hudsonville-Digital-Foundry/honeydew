import { Link, router, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import { Button, DeleteButton, Text, useRecord } from '@/components/form';
import Layout from '@/components/layout';
import { ImportHouse } from '@/components/import';
import { Section } from '@/components/lists';
import type { Shared } from '@/types';

interface Props {
    members: { id: number; name: string; email: string; owner: boolean }[];
    invitations: { id: number; name: string }[];
    calendar_url: string;
}

export default function Settings({ members, invitations, calendar_url }: Props) {
    const { props, flash } = usePage<Shared>();
    const { user, house } = props;

    return (
        <Layout title="Settings">
            <div className="mx-auto max-w-2xl">
                <h1 className="mt-2 text-4xl leading-tight font-bold">Settings</h1>

                <Section title="This house">
                    <HouseForm key={house.id} />
                </Section>

                <Section title="Reminders in your calendar">
                    <Body>
                        <p>
                            Subscribe to this address in Apple Calendar, Google Calendar or Outlook, and everything due
                            shows up there. Anyone with the address can see it.
                        </p>
                        <CopyBox text={calendar_url} />
                        <Button
                            look="plain"
                            onClick={() => router.post('/settings/calendar', {}, { preserveScroll: true })}
                        >
                            Make a new address
                        </Button>
                    </Body>
                </Section>

                <Section title="Household">
                    <ul className="divide-y divide-line">
                        {members.map((member) => (
                            <li key={member.id} className="flex min-h-14 items-center justify-between gap-3">
                                <span className="min-w-0">
                                    <span className="block font-semibold">{member.name}</span>
                                    <span className="block truncate text-base text-quiet">{member.email}</span>
                                </span>
                                {user.owner && !member.owner && (
                                    <DeleteButton url={`/settings/members/${member.id}`} what={member.name} />
                                )}
                            </li>
                        ))}
                        {invitations.map((invitation) => (
                            <li key={invitation.id} className="flex min-h-14 items-center justify-between gap-3">
                                <span>{invitation.name} hasn't joined yet</span>
                                {user.owner && (
                                    <DeleteButton
                                        url={`/settings/invitations/${invitation.id}`}
                                        what="the invitation"
                                    />
                                )}
                            </li>
                        ))}
                    </ul>
                    {user.owner && (
                        <Body>
                            <Invite />
                            {typeof flash.invitation_url === 'string' && (
                                <>
                                    <p>Send them this link. It works once, for a week.</p>
                                    <CopyBox text={flash.invitation_url} />
                                </>
                            )}
                        </Body>
                    )}
                </Section>

                {user.owner && <HandOver />}

                {user.owner && (
                    <Section title="Delete this house">
                        <Body>
                            <p>
                                This deletes {house.name}, its history and its papers from this Honeydew for good.
                                Download it first.
                            </p>
                            <DeleteButton url="/settings/house" what={`${house.name} and everything in it`} />
                        </Body>
                    </Section>
                )}

                <Section title="Your account">
                    <Password />
                    <Button look="plain" onClick={() => router.post('/logout')}>
                        Sign out
                    </Button>
                </Section>
            </div>
        </Layout>
    );
}

function Body({ children }: { children: ReactNode }) {
    return <div className="space-y-4 pt-4">{children}</div>;
}

function HouseForm() {
    const { house } = usePage<Shared>().props;
    const form = useRecord({
        name: house.name,
        address: house.address ?? '',
        year_built: String(house.year_built ?? ''),
        moved_in_on: house.moved_in_on ?? '',
        timezone: house.timezone,
    });

    return (
        <form
            className="space-y-5 pt-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.send('put', '/settings/house');
            }}
        >
            <Text form={form} name="name" label="Name" />
            <Text form={form} name="address" label="Address" />
            <div className="grid grid-cols-2 gap-5">
                <Text form={form} name="year_built" label="Built in" inputMode="numeric" />
                <Text form={form} name="moved_in_on" label="Moved in" type="date" />
            </div>
            <Text form={form} name="timezone" label="Time zone" />
            <Button type="submit" disabled={form.saving}>
                Save
            </Button>
        </form>
    );
}

function Invite() {
    const form = useRecord({ name: '' });

    return (
        <form
            className="space-y-3"
            onSubmit={(event) => {
                event.preventDefault();
                form.send('post', '/settings/invitations', () => form.set('name', ''));
            }}
        >
            <Text form={form} name="name" label="Invite someone you live with" />
            <Button type="submit" look="plain" disabled={form.saving}>
                Make an invitation link
            </Button>
        </form>
    );
}

function HandOver() {
    const [costs, setCosts] = useState(true);
    const [people, setPeople] = useState(true);

    return (
        <>
            <Section title="Hand over the house">
                <Body>
                    <p>
                        Download the whole record as one file. The next owner can import it into their own Honeydew, or
                        open it in a browser and read it. It's a good copy to keep for yourself, too.
                    </p>
                    <label className="flex min-h-11 items-center gap-3">
                        <input
                            type="checkbox"
                            className="size-6 accent-leaf"
                            checked={costs}
                            onChange={() => setCosts(!costs)}
                        />
                        Include costs, budgets and receipts
                    </label>
                    <label className="flex min-h-11 items-center gap-3">
                        <input
                            type="checkbox"
                            className="size-6 accent-leaf"
                            checked={people}
                            onChange={() => setPeople(!people)}
                        />
                        Include people and who did what
                    </label>
                    {!(costs && people) && (
                        <p className="text-quiet">
                            Notes and files go along as they are, so check them for prices or names you'd rather keep.
                        </p>
                    )}
                    <a
                        href={`/settings/house/file?costs=${costs}&people=${people}`}
                        className="inline-flex min-h-11 items-center rounded-md bg-ink px-4 font-semibold text-paper"
                    >
                        Download the house
                    </a>
                </Body>
            </Section>
            <Section title="Another house">
                <Body>
                    <p>
                        For a cabin, a rental, or the next place.{' '}
                        <Link href="/houses/create" className="font-semibold text-leaf underline">
                            Add a house from scratch
                        </Link>
                        , or import one you were given.
                    </p>
                    <ImportHouse />
                </Body>
            </Section>
        </>
    );
}

function Password() {
    const form = useRecord({ current: '', password: '' });

    return (
        <form
            className="space-y-5 py-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.send('put', '/settings/password', () => {
                    form.set('current', '');
                    form.set('password', '');
                });
            }}
        >
            <Text form={form} name="current" label="Current password" type="password" autoComplete="current-password" />
            <Text form={form} name="password" label="New password" type="password" autoComplete="new-password" />
            <Button type="submit" look="plain" disabled={form.saving}>
                Change password
            </Button>
        </form>
    );
}

function CopyBox({ text }: { text: string }) {
    return (
        <input
            readOnly
            aria-label="Address to copy"
            className="field"
            value={text}
            onFocus={(event) => event.target.select()}
        />
    );
}
