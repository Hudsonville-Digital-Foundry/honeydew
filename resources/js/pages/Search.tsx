import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import Layout from '@/components/layout';
import { Empty } from '@/components/lists';

interface Result {
    kind: string;
    name: string;
    answer: string;
    url: string;
}

const kinds: Record<string, string> = {
    thing: 'Thing',
    room: 'Room',
    person: 'Person',
    job: 'Job',
    paper: 'Paper',
    entry: 'Timeline',
};

export default function Search({ q, results }: { q: string; results: Result[] }) {
    const [text, setText] = useState(q);
    const input = useRef<HTMLInputElement>(null);

    useEffect(() => input.current?.focus(), []);
    useEffect(() => {
        if (text === q) return;
        const timer = setTimeout(
            () => router.get('/search', { q: text }, { preserveState: true, replace: true, only: ['q', 'results'] }),
            250,
        );

        return () => clearTimeout(timer);
    }, [text, q]);

    return (
        <Layout title="Search">
            <div className="mx-auto max-w-3xl">
                <h1 className="sr-only">Search</h1>
                <input
                    ref={input}
                    type="search"
                    aria-label="Search the house"
                    placeholder="furnace filter"
                    className="field mt-2 text-xl"
                    value={text}
                    onChange={(event) => setText(event.target.value)}
                />
                {!q && <Empty>Look up a filter size, a paint color, a model number, or who fixed it last time.</Empty>}
                {q && results.length === 0 && <Empty>Nothing in the house matches “{q}”.</Empty>}
                <ul className="mt-2 divide-y divide-line">
                    {results.map((result) => (
                        <li key={result.kind + result.url}>
                            {/* A paper is a file and a timeline result has an anchor, so these are plain links. */}
                            <a href={result.url} className="block py-3">
                                <span className="text-base text-quiet">{kinds[result.kind]}</span>
                                <span className="block font-semibold">{result.name}</span>
                                {result.answer && <span className="block text-xl font-bold">{result.answer}</span>}
                            </a>
                        </li>
                    ))}
                </ul>
            </div>
        </Layout>
    );
}
