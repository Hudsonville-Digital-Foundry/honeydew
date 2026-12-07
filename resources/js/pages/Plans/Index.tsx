import { Link } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Empty } from '@/components/lists';
import { bounds, Drawing } from '@/components/plan';
import { PlanSheet } from '@/components/sheets';
import type { Plan } from '@/types';

export default function Index({ plans }: { plans: Plan[] }) {
    const [adding, setAdding] = useState(false);

    return (
        <Layout title="Plans">
            <div className="mt-2 flex items-center justify-between gap-4">
                <h1 className="text-4xl leading-tight font-bold">Plans</h1>
                <Button onClick={() => setAdding(true)}>Draw a plan</Button>
            </div>
            {plans.length === 0 && <Empty>Draw a room to scale and see what fits before you build it.</Empty>}
            <ul className="mt-6 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                {plans.map((plan) => {
                    const { x, y, w, h } = bounds(plan.items);

                    return (
                        <li key={plan.id}>
                            <Link href={`/plans/${plan.id}`} className="block">
                                <svg
                                    viewBox={`${x} ${y} ${w} ${h}`}
                                    className="blueprint aspect-4/3 w-full rounded-md"
                                    aria-hidden
                                >
                                    <Drawing items={plan.items} unit={Math.max(w, h) / 320} />
                                </svg>
                                <span className="mt-2 block font-semibold">{plan.name}</span>
                                <span className="block text-base text-quiet">{plan.job?.name ?? plan.place?.name}</span>
                            </Link>
                        </li>
                    );
                })}
            </ul>
            {adding && <PlanSheet onClose={() => setAdding(false)} />}
        </Layout>
    );
}
