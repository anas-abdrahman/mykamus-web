import { Link, router, usePage } from '@inertiajs/react';
import { BookOpen, Download, LogOut } from 'lucide-react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import type { Staff } from '@/lib/admin';

import '../../../css/admin.css';

export function useStaff() {
    return usePage<{ staff: Staff | null }>().props.staff;
}

export default function Frame({ children }: { children: React.ReactNode }) {
    const staff = useStaff();

    return (
        <div className="min-h-dvh">
            <header className="bg-card sticky top-0 z-10 border-b">
                <div className="mx-auto flex max-w-4xl flex-wrap items-center gap-3 px-4 py-3">
                    <Link href="/admin" className="text-primary mr-auto flex items-center gap-2 text-lg font-bold">
                        <BookOpen className="size-5" />
                        MyKamus Admin
                    </Link>
                    {staff && (
                        <>
                            <span className="text-sm font-medium">{staff.name}</span>
                            <Badge variant="secondary">{staff.role === 'admin' ? 'Admin' : 'Guru'}</Badge>
                            {staff.can_edit && (
                                <Button asChild variant="outline" size="sm">
                                    <a href="/admin/export">
                                        <Download />
                                        Sandaran
                                    </a>
                                </Button>
                            )}
                            <Button variant="ghost" size="sm" onClick={() => router.post('/admin/logout')}>
                                <LogOut />
                                Keluar
                            </Button>
                        </>
                    )}
                </div>
            </header>
            <main className="mx-auto flex max-w-4xl flex-col gap-4 px-4 py-6">{children}</main>
        </div>
    );
}
