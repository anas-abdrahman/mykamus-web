import { Link, router, usePage } from '@inertiajs/react';
import {
    BookOpen,
    CircleCheck,
    Download,
    Flag,
    Languages,
    Layers,
    ListChecks,
    LogOut,
    Search,
    SpellCheck,
} from 'lucide-react';
import { useEffect, useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import type { Staff } from '@/lib/admin';

import '../../../css/admin.css';

export function useStaff() {
    return usePage<{ staff: Staff | null }>().props.staff;
}

const tabs = [
    { href: '/admin', label: 'Dictionary', icon: Search, active: /^\/admin(\?|$|\/entries|\/new)/ },
    { href: '/admin/reports', label: 'Reports', icon: Flag, active: /^\/admin\/reports/ },
    { href: '/admin/check', label: 'Data checks', icon: ListChecks, active: /^\/admin\/check/ },
    { href: '/admin/bab', label: 'Bab review', icon: SpellCheck, active: /^\/admin\/bab/ },
    { href: '/admin/tasrif', label: 'Tasrif problems', icon: SpellCheck, active: /^\/admin\/tasrif/ },
    { href: '/admin/senses', label: 'Repeated meanings', icon: Layers, active: /^\/admin\/senses/ },
    { href: '/admin/grammar', label: 'Nahwu', icon: Languages, active: /^\/admin\/grammar/ },
];

/** A short confirmation after saving, publishing and the like. */
function Toast() {
    const { flash, url } = usePage();
    const [message, setMessage] = useState('');

    useEffect(() => {
        if (typeof flash.toast !== 'string') return;

        setMessage(flash.toast);
        const timer = setTimeout(() => setMessage(''), 3000);

        return () => clearTimeout(timer);
    }, [flash, url]);

    return (
        <div role="status" className="pointer-events-none fixed inset-x-0 bottom-6 z-20 flex justify-center px-4">
            {message && (
                <p className="bg-foreground text-background animate-in fade-in slide-in-from-bottom-4 flex items-center gap-2 rounded-full px-5 py-3 text-sm font-medium shadow-lg">
                    <CircleCheck className="size-4" />
                    {message}
                </p>
            )}
        </div>
    );
}

export default function Frame({ children }: { children: React.ReactNode }) {
    const staff = useStaff();
    const { url } = usePage();

    return (
        <div className="min-h-dvh">
            <header className="bg-card/90 sticky top-0 z-10 border-b backdrop-blur">
                <div className="mx-auto flex max-w-4xl flex-wrap items-center gap-3 px-4 py-3">
                    <Link href="/admin" className="text-primary mr-auto flex items-center gap-2 text-lg font-bold">
                        <BookOpen className="size-5" />
                        MyKamus Admin
                    </Link>
                    {staff && (
                        <>
                            <span className="text-sm font-medium">{staff.name}</span>
                            <Badge variant="secondary">Admin</Badge>
                            {staff.can_edit && (
                                <Button asChild variant="outline" size="sm">
                                    <a href="/admin/export">
                                        <Download />
                                        Backup
                                    </a>
                                </Button>
                            )}
                            <Button variant="ghost" size="sm" onClick={() => router.post('/admin/logout')}>
                                <LogOut />
                                Sign out
                            </Button>
                        </>
                    )}
                </div>
                {staff && (
                    <nav className="mx-auto flex max-w-4xl gap-1 overflow-x-auto px-4" aria-label="Admin sections">
                        {tabs.map(({ href, label, icon: TabIcon, active }) => (
                            <Link
                                key={href}
                                href={href}
                                aria-current={active.test(url) ? 'page' : undefined}
                                className="text-muted-foreground aria-[current=page]:border-primary aria-[current=page]:text-primary flex items-center gap-2 border-b-2 border-transparent px-3 py-2 text-sm font-medium whitespace-nowrap"
                            >
                                <TabIcon className="size-4" />
                                {label}
                            </Link>
                        ))}
                    </nav>
                )}
            </header>
            <main className="mx-auto flex max-w-4xl flex-col gap-4 px-4 py-6">{children}</main>
            <Toast />
        </div>
    );
}
