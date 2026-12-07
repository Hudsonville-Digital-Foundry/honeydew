import { Copy, Maximize, Minus, Plus, Trash2, Undo2 } from 'lucide-react';
import { useEffect, useRef, useState, type PointerEvent, type WheelEvent } from 'react';
import { Button, DeleteButton, Sheet } from '@/components/form';
import Layout from '@/components/layout';
import { bounds, Drawing } from '@/components/plan';
import { end, isLine, lengthOf, moveCorners, near, ontoWall, resize, start, type Point } from '@/lib/geometry';
import type { Paper, Plan, PlanItem } from '@/types';

const blank = { x: 0, y: 0, x2: 0, y2: 0, w: 0, h: 0, angle: 0, label: '' };

const furniture: Record<string, [number, number]> = {
    Box: [36, 24],
    Bench: [60, 20],
    Bookshelf: [36, 12],
    'Reading chair': [32, 34],
    Desk: [48, 24],
    Table: [60, 36],
    Sofa: [84, 36],
    'Twin bed': [38, 75],
    'Queen bed': [60, 80],
    Dresser: [60, 18],
};

type Tool = 'move' | 'wall' | 'line';

type Drag =
    | { kind: 'pan'; from: Point }
    | { kind: 'item'; from: Point; item: PlanItem; before: PlanItem[] }
    | { kind: 'end'; which: 'start' | 'end'; item: PlanItem; before: PlanItem[] }
    | { kind: 'draw'; id: string; from: Point; before: PlanItem[] };

const newID = () => Math.random().toString(36).slice(2, 10);
const snap = (inches: number, step = 3) => Math.round(inches / step) * step;

