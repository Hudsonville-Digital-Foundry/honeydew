import { useState } from 'react';
import { renderSVG } from 'uqr';
import { Button, Tick } from '@/components/form';
import Layout from '@/components/layout';
import type { Thing } from '@/types';

export default function Labels({ things, address }: { things: Thing[]; address: string }) {
    const [picked, setPicked] = useState<number[]>([]);
    const [full, setFull] = useState(false);
    const labels = things.filter((thing) => picked.includes(thing.id));

    return (
        <Layout title="Labels">
            <div className="print:hidden">
                <h1 className="mt-2 text-4xl leading-tight font-bold">Labels</h1>
                <p className="mt-2 max-w-prose text-quiet">
                    Print one, stick it on the furnace, and scan it with your phone to see when the filter was last
                    changed.
                </p>
                <div className="my-4 grid sm:grid-cols-2 lg:grid-cols-3">
                    {things.map((thing) => (
                        <Tick
                            key={thing.id}
                            label={thing.place ? `${thing.name}, ${thing.place.name}` : thing.name}
                            on={picked.includes(thing.id)}
                            toggle={() =>
                                setPicked(
                                    picked.includes(thing.id)
                                        ? picked.filter((id) => id !== thing.id)
                                        : [...picked, thing.id],
                                )
                            }
                        />
                    ))}
                </div>
                <Tick label="Print every fact, for a breaker directory" on={full} toggle={() => setFull(!full)} />
                <Button className="my-4" disabled={labels.length === 0} onClick={() => window.print()}>
                    Print {labels.length === 1 ? '1 label' : `${labels.length} labels`}
                </Button>
            </div>
            <div className={full ? 'space-y-4' : 'grid gap-4 sm:grid-cols-2 print:grid-cols-2'}>
                {labels.map((thing) => {
                    const facts = thing.facts.filter((fact) => fact.value);

                    return (
                        <div
                            key={thing.id}
                            className="flex break-inside-avoid items-start gap-4 border border-quiet bg-white p-3 text-black"
                        >
                            <div
                                aria-hidden
                                className="size-24 shrink-0"
                                dangerouslySetInnerHTML={{ __html: renderSVG(address + thing.id, { border: 1 }) }}
                            />
                            <div className="min-w-0 flex-1">
                                <p className="text-lg leading-tight font-bold">{thing.name}</p>
                                <dl className={full ? 'columns-2 gap-6' : ''}>
                                    {(full ? facts : facts.slice(0, 3)).map((fact, index) => (
                                        <div
                                            key={index}
                                            className="flex break-inside-avoid gap-2 text-base leading-snug"
                                        >
                                            <dt>{fact.label}</dt>
                                            <dd className="font-bold break-words">{fact.value}</dd>
                                        </div>
                                    ))}
                                </dl>
                            </div>
                        </div>
                    );
                })}
            </div>
        </Layout>
    );
}
