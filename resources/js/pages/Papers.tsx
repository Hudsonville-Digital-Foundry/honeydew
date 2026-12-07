import { useState } from 'react';
import { Button } from '@/components/form';
import Layout from '@/components/layout';
import { Empty, PaperGrid } from '@/components/lists';
import { UploadSheet } from '@/components/sheets';
import { paperKinds } from '@/lib/format';
import type { Paper } from '@/types';

export default function Papers({ papers }: { papers: Paper[] }) {
    const [adding, setAdding] = useState(false);
    const [kind, setKind] = useState('');
    const kinds = Object.keys(paperKinds).filter((name) => papers.some((paper) => paper.kind === name));

    return (
        <Layout title="Papers">
            <div className="mt-2 flex items-center justify-between gap-4">
                <h1 className="text-4xl leading-tight font-bold">Papers</h1>
                <Button onClick={() => setAdding(true)}>Add files</Button>
            </div>
            {papers.length === 0 && (
                <Empty>Manuals, receipts, permits, and photos of what's behind the walls before they close up.</Empty>
            )}
            {kinds.length > 1 && (
                <div className="mt-4 flex flex-wrap gap-2">
                    {['', ...kinds].map((name) => (
                        <button
                            key={name}
                            type="button"
                            aria-pressed={kind === name}
                            onClick={() => setKind(name)}
                            className={`min-h-11 rounded-md px-3 ${kind === name ? 'bg-melon font-bold' : 'text-quiet'}`}
                        >
                            {name ? paperKinds[name] : 'All'}
                        </button>
                    ))}
                </div>
            )}
            <PaperGrid papers={papers.filter((paper) => !kind || paper.kind === kind)} />
            {adding && <UploadSheet onClose={() => setAdding(false)} />}
        </Layout>
    );
}