export default function Show({ plan, pictures }: { plan: Plan; pictures: Paper[] }) {
    const [items, setItems] = useState(plan.items);
    const [past, setPast] = useState<PlanItem[][]>([]);
    const [selected, setSelected] = useState('');
    const [tool, setTool] = useState<Tool>('move');
    const [view, setView] = useState(() => bounds(plan.items));
    const [details, setDetails] = useState({
        name: plan.name,
        backdrop_id: plan.backdrop_id,
        backdrop_width: plan.backdrop_width,
    });
    const [editing, setEditing] = useState(false);
    const status = useSaving(plan, items, details);

    const board = useRef<SVGSVGElement>(null);
    const drag = useRef<Drag | null>(null);
    const fingers = useRef(new Map<number, Point>());
    const [width, setWidth] = useState(360);

    useEffect(() => {
        const svg = board.current;
        if (!svg) return;
        const observer = new ResizeObserver(() =>
            setWidth(Math.min(svg.clientWidth, (svg.clientHeight * view.w) / view.h)),
        );
        observer.observe(svg);

        return () => observer.disconnect();
    }, [view.w, view.h]);

    const unit = view.w / Math.max(width, 1);
    const item = items.find((other) => other.id === selected);

    const at = (event: { clientX: number; clientY: number }): Point => {
        const matrix = board.current?.getScreenCTM();
        if (!matrix) return { x: 0, y: 0 };
        const point = new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix.inverse());

        return { x: point.x, y: point.y };
    };

    const commit = (next: PlanItem[], before = items) => {
        setPast((all) => [...all.slice(-49), before]);
        setItems(next);
    };

    const change = (changes: Partial<PlanItem>) =>
        commit(items.map((other) => (other.id === selected ? { ...other, ...changes } : other)));

    const remove = () => {
        commit(items.filter((other) => other.id !== selected));
        setSelected('');
    };

    const add = (fresh: Partial<PlanItem> & { kind: PlanItem['kind'] }) => {
        const middle = { x: snap(view.x + view.w / 2), y: snap(view.y + view.h / 2) };
        const added = { ...blank, ...middle, ...fresh, id: newID() };
        const placed =
            added.kind === 'door' || added.kind === 'window' ? onFreeWall(items, added) : beside(items, added);
        commit([...items, placed]);
        setSelected(placed.id);
        setTool('move');
    };

    const zoom = (by: number, around: Point = { x: view.x + view.w / 2, y: view.y + view.h / 2 }) =>
        setView((now) => {
            const scale = Math.min(Math.max(by, 24 / now.w), 6000 / now.w);

            return {
                x: around.x - (around.x - now.x) * scale,
                y: around.y - (around.y - now.y) * scale,
                w: now.w * scale,
                h: now.h * scale,
            };
        });

    // A corner close by wins, then square to where the wall started, then the nearest 3 inches.
    const corner = (point: Point, from: Point | null, except: string, all: PlanItem[]): Point => {
        for (const other of all) {
            if (other.kind !== 'wall' || other.id === except) continue;
            for (const known of [start(other), end(other)]) if (near(known, point, 14 * unit)) return known;
        }
        const next = { x: snap(point.x), y: snap(point.y) };
        if (from && Math.abs(point.x - from.x) < Math.abs(point.y - from.y) * 0.12) next.x = from.x;
        if (from && Math.abs(point.y - from.y) < Math.abs(point.x - from.x) * 0.12) next.y = from.y;

        return next;
    };

    const down = (event: PointerEvent, next: Drag | null) => {
        event.stopPropagation();
        board.current?.setPointerCapture(event.pointerId);
        fingers.current.set(event.pointerId, { x: event.clientX, y: event.clientY });
        if (fingers.current.size > 1) {
            // A second finger means a pinch, so whatever the first one started is put back...
            if (drag.current && drag.current.kind !== 'pan') setItems(drag.current.before);
            drag.current = null;
            return;
        }
        drag.current = next;
    };

    const downOnBoard = (event: PointerEvent) => {
        const point = at(event);
        if (tool === 'move') {
            setSelected('');
            down(event, { kind: 'pan', from: point });
            return;
        }
        const from = corner(point, null, '', items);
        const id = newID();
        down(event, { kind: 'draw', id, from, before: items });
        if (drag.current) setItems([...items, { ...blank, id, kind: tool, ...from, x2: from.x, y2: from.y }]);
    };

    const move = (event: PointerEvent) => {
        const old = fingers.current.get(event.pointerId);
        if (!old) return;

        if (fingers.current.size === 2) {
            const other = [...fingers.current].find(([id]) => id !== event.pointerId)?.[1];
            if (!other) return;
            const was = Math.hypot(old.x - other.x, old.y - other.y);
            const is = Math.hypot(event.clientX - other.x, event.clientY - other.y);
            if (is > 0)
                zoom(was / is, at({ clientX: (event.clientX + other.x) / 2, clientY: (event.clientY + other.y) / 2 }));
            fingers.current.set(event.pointerId, { x: event.clientX, y: event.clientY });
            return;
        }

        const now = drag.current;
        if (!now) return;
        const point = at(event);

        if (now.kind === 'pan') {
            setView((old) => ({ ...old, x: old.x + now.from.x - point.x, y: old.y + now.from.y - point.y }));
        } else if (now.kind === 'draw') {
            const to = corner(point, now.from, now.id, now.before);
            setItems([
                ...now.before,
                { ...blank, id: now.id, kind: tool === 'line' ? 'line' : 'wall', ...now.from, x2: to.x, y2: to.y },
            ]);
        } else if (now.kind === 'end') {
            const was = now.which === 'start' ? start(now.item) : end(now.item);
            const fixed = now.which === 'start' ? end(now.item) : start(now.item);
            const to = corner(
                point,
                fixed,
                now.item.id,
                now.before.filter((other) => !touches(other, was)),
            );
            const by = { x: to.x - was.x, y: to.y - was.y };
            setItems(
                now.item.kind === 'wall'
                    ? moveCorners(now.before, [was], by)
                    : now.before.map((other) =>
                          other.id !== now.item.id
                              ? other
                              : now.which === 'start'
                                ? { ...other, ...to }
                                : { ...other, x2: to.x, y2: to.y },
                      ),
            );
        } else {
            setItems(dragItem(now.before, now.item, { x: point.x - now.from.x, y: point.y - now.from.y }, 24 * unit));
        }
    };

    const up = (event: PointerEvent) => {
        fingers.current.delete(event.pointerId);
        const done = drag.current;
        drag.current = null;
        if (!done || done.kind === 'pan') return;

        const drawn = done.kind === 'draw' ? items.find((other) => other.id === done.id) : undefined;
        if (done.kind === 'draw' && (!drawn || lengthOf(drawn) < 3)) {
            setItems(done.before);
        } else if (items !== done.before) {
            commit(items, done.before);
            if (drawn) setSelected(drawn.id);
        }
    };

    const grab = (event: PointerEvent, grabbed: PlanItem) => {
        if (tool !== 'move') return;
        setSelected(grabbed.id);
        down(event, { kind: 'item', from: at(event), item: grabbed, before: items });
    };

    const undo = () => {
        const last = past.at(-1);
        if (!last) return;
        setItems(last);
        setPast(past.slice(0, -1));
        setSelected('');
    };

    return (
        <Layout title={details.name}>
            <div className="mt-2 flex items-center justify-between gap-4">
                <div className="min-w-0">
                    <h1 className="text-3xl leading-tight font-bold">{details.name}</h1>
                    <p role="status" className={status.problem ? 'text-alarm' : 'text-base text-quiet'}>
                        {status.problem || (status.saving ? 'Saving' : 'Saved')}
                    </p>
                </div>
                <Button look="plain" onClick={() => setEditing(true)}>
                    Change
                </Button>
            </div>

            <div className="mt-3 flex flex-wrap items-center gap-2">
                {(
                    [
                        ['move', 'Move'],
                        ['wall', 'Wall'],
                        ['line', 'Dashed line'],
                    ] as const
                ).map(([name, label]) => (
                    <button
                        key={name}
                        type="button"
                        aria-pressed={tool === name}
                        onClick={() => {
                            setTool(name);
                            if (name !== 'move') setSelected('');
                        }}
                        className={`min-h-11 rounded-md border px-3 ${tool === name ? 'border-ink bg-melon font-bold' : 'border-line'}`}
                    >
                        {label}
                    </button>
                ))}
                <select
                    aria-label="Add to the plan"
                    className="field w-auto!"
                    value=""
                    onChange={(event) => {
                        const choice = event.target.value;
                        const size = furniture[choice];
                        if (size) add({ kind: 'box', w: size[0], h: size[1], label: choice === 'Box' ? '' : choice });
                        else if (choice === 'door') add({ kind: 'door', w: 30 });
                        else if (choice === 'window') add({ kind: 'window', w: 36 });
                        else if (choice === 'note') add({ kind: 'note', label: 'Note' });
                    }}
                >
                    <option value="">Add</option>
                    <option value="door">Door</option>
                    <option value="window">Window</option>
                    <option value="note">Note</option>
                    <optgroup label="Furniture">
                        {Object.keys(furniture).map((name) => (
                            <option key={name}>{name}</option>
                        ))}
                    </optgroup>
                </select>
                <div className="ml-auto flex">
                    <IconButton label="Undo" onClick={undo} disabled={past.length === 0} icon={Undo2} />
                    <IconButton label="Zoom out" onClick={() => zoom(1.25)} icon={Minus} />
                    <IconButton label="Zoom in" onClick={() => zoom(0.8)} icon={Plus} />
                    <IconButton label="Show everything" onClick={() => setView(bounds(items))} icon={Maximize} />
                </div>
            </div>
            {tool !== 'move' && <p className="mt-2 text-base text-quiet">Drag on the plan to draw.</p>}

            <svg
                ref={board}
                role="application"
                aria-label="Drawing board"
                tabIndex={0}
                viewBox={`${view.x} ${view.y} ${view.w} ${view.h}`}
                className="blueprint mt-3 h-[58dvh] w-full touch-none rounded-md select-none"
                onPointerDown={downOnBoard}
                onPointerMove={move}
                onPointerUp={up}
                onPointerCancel={up}
                onWheel={(event: WheelEvent) => zoom(event.deltaY > 0 ? 1.1 : 0.9, at(event))}
                onKeyDown={(event) => {
                    if (item && (event.key === 'Delete' || event.key === 'Backspace')) remove();
                    if (event.key === 'z' && (event.metaKey || event.ctrlKey)) undo();
                }}
            >
                <Grid view={view} unit={unit} />
                {details.backdrop_id && <Backdrop id={details.backdrop_id} width={details.backdrop_width || 144} />}
                <Drawing items={items} unit={unit} selected={selected} onGrab={tool === 'move' ? grab : undefined} />
                {item &&
                    isLine(item) &&
                    (['start', 'end'] as const).map((which) => {
                        const { x, y } = which === 'start' ? start(item) : end(item);

                        return (
                            <g
                                key={which}
                                className="cursor-move"
                                onPointerDown={(event) => down(event, { kind: 'end', which, item, before: items })}
                            >
                                <circle cx={x} cy={y} r={22 * unit} fill="transparent" />
                                <circle cx={x} cy={y} r={8 * unit} className="handle" strokeWidth={2 * unit} />
                            </g>
                        );
                    })}
            </svg>

            {item ? (
                <div key={item.id} className="mt-4 flex flex-wrap items-end gap-3">
                    {isLine(item) && (
                        <Size
                            label="Length"
                            inches={lengthOf(item)}
                            set={(length) => commit(resize(items, item, length))}
                        />
                    )}
                    {!isLine(item) && item.kind !== 'note' && (
                        <Size label="Width" inches={item.w} set={(w) => change({ w })} />
                    )}
                    {item.kind === 'box' && <Size label="Depth" inches={item.h} set={(h) => change({ h })} />}
                    {item.kind !== 'wall' && item.kind !== 'door' && item.kind !== 'window' && (
                        <Field
                            label="Label"
                            value={item.label}
                            set={(label) => change({ label: label.slice(0, 100) })}
                        />
                    )}
                    {!isLine(item) && item.kind !== 'note' && (
                        <Button
                            look="plain"
                            onClick={() => change({ angle: (item.angle + (item.kind === 'box' ? 45 : 180)) % 360 })}
                        >
                            {item.kind === 'box' ? 'Turn' : 'Flip'}
                        </Button>
                    )}
                    <div className="flex">
                        {item.kind === 'box' && (
                            <IconButton
                                label="Copy it"
                                icon={Copy}
                                onClick={() => add({ ...item, x: item.x + 12, y: item.y + 12 })}
                            />
                        )}
                        <IconButton label="Delete it" icon={Trash2} onClick={remove} />
                    </div>
                </div>
            ) : (
                <p className="mt-4 text-quiet">Tap something to change its size. Pinch or scroll to zoom.</p>
            )}

            {editing && (
                <Sheet title="Change this plan" onClose={() => setEditing(false)}>
                    <div className="space-y-5">
                        <Field
                            label="Name"
                            value={details.name}
                            set={(name) => name && setDetails({ ...details, name })}
                        />
                        <div>
                            <label htmlFor="backdrop" className="mb-1 block font-semibold">
                                Trace over a picture
                            </label>
                            <select
                                id="backdrop"
                                className="field"
                                value={details.backdrop_id ?? ''}
                                onChange={(event) =>
                                    setDetails({ ...details, backdrop_id: Number(event.target.value) || null })
                                }
                            >
                                <option value="">None</option>
                                {pictures.map((picture) => (
                                    <option key={picture.id} value={picture.id}>
                                        {picture.name}
                                    </option>
                                ))}
                            </select>
                            <p className="mt-1 text-base text-quiet">
                                Scan the room with a floor plan app on an iPhone with LiDAR, save the plan as an image,
                                and add it under Papers.
                            </p>
                        </div>
                        {details.backdrop_id && (
                            <Size
                                label="How wide the whole picture is"
                                inches={details.backdrop_width || 144}
                                set={(backdrop_width) => setDetails({ ...details, backdrop_width })}
                            />
                        )}
                        <div className="flex items-center justify-between">
                            <Button onClick={() => setEditing(false)}>Done</Button>
                            <DeleteButton url={`/plans/${plan.id}`} what="this plan" />
                        </div>
                    </div>
                </Sheet>
            )}
        </Layout>
    );
}

