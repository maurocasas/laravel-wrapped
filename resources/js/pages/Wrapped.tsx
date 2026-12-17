import { Head, Link } from '@inertiajs/react';
import { type ReactNode, useCallback, useEffect, useState } from 'react';

import { Grain, GridLines, IsoBars, IsoTower } from '../wrapped/visuals';

interface Count {
    name: string;
    count: number;
}

interface Moment {
    application: string;
    environment: string;
    message: string;
    branch: string;
    seconds: number;
    at: string;
}

interface WrappedData {
    year: number;
    organization: string;
    timezone: string;
    tokenReadOnly: boolean;
    truncated: boolean;
    applications: {
        total: number;
        createdThisYear: number;
        environments: number;
        frameworks: Count[] | null;
        regions: Count[] | null;
        newest: { name: string; at: string } | null;
    };
    deployments: {
        total: number;
        succeeded: number;
        failed: number;
        successRate: number;
        totalMinutes: number;
        averageSeconds: number;
        fastest: Moment | null;
        slowest: Moment | null;
        byMonth: number[];
        byWeekday: number[];
        byHour: number[];
        peakHour: number;
        busiestDay: { date: string; count: number } | null;
        longestStreak: number;
        activeDays: number;
        fridayDeploys: number;
        lateNight: number;
        fixCommits: number;
        topApplications: Count[] | null;
        topBranches: Count[] | null;
        topDeployers: Count[] | null;
    };
    facts: {
        weekendDeploys: number;
        earlyBird: Moment | null;
        nightOwl: Moment | null;
        holidays: Count[] | null;
        longestBreak: { from: string; to: string; days: number } | null;
        cleanRun: number;
        recoveryMinutes: number;
        mostFailedApp: Count | null;
        topWords: Count[] | null;
        topEmoji: Count[] | null;
        lazyCommits: number;
        shortestMessage: string;
        longestMessage: number;
        reverts: number;
        uniqueBranches: number;
        longestBranch: string;
        uniqueAuthors: number;
        hoursBetween: number;
        busiestHour: { date: string; hour: number; count: number } | null;
    };
    infrastructure: {
        available: boolean;
        databases: Count[] | null;
        caches: Count[] | null;
        newThisYear: number;
    };
    persona: { key: string; title: string; description: string };
}

type Theme = 'cloud' | 'laravel' | 'coal' | 'olive' | 'paper';

interface Story {
    key: string;
    kicker: string;
    theme: Theme;
    texture?: 'grid' | 'grain';
    content: ReactNode;
}

const STORY_MS = 7000;
const monthNames = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
const number = new Intl.NumberFormat('en-US');

