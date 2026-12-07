import type { PointerEvent } from 'react';
import { angleOf, feet, isLine, lengthOf } from '@/lib/geometry';
import type { PlanItem } from '@/types';

/** The area a drawing covers, with room around it. */
export function bounds(items: PlanItem[]) {
    const xs: number[] = [];
    const ys: number[] = [];
    for (const item of items) {
        const reach = isLine(item) ? 0 : Math.max(item.w, item.h) / 2;
        xs.push(item.x - reach, item.x + reach);
        ys.push(item.y - reach, item.y + reach);
        if (isLine(item)) {
            xs.push(item.x2);
            ys.push(item.y2);
        }
    }
    if (xs.length === 0) return { x: -24, y: -24, w: 168, h: 168 };
    const [left, right, top, bottom] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)];
    const margin = Math.max(right - left, bottom - top, 48) * 0.14;

    return { x: left - margin, y: top - margin, w: right - left + margin * 2, h: bottom - top + margin * 2 };
}

/** Draws a plan. unit is how many inches one screen pixel covers, so text and lines keep their size. */
export function Drawing({
    items,
    unit,
    selected,
    onGrab,
}: {
    items: PlanItem[];
    unit: number;
    selected?: string;
    onGrab?: (event: PointerEvent, item: PlanItem) => void;
}) {
    // Furniture goes under walls, and doors cut through them...
    const order = { box: 0, line: 1, wall: 2, window: 3, door: 3, note: 4 };
    const sorted = [...items].sort((a, b) => order[a.kind] - order[b.kind]);

    return sorted.map((item) => (
        <g
            key={item.id}
            className={item.id === selected ? 'plan-item picked' : 'plan-item'}
            onPointerDown={onGrab && ((event) => onGrab(event, item))}
        >
            {isLine(item) ? <Line item={item} unit={unit} /> : <Shape item={item} unit={unit} />}
        </g>
    ));
}

function Line({ item, unit }: { item: PlanItem; unit: number }) {
    const points = { x1: item.x, y1: item.y, x2: item.x2, y2: item.y2 };
    const length = lengthOf(item);
    let angle = angleOf(item);
    if (angle > 90 || angle <= -90) angle += 180;

    return (
        <>
            <line {...points} stroke="transparent" strokeWidth={24 * unit} />
            <line
                {...points}
                className="ink"
                strokeLinecap="round"
                strokeWidth={item.kind === 'wall' ? Math.max(4.5, 3 * unit) : 1.5 * unit}
                strokeDasharray={item.kind === 'line' ? `${7 * unit} ${5 * unit}` : undefined}
            />
            {length > 40 * unit && (
                <text
                    transform={`translate(${(item.x + item.x2) / 2} ${(item.y + item.y2) / 2}) rotate(${angle})`}
                    y={-8 * unit}
                    fontSize={13 * unit}
                    textAnchor="middle"
                >
                    {[item.label, feet(length)].filter(Boolean).join(', ')}
                </text>
            )}
        </>
    );
}

function Shape({ item, unit }: { item: PlanItem; unit: number }) {
    const { kind, w, h, label } = item;
    const upsideDown = Math.abs(((((item.angle + 180) % 360) + 360) % 360) - 180) > 90;

    return (
        <g transform={`translate(${item.x} ${item.y}) rotate(${item.angle})`}>
            {kind === 'box' && (
                <rect x={-w / 2} y={-h / 2} width={w} height={h} className="box" strokeWidth={1.5 * unit} />
            )}
            {(kind === 'door' || kind === 'window') && (
                <>
                    <rect x={-w / 2} y={-12 * unit} width={w} height={24 * unit} fill="transparent" />
                    <rect x={-w / 2} y={-3.5} width={w} height={7} className="gap" />
                </>
            )}
            {kind === 'door' && (
                <path
                    d={`M ${-w / 2} 0 V ${w} A ${w} ${w} 0 0 0 ${w / 2} 0`}
                    className="ink"
                    fill="none"
                    strokeWidth={1.5 * unit}
                />
            )}
            {kind === 'window' && (
                <path
                    d={`M ${-w / 2} -2 H ${w / 2} M ${-w / 2} 2 H ${w / 2}`}
                    className="ink"
                    strokeWidth={1.5 * unit}
                />
            )}
            {(kind === 'box' || kind === 'note') && (
                <g transform={upsideDown ? 'rotate(180)' : undefined}>
                    {kind === 'note' && (
                        <rect x={-60 * unit} y={-16 * unit} width={120 * unit} height={32 * unit} fill="transparent" />
                    )}
                    <text fontSize={13 * unit} textAnchor="middle" dominantBaseline="middle">
                        {label || (kind === 'note' ? 'Note' : `${feet(w)} x ${feet(h)}`)}
                    </text>
                </g>
            )}
        </g>
    );
}
