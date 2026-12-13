import { Link, router } from '@inertiajs/react';
import { Check, Flag } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import type { Report } from '@/lib/admin';

type Line = Report & { arabic?: string; malay?: string };

/** What visitors say is wrong, with a button to tick each off. */
export default function Reports({ reports, linked = false }: { reports: Line[]; linked?: boolean }) {
    if (reports.length === 0) return null;

    return (
        <Card className="border-amber-300">
            <CardHeader>
                <CardTitle className="flex items-center gap-2">
                    <Flag className="size-4" />
                    Laporan pelawat ({reports.length})
                </CardTitle>
            </CardHeader>
            <CardContent className="divide-y">
                {reports.map((report) => (
                    <div key={report.id} className="flex flex-wrap items-center gap-3 py-3 first:pt-0 last:pb-0">
                        <div className="min-w-0 flex-1">
                            {linked && (
                                <Link href={`/admin/entries/${report.entry_id}`} className="text-primary font-medium">
                                    #{report.entry_id} {report.malay}{' '}
                                    <span className="font-arabic text-xl" lang="ar" dir="rtl">
                                        {report.arabic}
                                    </span>
                                </Link>
                            )}
                            <p className="break-words">{report.message}</p>
                            <p className="text-muted-foreground text-xs">
                                {new Date(report.created_at).toLocaleDateString('ms-MY')}
                            </p>
                        </div>
                        <Button
                            variant="outline"
                            size="sm"
                            onClick={() =>
                                router.post(`/admin/reports/${report.id}/resolve`, {}, { preserveScroll: true })
                            }
                        >
                            <Check />
                            Selesai
                        </Button>
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}