export default function Wrapped({ wrapped, demo = false }: { wrapped: WrappedData; demo?: boolean }) {
    const stories = buildStories(wrapped, demo);
    const [index, setIndex] = useState(0);
    const [paused, setPaused] = useState(false);
    const scale = useCardScale();
    const last = stories.length - 1;

    const go = useCallback((delta: number) => setIndex((i) => Math.min(Math.max(i + delta, 0), last)), [last]);

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if (e.key === 'ArrowRight') go(1);
            if (e.key === 'ArrowLeft') go(-1);
            if (e.key === ' ') {
                e.preventDefault();
                setPaused((p) => !p);
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [go]);

    const story = stories[index];

    return (
        <>
            <Head title={`${wrapped.organization} · Laravel Wrapped ${wrapped.year}`} />

            <div className="flex min-h-dvh flex-col bg-paper font-sans tracking-[-0.025em] text-ink antialiased">
                <header className="border-b border-line">
                    <div className="mx-auto flex h-14 max-w-6xl items-center justify-between border-x border-line px-5">
                        <Link href="/" className="text-[15px] font-medium">
                            Laravel Wrapped <span className="text-muted">{wrapped.year}</span>
                        </Link>
                        <span className="hidden font-mono text-xs tracking-normal text-muted uppercase sm:inline">
                            {wrapped.organization} · {String(index + 1).padStart(2, '0')}/{String(stories.length).padStart(2, '0')}
                        </span>
                        <div className="flex items-center gap-2">
                            <NavButton label="Previous" onClick={() => go(-1)} disabled={index === 0}>
                                ‹
                            </NavButton>
                            <NavButton label="Next" onClick={() => go(1)} disabled={index === last}>
                                ›
                            </NavButton>
                        </div>
                    </div>
                </header>

                <main className="mx-auto flex w-full max-w-6xl flex-1 items-center justify-center border-x border-line p-3 sm:p-6">
                    <article
                        className={`theme-${story.theme} relative isolate flex h-[746px] w-[420px] shrink-0 flex-col overflow-hidden rounded-[6px] p-5 text-(--fg) select-none ${story.theme === 'paper' ? 'border border-line-strong' : ''}`}
                        style={{ zoom: scale }}
                        onPointerDown={() => setPaused(true)}
                        onPointerUp={() => setPaused(false)}
                        onPointerLeave={() => setPaused(false)}
                    >
                        {story.texture === 'grid' && <GridLines />}
                        {story.texture === 'grain' && <Grain />}

                        <div className="relative z-10 flex gap-1">
                            {stories.map((s, i) => (
                                <span key={s.key} className="h-[2px] flex-1 overflow-hidden bg-(--line)">
                                    {(i < index || (i === index && i === last)) && <span className="block h-full w-full bg-(--fg)" />}
                                    {i === index && i !== last && (
                                        <span
                                            className="block h-full bg-(--fg)"
                                            style={{ animation: `fill ${STORY_MS}ms linear forwards`, animationPlayState: paused ? 'paused' : 'running' }}
                                            onAnimationEnd={() => go(1)}
                                        />
                                    )}
                                </span>
                            ))}
                        </div>

                        <div className="relative z-10 mt-4 flex items-center justify-between font-mono text-[11px] tracking-normal text-(--muted) uppercase">
                            <span className="flex items-center gap-1.5">
                                <span className="inline-block h-3 w-1.5 animate-[blink_1.1s_steps(1)_infinite] bg-(--fg)" />
                                {story.kicker}
                            </span>
                            <span>{String(index + 1).padStart(2, '0')}</span>
                        </div>

                        <div className="absolute inset-0 z-20 flex">
                            <button aria-label="Previous" className="h-full w-1/3 cursor-w-resize" onClick={() => go(-1)} />
                            <button aria-label="Next" className="h-full w-2/3 cursor-e-resize" onClick={() => go(1)} />
                        </div>

                        <div key={story.key} className="relative z-10 flex flex-1 animate-[rise_500ms_cubic-bezier(0.22,1,0.36,1)_backwards] flex-col">
                            {story.content}
                        </div>
                    </article>
                </main>

                <footer className="border-t border-line">
                    <div className="mx-auto flex max-w-6xl flex-wrap justify-between gap-2 border-x border-line px-5 py-3 font-mono text-[11px] tracking-normal text-muted">
                        <span>Tap the sides to move · press and hold to pause</span>
                        <span>Times in {wrapped.timezone} · Independent project, not affiliated with Laravel</span>
                    </div>
                </footer>
            </div>
        </>
    );
}

