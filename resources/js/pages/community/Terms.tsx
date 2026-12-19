import { Link, usePage } from '@inertiajs/react';

import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { useText } from '../../lib/text';

function Part({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="group">
            <h2>{title}</h2>
            <div className="card group-card legal">{children}</div>
        </section>
    );
}

function English() {
    return (
        <>
            <Part title="The community">
                <p>
                    These terms apply to accounts, suggestions, votes and word lists on MyKamus, made by MyNasmah (Anas
                    Abdrahman). You may use the dictionary without an account and without agreeing to these terms. Last
                    updated: 14 December 2026.
                </p>
            </Part>

            <Part title="Rules">
                <ul>
                    <li>Suggest only what you believe is correct, and say where you checked it if you can.</li>
                    <li>No insults, hatred, sexual content, advertising or spam.</li>
                    <li>Do not copy text from a dictionary or book that you have no right to share.</li>
                    <li>Do not write personal information about anyone.</li>
                    <li>One account for one person. Do not use other accounts to vote for yourself.</li>
                </ul>
            </Part>

            <Part title="What you contribute">
                <p>
                    You allow MyKamus to use, change and publish your suggestions, without payment, as part of the
                    dictionary: on the website, in the apps and through its public API. Suggestions that became part of
                    the dictionary stay there if you delete your account, without your name.
                </p>
                <p>
                    A word list you make can be read by anyone who has its link, with your user name on it. Deleting the
                    list, or your account, removes it.
                </p>
            </Part>

            <Part title="Keeping it decent">
                <p>
                    You can report a suggestion and block its author. A suggestion reported by several people is hidden
                    until we have looked at it. We may reject, edit, undo or remove any suggestion, and suspend an
                    account that breaks these rules.
                </p>
                <p>You can delete your account at any time, on the page where you signed in.</p>
            </Part>

            <Part title="No guarantee">
                <p>
                    The dictionary is offered as it is. Meanings can be wrong, including ones the community agreed on.
                    Check important matters, especially religious ones, with a qualified teacher.
                </p>
            </Part>

            <Part title="Changes and contact">
                <p>If these terms change in a way that matters, you will be asked to agree again.</p>
                <p>
                    To reach us, use the contact given in the <Link href="/privacy">privacy policy</Link>.
                </p>
            </Part>
        </>
    );
}

function Malay() {
    return (
        <>
            <Part title="Akaun">
                <p>
                    Terma ini terpakai untuk akaun, senarai perkataan, cadangan dan undian di MyKamus, yang dibuat oleh
                    MyNasmah (Anas Abdrahman). Kamus boleh digunakan tanpa akaun dan tanpa bersetuju dengan terma ini.
                    Kemas kini terakhir: 14 Disember 2026.
                </p>
            </Part>

            <Part title="Peraturan">
                <ul>
                    <li>Cadangkan hanya apa yang anda percaya betul, dan nyatakan sumber jika boleh.</li>
                    <li>Tiada penghinaan, kebencian, kandungan lucah, iklan atau spam.</li>
                    <li>Jangan salin teks daripada kamus atau buku yang anda tiada hak untuk kongsi.</li>
                    <li>Jangan tulis maklumat peribadi sesiapa, termasuk nama murid.</li>
                    <li>Satu akaun untuk seorang. Jangan guna akaun lain untuk mengundi diri sendiri.</li>
                </ul>
            </Part>

            <Part title="Apa yang anda sumbangkan">
                <p>
                    Anda membenarkan MyKamus menggunakan, mengubah dan menerbitkan cadangan anda, tanpa bayaran, sebagai
                    sebahagian daripada kamus: di laman web, dalam aplikasi dan melalui API awamnya. Cadangan yang sudah
                    menjadi sebahagian daripada kamus kekal di situ jika anda memadam akaun, tanpa nama anda.
                </p>
                <p>
                    Senarai perkataan yang anda buat boleh dibaca oleh sesiapa yang mempunyai pautannya, bersama nama
                    pengguna anda. Ia dibuang apabila anda memadam senarai itu atau akaun anda.
                </p>
            </Part>

            <Part title="Menjaga adab">
                <p>
                    Senarai atau cadangan yang tidak patut boleh dilaporkan. Kami boleh menolak, mengubah, membatalkan
                    atau membuang mana-mana kandungan, dan menggantung akaun yang melanggar peraturan ini.
                </p>
                <p>Anda boleh memadam akaun pada bila-bila masa, di halaman tempat anda log masuk.</p>
            </Part>

            <Part title="Tiada jaminan">
                <p>
                    Kamus ini disediakan seadanya. Makna yang diberikan boleh tersilap, termasuk yang dipersetujui oleh
                    komuniti. Semak perkara penting, terutamanya hal agama, dengan guru yang berkelayakan.
                </p>
            </Part>

            <Part title="Perubahan dan hubungan">
                <p>Jika terma ini berubah dengan ketara, anda akan diminta bersetuju semula.</p>
                <p>
                    Untuk menghubungi kami, guna maklumat dalam <Link href="/privacy">dasar privasi</Link> (dalam bahasa
                    Inggeris).
                </p>
            </Part>
        </>
    );
}

export default function Terms() {
    const { locale } = useText();
    const { community } = usePage().props as { community?: boolean };

    return (
        <section className="page community privacy" lang={locale}>
            <CommunityHead
                title={locale === 'ms' ? 'Terma penggunaan' : 'Terms of use'}
                back={community ? '/community' : '/'}
            />
            {locale === 'ms' ? <Malay /> : <English />}
        </section>
    );
}

Terms.layout = withLayout;
