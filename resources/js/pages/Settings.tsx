import { Link, router, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import { Button, CopyBox, DeleteButton, Select, Text, Tick, useRecord } from '@/components/form';
import Layout from '@/components/layout';
import { ImportHouse } from '@/components/import';
import { Section } from '@/components/lists';
import type { Shared } from '@/types';

interface Props {
    members: { id: number; name: string; email: string; owner: boolean }[];
    invitations: { id: number; name: string }[];
    calendar_url: string;
    status_url: string;
    mcp_url: string;
    connections: { id: number; name: string }[];
    reminders: Reminders;
}

interface Reminders {
    remind: string;
    remind_by_email: boolean;
    can_email: boolean;
    push_key: string;
    phones: number;
}

export default function Settings({
    members,
    invitations,
    calendar_url,
    status_url,
    mcp_url,
    connections,
    reminders,
}: Props) {
    const { props, flash } = usePage<Shared>();
    const { user, house } = props;

    return (
        <Layout title="Settings">
            <div className="mx-auto max-w-2xl">
                <h1 className="mt-2 text-4xl leading-tight font-bold">Settings</h1>

                <Section title="This house">
                    <HouseForm key={house.id} />
                </Section>

                <Section title="Reminders">
                    <RemindersForm reminders={reminders} />
                    <Phone reminders={reminders} />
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

                <Section title="Claude">
                    <Body>
                        <p>
                            Add this address as a custom connector in Claude, then walk around the house and tell it
                            what you see. It works as you, and it can't delete anything. claude.ai can only reach
                            Honeydew at a public https address.
                        </p>
                        <CopyBox text={mcp_url} />
                        {connections.length > 0 && (
                            <ul className="divide-y divide-line">
                                {connections.map((connection) => (
                                    <li
                                        key={connection.id}
                                        className="flex min-h-14 items-center justify-between gap-3"
                                    >
                                        <span className="min-w-0 truncate font-semibold">{connection.name}</span>
                                        <DeleteButton
                                            url={`/settings/connections/${connection.id}`}
                                            what="this connection"
                                        />
                                    </li>
                                ))}
                            </ul>
                        )}
                        <NewToken />
                        {typeof flash.token === 'string' && (
                            <>
                                <p>Copy this now. It won't be shown again.</p>
                                <CopyBox text={flash.token} />
                            </>
                        )}
                    </Body>
                </Section>

                <Section title="Home Assistant">
                    <Body>
                        <p>
                            This address says how many lights are on and why, as JSON for a REST sensor. It changes
                            along with the calendar address.
                        </p>
                        <CopyBox text={status_url} />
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

function RemindersForm({ reminders }: { reminders: Reminders }) {
    const form = useRecord({ remind: reminders.remind, remind_by_email: reminders.remind_by_email });

    return (
        <form
            className="space-y-4 pt-4"
            onSubmit={(event) => {
                event.preventDefault();
                form.send('put', '/settings/reminders');
            }}
        >
            <Select
                form={form}
                name="remind"
                label="Tell me"
                options={{
                    daily: 'In the morning, when something new is due',
                    weekly: "On Saturdays, with the week's list",
                    never: 'Never',
                }}
            />
            {reminders.can_email ? (
                <Tick
                    label="Send it by email too"
                    on={form.values.remind_by_email === true}
                    toggle={() => form.set('remind_by_email', !form.values.remind_by_email)}
                />
            ) : (
                <p className="text-quiet">Email isn't set up on this server. The README says how.</p>
            )}
            <Button type="submit" look="plain" disabled={form.saving}>
                Save
            </Button>
        </form>
    );
}

/** Turns on notifications for the phone or browser this is open on. */
function Phone({ reminders }: { reminders: Reminders }) {
    const [problem, setProblem] = useState('');
    const [busy, setBusy] = useState(false);
    const works = 'serviceWorker' in navigator && 'PushManager' in window;

    const turnOn = async () => {
        setBusy(true);
        setProblem('');
        try {
            if ((await Notification.requestPermission()) !== 'granted') {
                setProblem("Notifications are blocked for this site in your browser's settings.");
                return;
            }
            await navigator.serviceWorker.register('/sw.js');
            const worker = await navigator.serviceWorker.ready;
            const phone = await worker.pushManager.subscribe({
                userVisibleOnly: true,
                applicationServerKey: reminders.push_key,
            });
            const keys = phone.toJSON().keys ?? {};
            router.post(
                '/settings/phones',
                { endpoint: phone.endpoint, p256dh: keys.p256dh ?? '', auth: keys.auth ?? '' },
                { preserveScroll: true, onError: (errors) => setProblem(Object.values(errors)[0] ?? '') },
            );
        } catch {
            setProblem("This browser couldn't turn on notifications.");
        } finally {
            setBusy(false);
        }
    };

    return (
        <div className="space-y-3 pt-6">
            {works ? (
                <Button look="plain" disabled={busy} onClick={() => void turnOn()}>
                    Turn on notifications here
                </Button>
            ) : (
                <p className="text-quiet">
                    Notifications need an https address. On an iPhone, also add Honeydew to your home screen and open it
                    from there.
                </p>
            )}
            {problem && (
                <p role="alert" className="text-alarm">
                    {problem}
                </p>
            )}
            {reminders.phones > 0 && (
                <p>
                    On for {reminders.phones === 1 ? '1 phone or browser' : `${reminders.phones} phones and browsers`}.{' '}
                    <button
                        type="button"
                        className="min-h-11 font-semibold text-leaf underline"
                        onClick={() => router.delete('/settings/phones', { preserveScroll: true })}
                    >
                        Turn them all off
                    </button>
                </p>
            )}
        </div>
    );
}

function NewToken() {
    const form = useRecord({ name: '' });

    return (
        <form
            className="space-y-3"
            onSubmit={(event) => {
                event.preventDefault();
                form.send('post', '/settings/connections', () => form.set('name', ''));
            }}
        >
            <Text
                form={form}
                name="name"
                label="New token's name"
                hint="For apps that take a header, such as Claude Code. Name it after where you'll use it."
            />
            <Button type="submit" look="plain" disabled={form.saving}>
                Make a token
            </Button>
        </form>
    );
}