function buildStories(w: WrappedData, demo: boolean): Story[] {
    const d = w.deployments;
    const f = w.facts;
    const a = w.applications;
    const stories: Story[] = [];
    const add = (key: string, kicker: string, theme: Theme, texture: Story['texture'], content: ReactNode) =>
        stories.push({ key, kicker, theme, texture, content });

    add(
        'intro',
        `Wrapped ${w.year}`,
        'cloud',
        'grid',
        <>
            <Headline muted="This was your year on Laravel Cloud.">{sentence(w.organization)}</Headline>
            <div className="my-auto">
                <IsoBars values={d.byMonth} highlight={indexOfMax(d.byMonth)} height={250} />
            </div>
            <Stat value={w.year} label="Wrapped" plain />
            {!w.tokenReadOnly && !demo && (
                <p className="mt-3 border border-(--line) bg-(--tile) px-3 py-2 font-mono text-[11px] tracking-normal">
                    The token you used can write. Next time, use a read-only one.
                </p>
            )}
        </>,
    );

    if (d.total === 0) {
        add(
            'none',
            'Deploys',
            'coal',
            'grain',
            <>
                <Headline muted="If you don't touch it, it can't break.">Zero deploys in {w.year}.</Headline>
                <div className="mt-auto">
                    <Stat value={0} label="deploys" />
                </div>
            </>,
        );
    } else {
        add(
            'total',
            'Deploys this year',
            'coal',
            'grain',
            <>
                <Headline muted={`Spread across ${number.format(d.activeDays)} days.`}>You never stopped shipping this year.</Headline>
                <div className="my-auto text-laravel">
                    <IsoTower levels={Math.ceil(Math.log10(d.total + 1) * 3)} height={240} />
                </div>
                <Stat value={d.total} label={`deploys · one every ${formatHours(f.hoursBetween)}`} />
            </>,
        );

        add(
            'minutes',
            'Build minutes',
            'paper',
            undefined,
            <>
                <Headline muted="Measured in things more fun than a build.">
                    {number.format(Math.round(d.totalMinutes))} minutes of building.
                </Headline>
                <div className="my-auto text-laravel">
                    <IsoTower levels={Math.ceil(Math.log10(d.totalMinutes + 1) * 2.5)} height={190} />
                </div>
                <div>
                    <Rows
                        items={[
                            { name: 'Movies', count: Math.max(1, Math.round(d.totalMinutes / 120)) },
                            { name: 'Songs', count: Math.round(d.totalMinutes / 3.5) },
                            { name: 'Coffees', count: Math.max(1, Math.round(d.totalMinutes / 5)) },
                            { name: 'Football matches', count: Math.max(1, Math.round(d.totalMinutes / 90)) },
                        ]}
                    />
                </div>
            </>,
        );

        const busiest = indexOfMax(d.byMonth);
        const quietest = indexOfMin(d.byMonth);
        add(
            'months',
            'Month by month',
            'laravel',
            'grain',
            <>
                <Headline muted={`The quietest: ${monthNames[quietest]}, with ${number.format(d.byMonth[quietest])}.`}>
                    Your busiest month was {monthNames[busiest]}.
                </Headline>
                <div className="my-auto">
                    <IsoBars values={d.byMonth} highlight={busiest} height={260} />
                </div>
                <Stat value={d.byMonth[busiest]} label={`deploys in ${monthNames[busiest]}`} />
            </>,
        );

        add(
            'hour',
            'Peak hour',
            'cloud',
            'grid',
            <>
                <Headline muted={`And your favorite day: ${weekdays[indexOfMax(d.byWeekday)]}.`}>Your favorite hour to deploy.</Headline>
                <p className="mt-6 text-[96px] leading-[0.9] font-medium tracking-[-0.06em]">{String(d.peakHour).padStart(2, '0')}:00</p>
                <HourStrip values={d.byHour} highlight={d.peakHour} />
                <div className="mt-auto">
                    {f.earlyBird && <MomentRow label="Early bird" time={formatTime(f.earlyBird.at)} moment={f.earlyBird} />}
                    {f.nightOwl && <MomentRow label="Night owl" time={formatTime(f.nightOwl.at)} moment={f.nightOwl} />}
                    {f.busiestHour && f.busiestHour.count > 1 && (
                        <MomentRow
                            label="Record hour"
                            time={`${f.busiestHour.count}×`}
                            detail={`between ${formatHour(f.busiestHour.hour)} and ${formatHour(f.busiestHour.hour + 1)} on ${formatDate(f.busiestHour.date)}`}
                        />
                    )}
                </div>
            </>,
        );

        add(
            'friday',
            'Fun fact',
            'olive',
            'grain',
            <>
                <Headline
                    muted={
                        d.fridayDeploys === 0
                            ? 'You respected the golden rule.'
                            : d.fridayDeploys / d.total > 0.2
                              ? 'Weekends are for monitoring.'
                              : 'In moderation, as it should be.'
                    }
                >
                    Afraid of Fridays?
                </Headline>
                <div className="mt-auto">
                    <Stat value={d.fridayDeploys} label="deploys on a Friday" />
                    <div className="mt-6">
                        <Rows
                            items={[
                                { name: 'On weekends', count: f.weekendDeploys },
                                { name: 'Between midnight and 5 AM', count: d.lateNight },
                                ...(f.holidays ?? []),
                            ]}
                        />
                    </div>
                </div>
            </>,
        );

        add(
            'streak',
            'Consistency',
            'paper',
            undefined,
            <>
                <Headline muted={d.busiestDay ? `Your record day: ${formatDate(d.busiestDay.date)}, with ${d.busiestDay.count} deploys.` : ''}>
                    Your longest streak.
                </Headline>
                <div className="my-auto">
                    <Stat value={d.longestStreak} label={d.longestStreak === 1 ? 'day in a row' : 'days in a row deploying'} />
                </div>
                {f.longestBreak && (
                    <Panel label="Your longest vacation">
                        <p className="text-4xl font-medium tracking-[-0.05em]">{f.longestBreak.days} days without deploying</p>
                        <p className="mt-1 text-sm text-(--muted)">
                            From {formatDate(f.longestBreak.from)} to {formatDate(f.longestBreak.to)}.
                        </p>
                    </Panel>
                )}
            </>,
        );

        if (d.topApplications?.length) {
            const [first] = d.topApplications;
            add(
                'apps',
                'Top apps',
                'paper',
                undefined,
                <>
                    <Headline muted={`${first.name} took ${number.format(first.count)} deploys.`}>Your most deployed apps.</Headline>
                    <div className="mt-auto">
                        <Rows items={d.topApplications} bars />
                    </div>
                </>,
            );
        }

        add(
            'speed',
            'Speed',
            'coal',
            'grain',
            <>
                <Headline muted="Build plus deploy, counting only the ones that succeeded.">Your average deploy takes</Headline>
                <p className="mt-6 text-[88px] leading-[0.9] font-medium tracking-[-0.06em] text-laravel">{formatDuration(d.averageSeconds)}</p>
                <div className="mt-auto">
                    {d.fastest && <MomentRow label="Fastest" time={formatDuration(d.fastest.seconds)} moment={d.fastest} />}
                    {d.slowest && <MomentRow label="Slowest" time={formatDuration(d.slowest.seconds)} moment={d.slowest} />}
                </div>
            </>,
        );

        add(
            'success',
            'Accuracy',
            'cloud',
            'grid',
            <>
                <Headline muted={d.successRate >= 0.95 ? 'Surgical precision.' : 'Breaking things is part of the process.'}>
                    Your deploys that succeeded.
                </Headline>
                <div className="my-auto">
                    <Stat value={Math.round(d.successRate * 100)} suffix="%" label={`${number.format(d.succeeded)} succeeded · ${number.format(d.failed)} failed`} />
                </div>
                <div className="grid grid-cols-2 gap-px border border-(--line) bg-(--line)">
                    <Cell value={number.format(f.cleanRun)} label="in a row without failing" />
                    <Cell value={f.recoveryMinutes > 0 ? formatMinutes(f.recoveryMinutes) : '—'} label="to fix a broken one" />
                    {f.mostFailedApp && <Cell value={f.mostFailedApp.name} label={`the rebel app · ${f.mostFailedApp.count} failures`} wide />}
                </div>
            </>,
        );

        if (f.topWords?.length || f.shortestMessage) {
            add(
                'commits',
                'Your commits',
                'laravel',
                'grain',
                <>
                    <Headline muted="The word you wrote most in your commits.">Your word of the year.</Headline>
                    {f.topWords?.[0] && (
                        <p className="mt-6 text-[56px] leading-none font-medium tracking-[-0.05em] break-all">“{f.topWords[0].name}”</p>
                    )}
                    <div className="mt-4 flex flex-wrap gap-1.5">
                        {[...(f.topWords ?? []).slice(1), ...(f.topEmoji ?? [])].map((t) => (
                            <span key={t.name} className="border border-(--line) px-2 py-1 font-mono text-[11px] tracking-normal">
                                {t.name} {t.count}
                            </span>
                        ))}
                    </div>
                    <div className="mt-auto">
                        <Rows
                            items={[
                                { name: 'With “fix” or “bug”', count: d.fixCommits },
                                { name: 'Lazy messages', count: f.lazyCommits },
                                { name: 'Reverts', count: f.reverts },
                                { name: 'Characters in your longest commit', count: f.longestMessage },
                            ]}
                        />
                        {f.shortestMessage && (
                            <p className="mt-4 text-sm text-(--muted)">
                                Your shortest commit: <span className="font-mono text-(--fg)">{f.shortestMessage}</span>. Poetry.
                            </p>
                        )}
                    </div>
                </>,
            );
        }

        if (d.topDeployers?.length) {
            add(
                'team',
                'The team',
                'paper',
                undefined,
                <>
                    <Headline
                        muted={`${f.uniqueAuthors} ${f.uniqueAuthors === 1 ? 'person' : 'people'}, ${f.uniqueBranches} ${f.uniqueBranches === 1 ? 'branch' : 'branches'}.`}
                    >
                        Who pushed the button the most.
                    </Headline>
                    <div className="mt-auto">
                        <Rows items={d.topDeployers} bars />
                        {f.longestBranch.length > 20 && (
                            <p className="mt-4 text-sm text-(--muted)">
                                Longest branch name: <span className="font-mono break-all text-(--fg)">{f.longestBranch}</span>
                            </p>
                        )}
                    </div>
                </>,
            );
        }
    }

    add(
        'infra',
        'Infrastructure',
        'olive',
        'grain',
        <>
            <Headline muted={a.newest ? `The newest one: ${a.newest.name}.` : `Across ${a.regions?.length ?? 0} regions.`}>
                What you're running on Cloud.
            </Headline>
            <div className="mt-auto grid grid-cols-2 gap-px border border-(--line) bg-(--line)">
                <Cell value={number.format(a.total)} label="applications" />
                <Cell value={number.format(a.environments)} label="environments" />
                <Cell value={number.format(a.createdThisYear)} label={`new apps in ${w.year}`} />
                {w.infrastructure.available ? (
                    <Cell value={number.format(sum(w.infrastructure.databases) + sum(w.infrastructure.caches))} label="databases and caches" />
                ) : (
                    <Cell value={number.format(a.regions?.length ?? 0)} label="regions" />
                )}
            </div>
            <div className="mt-4 flex flex-wrap gap-1.5">
                {(a.frameworks ?? []).map((fw) => (
                    <span key={fw.name} className="border border-(--line) px-2 py-1 font-mono text-[11px] tracking-normal">
                        {fw.name} {fw.count}
                    </span>
                ))}
            </div>
        </>,
    );

    add(
        'persona',
        'Your Cloud personality',
        'coal',
        'grain',
        <>
            <Headline muted={w.persona.description}>In {w.year} you were</Headline>
            <div className="my-auto text-laravel">
                <IsoBars values={chunk(d.byHour, 3)} highlight={Math.floor(d.peakHour / 3)} height={220} />
            </div>
            <p className="text-[52px] leading-[0.95] font-medium tracking-[-0.055em]">{sentence(w.persona.title)}</p>
        </>,
    );

    add('summary', 'Summary', 'cloud', 'grid', <Summary w={w} demo={demo} />);

    return stories;
}

