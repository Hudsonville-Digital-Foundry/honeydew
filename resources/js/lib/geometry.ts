import type { PlanItem } from '@/types';

export interface Point {
    x: number;
    y: number;
}

export const isLine = (item: PlanItem) => item.kind === 'wall' || item.kind === 'line';

export const start = (item: PlanItem): Point => ({ x: item.x, y: item.y });
export const end = (item: PlanItem): Point => ({ x: item.x2, y: item.y2 });

export const near = (a: Point, b: Point, within = 0.5) => Math.hypot(a.x - b.x, a.y - b.y) <= within;

export const lengthOf = (item: PlanItem) => Math.hypot(item.x2 - item.x, item.y2 - item.y);

export const angleOf = (item: PlanItem) => (Math.atan2(item.y2 - item.y, item.x2 - item.x) * 180) / Math.PI;

/** Inches as people say them: 8' 6". */
export function feet(inches: number) {
    const rounded = Math.round(inches * 2) / 2;
    const whole = Math.floor(rounded / 12);
    const rest = rounded - whole * 12;
    if (whole === 0) return `${rest}"`;

    return rest === 0 ? `${whole}'` : `${whole}' ${rest}"`;
}

/** Moves the corners at some points, taking along every wall that meets there and what's set in it. */
export function moveCorners(items: PlanItem[], corners: Point[], by: Point): PlanItem[] {
    const moves = (point: Point) => corners.some((corner) => near(corner, point));

    const walls = items.map((item) => {
        if (item.kind !== 'wall') return item;
        const moved = { ...item };
        if (moves(start(item))) Object.assign(moved, { x: item.x + by.x, y: item.y + by.y });
        if (moves(end(item))) Object.assign(moved, { x2: item.x2 + by.x, y2: item.y2 + by.y });

        return moved;
    });

    return walls.map((item) => {
        if (item.kind !== 'door' && item.kind !== 'window') return item;
        const index = items.findIndex((wall) => wall.kind === 'wall' && on(wall, item));
        const [before, after] = [items[index], walls[index]];
        if (!before || !after || before.kind !== 'wall' || lengthOf(after) === 0) return item;
        const reach = Math.min(Math.hypot(item.x - before.x, item.y - before.y), lengthOf(after));

        return {
            ...item,
            x: after.x + ((after.x2 - after.x) / lengthOf(after)) * reach,
            y: after.y + ((after.y2 - after.y) / lengthOf(after)) * reach,
            angle: item.angle + angleOf(after) - angleOf(before),
        };
    });
}

/** Whether a door or window is set in a wall: centered on it, and in line with it. */
function on(wall: PlanItem, item: PlanItem) {
    const length = lengthOf(wall);
    if (length === 0) return false;
    const off = Math.abs((item.x - wall.x) * (wall.y2 - wall.y) - (item.y - wall.y) * (wall.x2 - wall.x)) / length;
    const turned = Math.abs(Math.sin(((item.angle - angleOf(wall)) * Math.PI) / 180));
    const ends = Math.hypot(item.x - wall.x, item.y - wall.y) + Math.hypot(item.x - wall.x2, item.y - wall.y2);

    return off < 1 && turned < 0.05 && ends < length + 2;
}

/**
 * Makes a wall or line a certain length. Walls square to it at the far end slide along whole, so a
 * rectangular room stays rectangular.
 */
export function resize(items: PlanItem[], target: PlanItem, length: number): PlanItem[] {
    const now = lengthOf(target);
    if (now === 0 || length <= 0) return items;
    const along = { x: (target.x2 - target.x) / now, y: (target.y2 - target.y) / now };
    const by = { x: along.x * (length - now), y: along.y * (length - now) };
    if (target.kind === 'line') {
        return items.map((item) =>
            item.id === target.id ? { ...item, x2: item.x2 + by.x, y2: item.y2 + by.y } : item,
        );
    }

    const corners = [end(target)];
    for (const corner of corners) {
        for (const wall of items) {
            if (wall.kind !== 'wall' || lengthOf(wall) === 0) continue;
            const square =
                Math.abs((wall.x2 - wall.x) * along.x + (wall.y2 - wall.y) * along.y) / lengthOf(wall) < 0.02;
            const other = near(start(wall), corner) ? end(wall) : near(end(wall), corner) ? start(wall) : null;
            if (square && other && !corners.some((known) => near(known, other))) corners.push(other);
        }
    }

    return moveCorners(items, corners, by);
}

/** Puts a door or window on the closest wall, if one is close enough. */
export function ontoWall(items: PlanItem[], item: PlanItem, within: number): PlanItem {
    let best: { distance: number; x: number; y: number; angle: number } | null = null;
    for (const wall of items) {
        const length = lengthOf(wall);
        if (wall.kind !== 'wall' || length === 0) continue;
        const along = { x: (wall.x2 - wall.x) / length, y: (wall.y2 - wall.y) / length };
        const reach = (item.x - wall.x) * along.x + (item.y - wall.y) * along.y;
        const at = Math.round(Math.max(0, Math.min(length, reach)));
        const x = wall.x + along.x * at;
        const y = wall.y + along.y * at;
        const distance = Math.hypot(item.x - x, item.y - y);
        if (distance <= within && (!best || distance < best.distance)) {
            best = { distance, x, y, angle: angleOf(wall) };
        }
    }

    if (!best) return item;
    // A flipped door stays flipped...
    const flipped = Math.cos(((item.angle - best.angle) * Math.PI) / 180) < -0.5;

    return { ...item, x: best.x, y: best.y, angle: best.angle + (flipped ? 180 : 0) };
}
