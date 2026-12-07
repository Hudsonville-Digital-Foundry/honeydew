import { Link, router, usePage } from '@inertiajs/react';
import { Check, FileText, Paperclip, Pencil } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { EntrySheet, PaperSheet, PlanSheet, UpkeepDetail, UploadSheet, type PaperLinks } from '@/components/sheets';
import { day, daysUntil, due, money, paperKinds, stages, where } from '@/lib/format';
import type { Entry, Fact, Job, Paper, Plan, Shared, Upkeep } from '@/types';

export function Section({ title, action, children }: { title: string; action?: ReactNode; children: ReactNode }) {
    return (
        <section className="mt-10">
            <div className="flex min-h-11 items-center justify-between gap-4 border-b-2 border-ink">
                <h2 className="text-xl font-bold">{title}</h2>
                {action}
            </div>
            {children}
        </section>
    );
}

export function Add({ children, onClick }: { children: ReactNode; onClick: () => void }) {
    return (
        <button type="button" onClick={onClick} className="min-h-11 shrink-0 font-semibold text-leaf underline">
            {children}
        </button>
    );
}

export function Empty({ children }: { children: ReactNode }) {
    return <p className="py-4 text-quiet">{children}</p>;
}

function Due({ on }: { on: string }) {
    const { today } = usePage<Shared>().props;
    const days = daysUntil(on, today);

    return (
        <span
            className={`shrink-0 rounded-md text-base ${days <= 0 ? 'bg-lamp px-2 py-0.5 font-semibold text-night' : 'text-quiet'}`}
        >
            {due(on, today)}
        </span>
    );
}

export function UpkeepList({ upkeep, showWhere = true }: { upkeep: Upkeep[]; showWhere?: boolean }) {
    const [open, setOpen] = useState<Upkeep | null>(null);
    const done = (item: Upkeep) => router.post(`/upkeep/${item.id}/done`, {}, { preserveScroll: true });

    return (
        <>
            <ul className="divide-y divide-line">
                {upkeep.map((item) => (
                    <li key={item.id} className="flex items-center gap-3">
                        <button
                            type="button"
                            aria-label={`Mark done: ${item.name}`}
                            onClick={() => done(item)}
                            className="group -ml-2 grid size-11 shrink-0 place-items-center"
                        >
                            <span className="grid size-7 place-items-center rounded-full border-2 border-quiet group-hover:border-leaf group-hover:bg-melon">
                                <Check size={16} strokeWidth={3} className="opacity-0 group-hover:opacity-100" />
                            </span>
                        </button>
                        <button
                            type="button"
                            onClick={() => setOpen(item)}
                            className="flex min-w-0 flex-1 items-center justify-between gap-3 py-3 text-left"
                        >
                            <span className="min-w-0">
                                <span className="block leading-snug font-semibold">{item.name}</span>
                                {showWhere && <span className="block text-base text-quiet">{where(item)}</span>}
                            </span>
                            <Due on={item.due_on} />
                        </button>
                    </li>
                ))}
            </ul>
            {open && <UpkeepDetail upkeep={open} onClose={() => setOpen(null)} />}
        </>
    );
}

export function JobList({ jobs, showStage = true }: { jobs: Job[]; showStage?: boolean }) {
    return (
        <ul className="divide-y divide-line">
            {jobs.map((job) => {
                const steps = job.steps ?? [];
                const about = [
                    job.waiting_on
                        ? `waiting on ${job.waiting_on}`
                        : showStage && job.stage !== 'done' && stages[job.stage].toLowerCase(),
                    job.user?.name,
                    ...job.tags,
                    steps.length > 0 && `${steps.filter((step) => step.done).length} of ${steps.length} steps done`,
                ].filter(Boolean);

                return (
                    <li key={job.id}>
                        <Link href={`/jobs/${job.id}`} className="flex items-center justify-between gap-3 py-3">
                            <span className="min-w-0">
                                <span className="block leading-snug font-semibold">{job.name}</span>
                                <span className="block text-base text-quiet">{[where(job), ...about].join(', ')}</span>
                            </span>
                            {job.due_on && <Due on={job.due_on} />}
                        </Link>
                    </li>
                );
            })}
        </ul>
    );
}

export function FactList({ facts }: { facts: Fact[] }) {
    if (facts.length === 0) return null;

    return (
        <dl className="mt-5 grid gap-x-8 gap-y-3 rounded-md bg-melon p-4 sm:grid-cols-2">
            {facts.map((fact, index) => (
                <div key={index}>
                    <dt className="text-base">{fact.label}</dt>
                    <dd className="text-xl leading-tight font-bold break-words select-all">
                        {fact.value || <span className="text-base font-normal">Not filled in yet</span>}
                    </dd>
                </div>
            ))}
        </dl>
    );
}