/** Starts a door or window in the middle of a wall that doesn't have one there yet. */
function onFreeWall(items: PlanItem[], item: PlanItem): PlanItem {
    const spots = items
        .filter((wall) => wall.kind === 'wall' && lengthOf(wall) >= item.w)
        .map((wall) => ontoWall([wall], { ...item, x: (wall.x + wall.x2) / 2, y: (wall.y + wall.y2) / 2 }, Infinity));
    const free = spots.find(
        (spot) =>
            !items.some((other) => (other.kind === 'door' || other.kind === 'window') && near(other, spot, other.w)),
    );

    return free ?? spots[0] ?? item;
}

/** Keeps something new from landing exactly on top of something else. */
function beside(items: PlanItem[], item: PlanItem): PlanItem {
    let placed = item;
    while (items.some((other) => !isLine(other) && near(other, placed, 6))) {
        placed = { ...placed, x: placed.x + 12, y: placed.y + 12 };
    }

    return placed;
}

const touches = (item: PlanItem, point: Point) => near(start(item), point) || near(end(item), point);

/** A dragged wall slides straight out or in, and the walls it meets stretch to follow. */
function dragItem(items: PlanItem[], item: PlanItem, by: Point, reach: number): PlanItem[] {
    if (item.kind === 'wall') {
        const length = lengthOf(item) || 1;
        const out = { x: -(item.y2 - item.y) / length, y: (item.x2 - item.x) / length };
        const distance = snap(by.x * out.x + by.y * out.y);

        return moveCorners(items, [start(item), end(item)], { x: out.x * distance, y: out.y * distance });
    }

    const dx = snap(by.x, 1);
    const dy = snap(by.y, 1);
    const moved = { ...item, x: item.x + dx, y: item.y + dy, x2: item.x2 + dx, y2: item.y2 + dy };
    const placed = item.kind === 'door' || item.kind === 'window' ? ontoWall(items, moved, reach) : moved;

    return items.map((other) => (other.id === item.id ? placed : other));
}

