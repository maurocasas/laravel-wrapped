import { Form, Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { GridLines, IsoBars } from '../wrapped/visuals';

interface Props {
    year: number;
}

const permissions = ['application.view', 'environment.view', 'database_cluster.view', 'cache.view'];
const preview = [61, 74, 132, 118, 96, 88, 79, 102, 141, 127, 153, 113];

export default function Home({ year }: Props) {
    const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;

    return (
        <>
            <Head title={`Laravel Wrapped ${year}`} />

            <div className="flex min-h-dvh flex-col bg-paper font-sans tracking-[-0.025em] text-ink antialiased">
                <header className="border-b border-line">
                    <div className="mx-auto flex h-14 max-w-6xl items-center justify-between border-x border-line px-6">
                        <span className="text-[15px] font-medium">
                            Laravel Wrapped <span className="text-muted">{year}</span>
                        </span>
                        <Link href="/demo" className="flex items-center gap-2 bg-coal px-3.5 py-2 text-sm font-medium text-paper">
                            See an example <span aria-hidden>›</span>
                        </Link>
                    </div>
                </header>

                <main className="mx-auto grid w-full max-w-6xl flex-1 border-x border-line lg:grid-cols-[1fr_440px]">
                    <section className="flex flex-col justify-center px-6 py-16 lg:px-14">
                        <p className="mb-6 flex items-center gap-2 font-mono text-xs tracking-normal text-muted uppercase">
                            <span className="inline-block h-3 w-1.5 animate-[blink_1.1s_steps(1)_infinite] bg-ink" />
                            Year in review · Laravel Cloud
                        </p>
                        <h1 className="max-w-xl text-4xl leading-[1.1] font-medium tracking-[-0.045em] sm:text-5xl">
                            Your {year} on Laravel Cloud. <span className="text-muted">Deploys, streaks, odd hours and risky Fridays.</span>
                        </h1>

                        <Form action="/wrapped" method="post" className="mt-10 max-w-xl">
                            {({ errors, processing }) => (
                                <>
                                    <input type="hidden" name="timezone" value={timezone} />
                                    <label className="mb-2 block font-mono text-xs tracking-normal text-muted uppercase" htmlFor="token">
                                        API token
                                    </label>
                                    <div className="flex flex-col gap-2 sm:flex-row">
                                        <input
                                            id="token"
                                            type="password"
                                            name="token"
                                            autoComplete="off"
                                            spellCheck={false}
                                            placeholder="Paste your Laravel Cloud token"
                                            className="flex-1 border border-line-strong bg-white px-3.5 py-2.5 font-mono text-sm tracking-normal outline-none placeholder:text-muted focus:border-ink"
                                        />
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="flex items-center justify-center gap-2 bg-coal px-4 py-2.5 text-sm font-medium text-paper transition active:translate-y-px disabled:cursor-wait disabled:opacity-60"
                                        >
                                            {processing ? 'Reading your year…' : 'See my Wrapped'} <span aria-hidden>›</span>
                                        </button>
                                    </div>
                                    {errors.token && <p className="mt-2 text-sm text-laravel">{errors.token}</p>}
                                    {processing && (
                                        <p className="mt-2 font-mono text-xs tracking-normal text-muted">
                                            Going through all your {year} deploys. This can take up to a minute.
                                        </p>
                                    )}
                                </>
                            )}
                        </Form>

                        <ol className="mt-12 max-w-xl border-t border-line">
                            <Step n="01" title="Create a read-only token">
                                In Laravel Cloud, open your organization settings and go to{' '}
                                <b className="font-medium text-ink">API tokens</b>. Set it to expire in 1 or 7 days.
                            </Step>
                            <Step n="02" title="Give it read permissions only">
                                <span className="mt-1 flex flex-wrap gap-1.5">
                                    {permissions.map((p) => (
                                        <code key={p} className="border border-line bg-white px-1.5 py-0.5 font-mono text-xs tracking-normal text-ink">
                                            {p}
                                        </code>
                                    ))}
                                </span>
                            </Step>
                            <Step n="03" title="We don't store your token">
                                It's used once to read your data. Only the stats are kept, for 30 days, so you can share the link.
                            </Step>
                        </ol>
                    </section>

                    <aside className="flex items-center border-t border-line p-6 lg:border-t-0 lg:border-l">
                        <div className="theme-cloud relative w-full overflow-hidden rounded-[6px] p-5 text-white">
                            <GridLines />
                            <p className="relative flex items-center gap-1.5 font-mono text-[11px] tracking-normal text-white/70 uppercase">
                                <span className="inline-block h-3 w-1.5 bg-white" /> Deploys per month
                            </p>
                            <div className="relative my-6">
                                <IsoBars values={preview} highlight={10} height={240} />
                            </div>
                            <p className="relative text-7xl leading-none font-medium tracking-[-0.06em]">1,284</p>
                            <p className="relative mt-2 font-mono text-xs tracking-normal text-white/70 uppercase">Deploys in {year} · example</p>
                        </div>
                    </aside>
                </main>

                <footer className="border-t border-line">
                    <div className="mx-auto flex max-w-6xl justify-between border-x border-line px-6 py-3 font-mono text-[11px] tracking-normal text-muted">
                        <span>Built with Laravel for Go</span>
                        <span>Independent project, not affiliated with Laravel</span>
                    </div>
                </footer>
            </div>
        </>
    );
}

function Step({ n, title, children }: { n: string; title: string; children: ReactNode }) {
    return (
        <li className="grid grid-cols-[2.5rem_1fr] gap-x-2 border-b border-line py-4">
            <span className="font-mono text-[13px] tracking-normal text-muted">{n}</span>
            <div>
                <p className="font-medium">{title}</p>
                <div className="mt-1 text-sm text-muted">{children}</div>
            </div>
        </li>
    );
}