function Summary({ w, demo }: { w: WrappedData; demo: boolean }) {
    const [copied, setCopied] = useState(false);
    const d = w.deployments;

    const share = async () => {
        const url = window.location.href;
        if (navigator.share) {
            await navigator.share({ title: `Laravel Wrapped ${w.year} · ${w.organization}`, url }).catch(() => {});
            return;
        }
        await navigator.clipboard.writeText(url);
        setCopied(true);
    };

    return (
        <>
            <Headline muted={`Laravel Wrapped ${w.year}.`}>{sentence(w.organization)}</Headline>
            <div className="my-auto grid grid-cols-2 gap-px border border-(--line) bg-(--line)">
                <Cell value={number.format(d.total)} label="deploys" />
                <Cell value={`${Math.round(d.successRate * 100)}%`} label="success rate" />
                <Cell value={`${String(d.peakHour).padStart(2, '0')}:00`} label="favorite hour" />
                <Cell value={number.format(d.longestStreak)} label="day streak" />
                <Cell value={w.persona.title} label="personality" wide />
                {d.topApplications?.[0] && <Cell value={d.topApplications[0].name} label="star app" wide />}
            </div>
            <div className="relative z-30 mt-5 flex flex-wrap gap-2">
                {!demo && (
                    <button onClick={share} className="flex items-center gap-2 bg-coal px-4 py-2.5 text-sm font-medium text-paper">
                        {copied ? 'Link copied' : 'Share'} <span aria-hidden>›</span>
                    </button>
                )}
                <Link
                    href="/"
                    className={`flex items-center gap-2 px-4 py-2.5 text-sm font-medium ${demo ? 'bg-coal text-paper' : 'border border-(--line) bg-(--tile)'}`}
                >
                    {demo ? 'Make mine' : 'Make another'} <span aria-hidden>›</span>
                </Link>
            </div>
            <p className="mt-3 font-mono text-[10px] tracking-normal text-(--muted)">
                {demo ? 'Sample data.' : 'Anyone with the link can see it for 30 days.'}
                {w.truncated && ' We read the first 60 environments.'}
            </p>
        </>
    );
}