/** Saves in the background a moment after each change, one save at a time, and again on the way out. */
function useSaving(plan: Plan, items: PlanItem[], details: object) {
    const version = useRef(plan.version);
    const saved = useRef(JSON.stringify({ items: plan.items, ...details }));
    const latest = useRef(saved.current);
    const busy = useRef(false);
    const [status, setStatus] = useState({ saving: false, problem: '' });
    latest.current = JSON.stringify({ items, ...details });

    const save = useRef(async () => {});
    save.current = async () => {
        if (busy.current || latest.current === saved.current) return;
        busy.current = true;
        const sending = latest.current;
        setStatus({ saving: true, problem: '' });
        try {
            const token = /XSRF-TOKEN=([^;]+)/.exec(document.cookie)?.[1] ?? '';
            const response = await fetch(`/plans/${plan.id}`, {
                method: 'PUT',
                keepalive: sending.length < 60_000,
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': decodeURIComponent(token),
                },
                body: JSON.stringify({
                    ...(JSON.parse(sending) as object),
                    place_id: plan.place_id,
                    job_id: plan.job_id,
                    version: version.current,
                }),
            });
            const answer = (await response.json()) as { version?: number; message?: string };
            if (!response.ok || answer.version === undefined) throw new Error(answer.message ?? '');
            version.current = answer.version;
            saved.current = sending;
            setStatus({ saving: false, problem: '' });
            busy.current = false;
            void save.current();
        } catch (error) {
            busy.current = false;
            const message = error instanceof Error && error.message.includes('plan') ? error.message : '';
            setStatus({ saving: false, problem: message || "Not saved. It'll try again after your next change." });
        }
    };

    const now = latest.current;
    useEffect(() => {
        if (now === saved.current) return;
        const timer = setTimeout(() => void save.current(), 600);

        return () => clearTimeout(timer);
    }, [now]);
    useEffect(() => () => void save.current(), []);

    return status;
}

