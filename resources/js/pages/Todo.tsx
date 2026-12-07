import { usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Add, Empty, JobList, Section, UpkeepList } from '@/components/lists';
import { JobSheet, UpkeepSheet } from '@/components/sheets';
import { stages } from '@/lib/format';
import type { Job, Shared, Upkeep } from '@/types';

export default function Todo({ upkeep, jobs }: { upkeep: Upkeep[]; jobs: Job[] }) {
    const { today } = usePage<Shared>().props;
    const [adding, setAdding] = useState<'job' | 'upkeep' | null>(null);
    const now = upkeep.filter((item) => item.due_on <= today);
    const later = upkeep.filter((item) => item.due_on > today);

    return (
        <Layout title="To do">
            <div className="mt-2 flex items-center justify-between gap-4">
                <h1 className="text-4xl leading-tight font-bold">To do</h1>
                <Button onClick={() => setAdding('job')}>Add a job</Button>
            </div>
            <div className="grid gap-x-12 lg:grid-cols-2">
                <div>
                    {jobs.length === 0 && <Empty>No jobs open. Add one for anything that isn't regular upkeep.</Empty>}
                    {(['doing', 'todo', 'waiting'] as const).map((stage) => {
                        const at = jobs.filter((job) => job.stage === stage);

                        return (
                            at.length > 0 && (
                                <Section key={stage} title={stages[stage]}>
                                    <JobList jobs={at} showStage={false} />
                                </Section>
                            )
                        );
                    })}
                </div>
                <div>
                    <Section title="Upkeep due now" action={<Add onClick={() => setAdding('upkeep')}>Add upkeep</Add>}>
                        {now.length > 0 ? <UpkeepList upkeep={now} /> : <Empty>All caught up.</Empty>}
                    </Section>
                    {later.length > 0 && (
                        <Section title="Upkeep coming up">
                            <UpkeepList upkeep={later} />
                        </Section>
                    )}
                </div>
            </div>
            {adding === 'job' && <JobSheet onClose={() => setAdding(null)} />}
            {adding === 'upkeep' && <UpkeepSheet onClose={() => setAdding(null)} />}
        </Layout>
    );
}
