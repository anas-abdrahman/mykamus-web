import Frame from '@/components/admin/Frame';
import ReportList from '@/components/admin/Reports';
import { Card, CardContent } from '@/components/ui/card';
import type { Report } from '@/lib/admin';

export default function Reports({ reports }: { reports: (Report & { arabic: string; malay: string })[] }) {
    return (
        <Frame>
            {reports.length === 0 ? (
                <Card>
                    <CardContent className="text-muted-foreground text-sm">
                        No new reports. Visitors report mistakes on the page of each word.
                    </CardContent>
                </Card>
            ) : (
                <ReportList reports={reports} linked />
            )}
        </Frame>
    );
}