function Headline({ children, muted }: { children: ReactNode; muted?: string }) {
    return (
        <h2 className="mt-6 text-[30px] leading-[1.12] font-medium tracking-[-0.04em]">
            {children} {muted && <span className="text-(--muted)">{muted}</span>}
        </h2>
    );
}

function Stat({ value, label, suffix = '', plain }: { value: number; label: string; suffix?: string; plain?: boolean }) {
    const shown = useCountUp(value);

    return (
        <div>
            <p className="text-[104px] leading-[0.86] font-medium tracking-[-0.065em] tabular-nums">
                {plain ? value : number.format(shown)}
                {suffix}
            </p>
            <p className="mt-3 font-mono text-xs tracking-normal text-(--muted) uppercase">{label}</p>
        </div>
    );
}

function Rows({ items, bars }: { items: Count[]; bars?: boolean }) {
    const max = Math.max(...items.map((i) => i.count), 1);

    return (
        <ol className="border-t border-(--line)">
            {items.map((item, i) => (
                <li
                    key={item.name}
                    className="relative border-b border-(--line) py-3"
                    style={{ animation: `rise 450ms cubic-bezier(0.22,1,0.36,1) ${120 + i * 70}ms backwards` }}
                >
                    <div className="flex items-baseline gap-4">
                        <span className="w-5 font-mono text-xs tracking-normal text-(--muted)">{String(i + 1).padStart(2, '0')}</span>
                        <span className="flex-1 truncate text-[17px] font-medium">{item.name}</span>
                        <span className="font-mono text-sm tracking-normal tabular-nums">{number.format(item.count)}</span>
                    </div>
                    {bars && (
                        <div className="mt-2 ml-9 h-[3px] bg-(--line)">
                            <div
                                className="h-full origin-left bg-(--accent)"
                                style={{ width: `${(item.count / max) * 100}%`, animation: `grow 700ms cubic-bezier(0.22,1,0.36,1) ${200 + i * 70}ms backwards` }}
                            />
                        </div>
                    )}
                </li>
            ))}
        </ol>
    );
}