function Grid({ view, unit }: { view: { x: number; y: number; w: number; h: number }; unit: number }) {
    // The board can be a different shape than the view, so the grid runs well past it...
    return (
        <>
            <defs>
                <pattern id="foot" width={12} height={12} patternUnits="userSpaceOnUse">
                    <path d="M 12 0 H 0 V 12" fill="none" className="grid-line" strokeWidth={unit * 0.75} />
                </pattern>
            </defs>
            <rect
                x={view.x - view.w * 4}
                y={view.y - view.h * 4}
                width={view.w * 9}
                height={view.h * 9}
                fill="url(#foot)"
            />
        </>
    );
}

function Backdrop({ id, width }: { id: number; width: number }) {
    const [shape, setShape] = useState(0);

    useEffect(() => {
        const picture = new Image();
        picture.onload = () => setShape(picture.naturalHeight / picture.naturalWidth);
        picture.src = `/papers/${id}`;
    }, [id]);

    return shape > 0 && <image href={`/papers/${id}`} width={width} height={width * shape} opacity={0.45} />;
}

function IconButton({
    label,
    icon: Icon,
    ...props
}: { label: string; icon: typeof Plus } & React.ButtonHTMLAttributes<HTMLButtonElement>) {
    return (
        <button
            type="button"
            aria-label={label}
            className="grid size-11 place-items-center disabled:opacity-40"
            {...props}
        >
            <Icon size={20} />
        </button>
    );
}