export function EntryList({ entries }: { entries: Entry[] }) {
    const [editing, setEditing] = useState<Entry | null>(null);
    const [attaching, setAttaching] = useState<Entry | null>(null);

    return (
        <>
            <ul className="divide-y divide-line">
                {entries.map((entry) => (
                    <li key={entry.id} id={`entry-${entry.id}`} className="scroll-mt-24 py-3 target:bg-melon">
                        <div className="flex items-start justify-between gap-3">
                            <div className="min-w-0">
                                <p className="text-base text-quiet">{day(entry.happened_on)}</p>
                                <p className="leading-snug font-semibold">{entry.title}</p>
                                <p className="text-base text-quiet">
                                    {entry.thing && (
                                        <Link href={`/things/${entry.thing.id}`} className="underline">
                                            {entry.thing.name}
                                        </Link>
                                    )}
                                    {!entry.thing && entry.place && (
                                        <Link href={`/rooms/${entry.place.id}`} className="underline">
                                            {entry.place.name}
                                        </Link>
                                    )}
                                    {(entry.thing || entry.place) && (entry.person || entry.recorded_by) && ', by '}
                                    {entry.person ? (
                                        <Link href={`/people/${entry.person.id}`} className="underline">
                                            {entry.person.name}
                                        </Link>
                                    ) : (
                                        entry.recorded_by
                                    )}
                                </p>
                            </div>
                            <div className="flex shrink-0 items-center">
                                {entry.cost_cents !== null && (
                                    <span className="mr-1 font-semibold tabular-nums">{money(entry.cost_cents)}</span>
                                )}
                                <button
                                    type="button"
                                    aria-label={`Attach a file to ${entry.title}`}
                                    className="grid size-11 place-items-center text-quiet"
                                    onClick={() => setAttaching(entry)}
                                >
                                    <Paperclip size={18} />
                                </button>
                                <button
                                    type="button"
                                    aria-label={`Change ${entry.title}`}
                                    className="-mr-3 grid size-11 place-items-center text-quiet"
                                    onClick={() => setEditing(entry)}
                                >
                                    <Pencil size={18} />
                                </button>
                            </div>
                        </div>
                        {entry.body && <p className="mt-1 max-w-prose whitespace-pre-line">{entry.body}</p>}
                        {entry.papers && entry.papers.length > 0 && <PaperGrid papers={entry.papers} />}
                    </li>
                ))}
            </ul>
            {editing && <EntrySheet entry={editing} onClose={() => setEditing(null)} />}
            {attaching && <UploadSheet links={{ entry_id: attaching.id }} onClose={() => setAttaching(null)} />}
        </>
    );
}

export function PaperGrid({ papers }: { papers: Paper[] }) {
    const [editing, setEditing] = useState<Paper | null>(null);

    return (
        <>
            <ul className="mt-3 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                {papers.map((paper) => (
                    <li key={paper.id} className="min-w-0">
                        <a href={`/papers/${paper.id}`} target="_blank" rel="noreferrer" className="block">
                            {['image/jpeg', 'image/png', 'image/gif', 'image/webp'].includes(paper.mime) ? (
                                <img
                                    src={`/papers/${paper.id}`}
                                    alt=""
                                    loading="lazy"
                                    className="aspect-4/3 w-full rounded-md border border-line object-cover"
                                />
                            ) : (
                                <span className="grid aspect-4/3 place-items-center rounded-md border border-line text-quiet">
                                    <FileText size={32} />
                                </span>
                            )}
                            <span className="mt-1 block truncate font-semibold">{paper.name}</span>
                        </a>
                        <button
                            type="button"
                            className="flex min-h-9 items-center gap-1.5 text-base text-quiet"
                            onClick={() => setEditing(paper)}
                            aria-label={`Change ${paper.name}`}
                        >
                            {paperKinds[paper.kind]} <Pencil size={14} />
                        </button>
                    </li>
                ))}
            </ul>
            {editing && <PaperSheet paper={editing} onClose={() => setEditing(null)} />}
        </>
    );
}

export function PlansSection({ plans, placeId, jobId }: { plans: Plan[]; placeId?: number; jobId?: number }) {
    const [adding, setAdding] = useState(false);

    return (
        <Section title="Plans" action={<Add onClick={() => setAdding(true)}>Draw a plan</Add>}>
            {plans.length === 0 && <Empty>Draw it to scale and see what fits before you build it.</Empty>}
            <ul className="divide-y divide-line">
                {plans.map((plan) => (
                    <li key={plan.id}>
                        <Link href={`/plans/${plan.id}`} className="block py-3 font-semibold">
                            {plan.name}
                        </Link>
                    </li>
                ))}
            </ul>
            {adding && <PlanSheet placeId={placeId} jobId={jobId} onClose={() => setAdding(false)} />}
        </Section>
    );
}

export function PapersSection({ papers, links }: { papers: Paper[]; links: PaperLinks }) {
    const [adding, setAdding] = useState(false);

    return (
        <Section title="Photos and papers" action={<Add onClick={() => setAdding(true)}>Add files</Add>}>
            {papers.length > 0 ? <PaperGrid papers={papers} /> : <Empty>No manuals, receipts or photos yet.</Empty>}
            {adding && <UploadSheet links={links} onClose={() => setAdding(false)} />}
        </Section>
    );
}
