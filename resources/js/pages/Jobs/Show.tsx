import { Link, router } from '@inertiajs/react';
import { X } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Add, Empty, EntryList, PapersSection, PlansSection, Section } from '@/components/lists';
import { EntrySheet, FinishSheet, JobSheet } from '@/components/sheets';
import { day, money, stages } from '@/lib/format';
import type { Entry, Job, Paper, Plan, Step } from '@/types';

export default function Show({
    job,
    entries,
    papers,
    plans,
}: {
    job: Job;
    entries: Entry[];
    papers: Paper[];
    plans: Plan[];
}) {
    const [open, setOpen] = useState<'edit' | 'finish' | 'entry' | null>(null);
    const close = () => setOpen(null);
    const spent = entries.reduce((total, entry) => total + (entry.cost_cents ?? 0), 0);
    const left = job.budget_cents === null ? null : job.budget_cents - spent;

    const status =
        job.stage === 'done'
            ? `Finished ${job.finished_on ? day(job.finished_on) : ''}`
            : job.waiting_on
              ? `Waiting on ${job.waiting_on}`
              : stages[job.stage];

    return (
        <Layout title={job.name}>
            <h1 className="mt-2 text-4xl leading-tight font-bold text-balance">{job.name}</h1>
            <p className="mt-1 text-quiet">
                {status}
                {job.due_on && job.stage !== 'done' && `, by ${day(job.due_on)}`}
                {job.user && `, ${job.user.name} has it`}
            </p>
            <p className="space-x-4">
                {job.thing && (
                    <Link href={`/things/${job.thing.id}`} className="underline">
                        {job.thing.name}
                    </Link>
                )}
                {job.place && (
                    <Link href={`/rooms/${job.place.id}`} className="underline">
                        {job.place.name}
                    </Link>
                )}
                {job.person && (
                    <Link href={`/people/${job.person.id}`} className="underline">
                        {job.person.name}
                    </Link>
                )}
            </p>
            <div className="mt-4 flex gap-3">
                {job.stage !== 'done' && <Button onClick={() => setOpen('finish')}>Mark done</Button>}
                <Button look="plain" onClick={() => setOpen('edit')}>
                    {job.stage === 'done' ? 'Reopen' : 'Change'}
                </Button>
            </div>
            {job.notes && <p className="mt-5 max-w-prose whitespace-pre-line">{job.notes}</p>}

            <div className="grid gap-x-12 lg:grid-cols-2">
                <div>
                    <Steps job={job} steps={job.steps ?? []} />
                    <PlansSection plans={plans} jobId={job.id} placeId={job.place_id ?? undefined} />
                    <PapersSection papers={papers} links={{ job_id: job.id }} />
                </div>
                <Section title="Costs and notes" action={<Add onClick={() => setOpen('entry')}>Add one</Add>}>
                    {(spent > 0 || left !== null) && (
                        <p className="pt-3 text-xl font-bold">
                            {money(spent)} spent
                            {left !== null && (
                                <span className={left < 0 ? 'text-alarm' : ''}>
                                    {left < 0 ? `, ${money(-left)} over budget` : `, ${money(left)} left`}
                                </span>
                            )}
                        </p>
                    )}
                    {entries.length > 0 ? <EntryList entries={entries} /> : <Empty>Nothing spent or noted yet.</Empty>}
                </Section>
            </div>

            {open === 'edit' && <JobSheet job={job} onClose={close} />}
            {open === 'finish' && <FinishSheet job={job} onClose={close} />}
            {open === 'entry' && (
                <EntrySheet
                    jobId={job.id}
                    thingId={job.thing_id ?? undefined}
                    placeId={job.place_id ?? undefined}
                    onClose={close}
                />
            )}
        </Layout>
    );
}

function Steps({ job, steps }: { job: Job; steps: Step[] }) {
    const [name, setName] = useState('');
    const quietly = { preserveScroll: true };

    return (
        <Section title="Steps">
            <ul className="divide-y divide-line">
                {steps.map((step) => (
                    <li key={step.id} className="flex items-center">
                        <label className="flex min-h-12 flex-1 items-center gap-3 py-2">
                            <input
                                type="checkbox"
                                className="size-6 shrink-0 accent-leaf"
                                checked={step.done}
                                onChange={() =>
                                    router.put(
                                        `/jobs/${job.id}/steps/${step.id}`,
                                        { name: step.name, done: !step.done },
                                        quietly,
                                    )
                                }
                            />
                            <span className={step.done ? 'text-quiet line-through' : ''}>{step.name}</span>
                        </label>
                        <button
                            type="button"
                            aria-label={`Remove ${step.name}`}
                            className="grid size-11 place-items-center text-quiet"
                            onClick={() => router.delete(`/jobs/${job.id}/steps/${step.id}`, quietly)}
                        >
                            <X size={18} />
                        </button>
                    </li>
                ))}
            </ul>
            <form
                className="mt-3 flex gap-2"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (!name.trim()) return;
                    router.post(
                        `/jobs/${job.id}/steps`,
                        { name, done: false },
                        { ...quietly, onSuccess: () => setName('') },
                    );
                }}
            >
                <input
                    aria-label="New step"
                    placeholder="Break it down"
                    className="field"
                    value={name}
                    onChange={(event) => setName(event.target.value)}
                />
                <Button look="plain" type="submit">
                    Add
                </Button>
            </form>
        </Section>
    );
}
