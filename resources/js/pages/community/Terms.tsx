import { Link } from '@inertiajs/react';

import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';

function Part({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="group">
            <h2>{title}</h2>
            <div className="card group-card legal">{children}</div>
        </section>
    );
}

export default function Terms() {
    return (
        <section className="page community privacy">
            <CommunityHead title="Terms of use" back="/community" />

            <Part title="The community">
                <p>
                    These terms apply to accounts, suggestions and votes on MyKamus, made by MyNasmah (Anas Abdrahman).
                    You may use the dictionary without an account and without agreeing to these terms. Last updated: 14
                    December 2026.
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
            </Part>

            <Part title="Keeping it decent">
                <p>
                    You can report a suggestion and block its author. A suggestion reported by several people is hidden
                    until we have looked at it. We may reject, edit, undo or remove any suggestion, and suspend an
                    account that breaks these rules.
                </p>
                <p>You can delete your account at any time on the Community page.</p>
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
        </section>
    );
}

Terms.layout = withLayout;