function Field({ label, value, set }: { label: string; value: string; set: (value: string) => void }) {
    const [text, setText] = useState(value);

    return (
        <label className="block">
            <span className="mb-1 block font-semibold">{label}</span>
            <input
                className="field"
                value={text}
                onChange={(event) => setText(event.target.value)}
                onBlur={() => text !== value && set(text.trim())}
                onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
            />
        </label>
    );
}

/** Feet and inches. */
function Size({ label, inches, set }: { label: string; inches: number; set: (inches: number) => void }) {
    const rounded = Math.round(inches * 4) / 4;
    const [parts, setParts] = useState({ feet: '', inches: '' });

    useEffect(() => {
        const feet = Math.floor(rounded / 12);
        setParts({ feet: String(feet), inches: String(rounded - feet * 12) });
    }, [rounded]);

    const done = () => {
        const total = Number(parts.feet) * 12 + Number(parts.inches);
        if (total > 0 && total < 12000 && total !== rounded) set(total);
    };

    return (
        <fieldset>
            <legend className="mb-1 font-semibold">{label}</legend>
            <div className="flex items-center gap-1.5">
                {(['feet', 'inches'] as const).map((part) => (
                    <label key={part} className="flex items-center gap-1.5">
                        <input
                            inputMode="decimal"
                            className="field w-16!"
                            value={parts[part]}
                            onChange={(event) => setParts({ ...parts, [part]: event.target.value })}
                            onBlur={done}
                            onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
                        />
                        {part === 'feet' ? 'ft' : 'in'}
                    </label>
                ))}
            </div>
        </fieldset>
    );
}