function Cell({ value, label, wide }: { value: string; label: string; wide?: boolean }) {
    return (
        <div className={`min-w-0 bg-(--card) px-3.5 py-3 ${wide ? 'col-span-2' : ''}`}>
            <p className="truncate text-[26px] leading-tight font-medium tracking-[-0.045em] tabular-nums">{value}</p>
            <p className="mt-0.5 font-mono text-[10px] tracking-normal text-(--muted) uppercase">{label}</p>
        </div>
    );
}

function Panel({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="border border-(--line) bg-(--tile) p-4">
            <p className="mb-2 font-mono text-[10px] tracking-normal text-(--muted) uppercase">{label}</p>
            {children}
        </div>
    );
}

function MomentRow({ label, time, moment, detail }: { label: string; time: string; moment?: Moment; detail?: string }) {
    return (
        <div className="flex items-baseline gap-3 border-b border-(--line) py-2.5 first:border-t">
            <span className="w-24 shrink-0 font-mono text-[10px] tracking-normal text-(--muted) uppercase">{label}</span>
            <span className="min-w-0 flex-1 truncate text-sm">{moment ? `${moment.application} · ${moment.message || moment.branch}` : detail}</span>
            <span className="font-mono text-sm tracking-normal">{time}</span>
        </div>
    );
}

