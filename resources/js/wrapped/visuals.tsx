const COS = Math.cos(Math.PI / 6);
const SIN = Math.sin(Math.PI / 6);

type Point = [number, number];

// Isometric wireframe columns, one per value, in the style of Laravel's isometric illustrations...
export function IsoBars({ values, highlight = -1, height = 220 }: { values: number[]; highlight?: number; height?: number }) {
    const max = Math.max(...values, 1);
    const unit = 22;
    const depth = 1;
    const width = 0.8;
    const levels = 9;

    const project = (x: number, y: number, z: number): Point => [(x - y) * COS * unit, (x + y) * SIN * unit - z * unit];

    const boxes = values.map((v, i) => {
        const h = Math.max((v / max) * levels, v > 0 ? 0.3 : 0.08);
        const x = i;
        const y = 0;
        const corners = {
            topBackLeft: project(x, y, h),
            topBackRight: project(x + width, y, h),
            topFrontRight: project(x + width, y + depth, h),
            topFrontLeft: project(x, y + depth, h),
            bottomFrontRight: project(x + width, y + depth, 0),
            bottomFrontLeft: project(x, y + depth, 0),
            bottomBackRight: project(x + width, y, 0),
        };

        const stripes: [Point, Point][] = [];
        for (let z = 0.5; z < h; z += 0.5) {
            stripes.push([project(x, y + depth, z), project(x + width, y + depth, z)]);
            stripes.push([project(x + width, y + depth, z), project(x + width, y, z)]);
        }

        return { i, h, corners, stripes };
    });

    const points = boxes.flatMap((b) => Object.values(b.corners));
    const minX = Math.min(...points.map((p) => p[0])) - 2;
    const maxX = Math.max(...points.map((p) => p[0])) + 2;
    const minY = Math.min(...points.map((p) => p[1]), -levels * unit) - 2;
    const maxY = Math.max(...points.map((p) => p[1])) + 2;

    const poly = (...ps: Point[]) => ps.map((p) => p.join(',')).join(' ');

    return (
        <svg viewBox={`${minX} ${minY} ${maxX - minX} ${maxY - minY}`} style={{ height }} className="w-full overflow-visible" aria-hidden>
            {boxes.map(({ i, corners: c, stripes }) => {
                const active = i === highlight;
                return (
                    <g
                        key={i}
                        stroke="currentColor"
                        strokeWidth={active ? 1.4 : 0.8}
                        style={{ animation: `rise 600ms cubic-bezier(0.22,1,0.36,1) ${i * Math.min(45, 540 / values.length)}ms backwards` }}
                    >
                        <polygon points={poly(c.topFrontLeft, c.topFrontRight, c.bottomFrontRight, c.bottomFrontLeft)} fill="currentColor" fillOpacity={active ? 0.55 : 0.08} />
                        <polygon points={poly(c.topFrontRight, c.topBackRight, c.bottomBackRight, c.bottomFrontRight)} fill="currentColor" fillOpacity={active ? 0.35 : 0.02} />
                        <polygon points={poly(c.topBackLeft, c.topBackRight, c.topFrontRight, c.topFrontLeft)} fill="currentColor" fillOpacity={active ? 0.9 : 0.25} />
                        {stripes.map(([a, b], k) => (
                            <line key={k} x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} strokeOpacity={0.45} strokeWidth={0.5} />
                        ))}
                    </g>
                );
            })}
        </svg>
    );
}

// A single isometric block whose height grows with the value, used as a hero visual...
export function IsoTower({ levels, height = 200 }: { levels: number; height?: number }) {
    const unit = 26;
    const project = (x: number, y: number, z: number): Point => [(x - y) * COS * unit, (x + y) * SIN * unit - z * unit];
    const poly = (...ps: Point[]) => ps.map((p) => p.join(',')).join(' ');
    const floors = Math.max(1, Math.min(levels, 10));

    const blocks = Array.from({ length: floors }, (_, z) => {
        const size = 3 - z * 0.18;
        const o = (3 - size) / 2;
        return {
            top: poly(project(o, o, z + 1), project(o + size, o, z + 1), project(o + size, o + size, z + 1), project(o, o + size, z + 1)),
            left: poly(project(o, o + size, z + 1), project(o + size, o + size, z + 1), project(o + size, o + size, z + 0.15), project(o, o + size, z + 0.15)),
            right: poly(project(o + size, o + size, z + 1), project(o + size, o, z + 1), project(o + size, o, z + 0.15), project(o + size, o + size, z + 0.15)),
        };
    });

    const all = [project(0, 0, 0), project(3, 0, 0), project(3, 3, 0), project(0, 3, 0), project(0, 0, floors + 1)];
    const minX = Math.min(...all.map((p) => p[0])) - 4;
    const maxX = Math.max(...all.map((p) => p[0])) + 4;
    const minY = Math.min(...all.map((p) => p[1])) - 4;
    const maxY = Math.max(...all.map((p) => p[1])) + 4;

    return (
        <svg viewBox={`${minX} ${minY} ${maxX - minX} ${maxY - minY}`} style={{ height }} className="w-full overflow-visible" aria-hidden>
            {blocks.map((b, z) => (
                <g key={z} stroke="currentColor" strokeWidth={0.8} style={{ animation: `rise 500ms cubic-bezier(0.22,1,0.36,1) ${z * 80}ms backwards` }}>
                    <polygon points={b.left} fill="currentColor" fillOpacity={0.12} />
                    <polygon points={b.right} fill="currentColor" fillOpacity={0.04} />
                    <polygon points={b.top} fill="currentColor" fillOpacity={z === floors - 1 ? 0.85 : 0.2} />
                </g>
            ))}
        </svg>
    );
}

export function Grain() {
    return (
        <svg className="pointer-events-none absolute inset-0 z-0 h-full w-full opacity-[0.18] mix-blend-overlay" aria-hidden>
            <filter id="wrapped-grain">
                <feTurbulence type="fractalNoise" baseFrequency="0.9" numOctaves="2" stitchTiles="stitch" />
                <feColorMatrix type="saturate" values="0" />
            </filter>
            <rect width="100%" height="100%" filter="url(#wrapped-grain)" />
        </svg>
    );
}

export function GridLines() {
    return (
        <div
            className="pointer-events-none absolute inset-0 z-0 opacity-[0.14]"
            style={{
                backgroundImage:
                    'linear-gradient(to right, currentColor 1px, transparent 1px), linear-gradient(to bottom, currentColor 1px, transparent 1px)',
                backgroundSize: '28px 28px',
            }}
            aria-hidden
        />
    );
}