function HourStrip({ values, highlight }: { values: number[]; highlight: number }) {
    const max = Math.max(...values, 1);

    return (
        <div className="mt-6">
            <div className="flex h-16 items-end gap-[3px]">
                {values.map((v, i) => (
                    <div
                        key={i}
                        className={`flex-1 ${i === highlight ? 'bg-(--fg)' : 'bg-(--line)'}`}
                        style={{ height: `${Math.max((v / max) * 100, 4)}%`, animation: `rise 500ms ease-out ${i * 20}ms backwards` }}
                    />
                ))}
            </div>
            <div className="mt-1.5 flex justify-between font-mono text-[10px] tracking-normal text-(--muted)">
                <span>00</span>
                <span>06</span>
                <span>12</span>
                <span>18</span>
                <span>23</span>
            </div>
        </div>
    );
}

function NavButton({ label, onClick, disabled, children }: { label: string; onClick: () => void; disabled: boolean; children: ReactNode }) {
    return (
        <button
            aria-label={label}
            onClick={onClick}
            disabled={disabled}
            className="flex size-8 items-center justify-center border border-line bg-white text-lg leading-none transition hover:border-ink active:translate-y-px disabled:opacity-30"
        >
            {children}
        </button>
    );
}

function useCardScale() {
    const [scale, setScale] = useState(1);

    useEffect(() => {
        const fit = () => setScale(Math.min((window.innerHeight - 140) / 746, (window.innerWidth - 24) / 420, 1));
        fit();
        window.addEventListener('resize', fit);
        return () => window.removeEventListener('resize', fit);
    }, []);

    return scale;
}

function useCountUp(target: number, duration = 1100) {
    const [value, setValue] = useState(0);

    useEffect(() => {
        let frame = 0;
        const start = performance.now();
        const tick = (now: number) => {
            const t = Math.min((now - start) / duration, 1);
            setValue(Math.round(target * (1 - Math.pow(1 - t, 3))));
            if (t < 1) frame = requestAnimationFrame(tick);
        };
        frame = requestAnimationFrame(tick);
        return () => cancelAnimationFrame(frame);
    }, [target, duration]);

    return value;
}

function indexOfMax(values: number[]): number {
    return values.indexOf(Math.max(...values));
}

function indexOfMin(values: number[]): number {
    return values.indexOf(Math.min(...values));
}

function formatDuration(seconds: number): string {
    const s = Math.round(seconds);
    if (s < 60) return `${s}s`;
    return `${Math.floor(s / 60)}m ${String(s % 60).padStart(2, '0')}s`;
}

function formatMinutes(minutes: number): string {
    if (minutes < 60) return `${Math.round(minutes)} min`;
    if (minutes < 60 * 48) return `${Math.round(minutes / 60)} h`;
    return `${Math.round(minutes / 60 / 24)} days`;
}

function formatHours(hours: number): string {
    if (hours <= 0) return '—';
    if (hours < 1) return `${Math.max(1, Math.round(hours * 60))} min`;
    if (hours < 48) return `${Math.round(hours)} h`;
    return `${Math.round(hours / 24)} days`;
}

function formatDate(date: string): string {
    const [, m, d] = date.split('-').map(Number);
    return `${monthNames[m - 1]} ${d}`;
}

function formatHour(hour: number): string {
    const h = hour % 24;
    return `${h % 12 || 12} ${h < 12 ? 'AM' : 'PM'}`;
}

// The server already shifted times to the visitor's timezone, so the wall-clock digits are read as-is...
function formatTime(iso: string): string {
    const match = iso.match(/T(\d{2}):(\d{2})/);
    return match ? `${match[1]}:${match[2]}` : '';
}

function sentence(text: string): string {
    return /[.!?]$/.test(text) ? text : `${text}.`;
}

function chunk(values: number[], size: number): number[] {
    return Array.from({ length: Math.ceil(values.length / size) }, (_, i) => values.slice(i * size, i * size + size).reduce((a, b) => a + b, 0));
}

function sum(items: Count[] | null): number {
    return (items ?? []).reduce((total, i) => total + i.count, 0);
}
